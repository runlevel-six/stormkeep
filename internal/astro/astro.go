// Package astro computes the sun and moon for one place: when each crosses a
// given altitude on a local day, where the sun is now, and the moon's phase.
// The positions come from github.com/soniakeys/meeus/v3 (Meeus, Astronomical
// Algorithms); this package finds the crossings and applies the conventions in
// docs/designs/almanac.md.
//
// Outside this package angles are float64 degrees, longitude is east positive
// and times are time.Time: no meeus or unit type leaks out. Every exported
// function is a pure function of its arguments. ΔT (TT − UT) is ignored.
package astro

import (
	"math"
	"time"

	"github.com/soniakeys/meeus/v3/base"
	"github.com/soniakeys/meeus/v3/coord"
	"github.com/soniakeys/meeus/v3/julian"
	"github.com/soniakeys/meeus/v3/moonillum"
	"github.com/soniakeys/meeus/v3/moonphase"
	"github.com/soniakeys/meeus/v3/moonposition"
	"github.com/soniakeys/meeus/v3/nutation"
	"github.com/soniakeys/meeus/v3/refraction"
	"github.com/soniakeys/meeus/v3/rise"
	"github.com/soniakeys/meeus/v3/sidereal"
	"github.com/soniakeys/meeus/v3/solar"
	"github.com/soniakeys/unit"
)

// Place is a location in degrees, north and EAST positive.
type Place struct{ Lat, Lon float64 }

// Sun altitudes, in degrees, of the events the almanac reports. They are
// geometric altitudes of the sun's centre for a level horizon at sea level.
const (
	AltSunrise      = -50.0 / 60 // equals rise.Stdh0Solar
	AltCivil        = -6.0
	AltNautical     = -12.0
	AltAstronomical = -18.0
	AltGoldenHigh   = 6.0
	AltGoldenLow    = -4.0 // also the top of blue hour
	AltBlueLow      = -6.0
)

// Always says what happened on a day when a threshold was never crossed.
type Always int

const (
	Crosses Always = iota // at least one crossing that day
	Above                 // above the threshold all day
	Below                 // below it all day
)

// Crossing is when a body rises through, and sets below, an altitude.
type Crossing struct {
	Rise, Set time.Time // zero when that crossing didn't happen that day
	Always    Always
}

const (
	rad2deg = 180 / math.Pi
	step    = 10 * time.Minute
)

func jd(t time.Time) float64      { return julian.TimeToJD(t) }
func fromJD(jd float64) time.Time { return julian.JDToTime(jd) }

// sunEquatorial is the sun's apparent right ascension and declination.
func sunEquatorial(jde float64) (ra, dec float64) {
	a, d := solar.ApparentEquatorial(jde)
	return a.Rad() * rad2deg, d.Deg()
}

// moonGeometric is the moon's geocentric ecliptic longitude and latitude
// (mean equinox of date, no nutation) and distance in km.
func moonGeometric(jde float64) (lon, lat, distKm float64) {
	l, b, d := moonposition.Position(jde)
	return l.Deg(), b.Deg(), d
}

// moonEq returns the moon's apparent equatorial position and its distance.
func moonEq(jde float64) (ra, dec, distKm float64) {
	l, b, d := moonposition.Position(jde)
	dpsi, deps := nutation.Nutation(jde)
	eps := nutation.MeanObliquity(jde) + deps
	se, ce := eps.Sincos()
	a, dl := coord.EclToEq(l+dpsi, b, se, ce)
	return a.Rad() * rad2deg, dl.Deg(), d
}

func moonEquatorial(jde float64) (ra, dec float64) {
	ra, dec, _ = moonEq(jde)
	return ra, dec
}

// moonH0 is the moon's geocentric altitude at rising and setting: 0.7275·π − 34′.
func moonH0(distKm float64) float64 {
	return rise.Stdh0Lunar(moonposition.Parallax(distKm)).Deg()
}

// phaseAngle is the moon's phase angle (Meeus ch. 48, as meeus's own test).
func phaseAngle(jde float64) float64 {
	l, b, d := moonposition.Position(jde)
	T := base.J2000Century(jde)
	l0 := solar.ApparentLongitude(T)
	R := solar.Radius(T) * base.AU
	return moonillum.PhaseAngleEcl(l, b, d, l0, R).Deg()
}

// elongation is the moon's ecliptic longitude east of the sun's, in [0, 360).
func elongation(jde float64) float64 {
	l, _, _ := moonposition.Position(jde)
	T := base.J2000Century(jde)
	e := math.Mod(l.Deg()-solar.ApparentLongitude(T).Deg(), 360)
	if e < 0 {
		e += 360
	}
	return e
}

// refract is the refraction to add to a true altitude, zero below −1°.
func refract(h float64) float64 {
	if h < -1 {
		return 0
	}
	return refraction.Saemundsson(unit.AngleFromDeg(h)).Deg()
}

// altitude is the geometric altitude and hour angle, in degrees, of a body at
// (ra, dec) seen from p at t.
func altitude(p Place, t time.Time, ra, dec float64) (alt, ha float64) {
	theta := sidereal.Apparent(jd(t)).Rad()*rad2deg + p.Lon
	ha = math.Mod(theta-ra, 360)
	switch {
	case ha > 180:
		ha -= 360
	case ha <= -180:
		ha += 360
	}
	sp, cp := math.Sincos(p.Lat / rad2deg)
	sd, cd := math.Sincos(dec / rad2deg)
	s := sp*sd + cp*cd*math.Cos(ha/rad2deg)
	return math.Asin(math.Max(-1, math.Min(1, s))) * rad2deg, ha
}

// SunAltitude is the sun's geometric altitude in degrees.
func SunAltitude(p Place, t time.Time) float64 {
	ra, dec := sunEquatorial(jd(t))
	a, _ := altitude(p, t, ra, dec)
	return a
}

// Elevation is the sun's apparent altitude in degrees: refraction included.
func Elevation(p Place, t time.Time) float64 {
	a := SunAltitude(p, t)
	return a + refract(a)
}

// MoonAltitude is the moon's geocentric altitude in degrees.
func MoonAltitude(p Place, t time.Time) float64 {
	ra, dec := moonEquatorial(jd(t))
	a, _ := altitude(p, t, ra, dec)
	return a
}

func dayBounds(day time.Time) (start, end time.Time) {
	loc := day.Location()
	start = time.Date(day.Year(), day.Month(), day.Day(), 0, 0, 0, 0, loc)
	return start, start.AddDate(0, 0, 1)
}

type event struct {
	t      time.Time
	rising bool
}

// scan samples f every ten minutes over [start, end], plus a sample at end,
// and bisects each sign change to under a second. Positive is f > 0.
func scan(start, end time.Time, f func(time.Time) float64) (events []event, allPositive bool) {
	allPositive = true
	prevT, prevV := start, f(start)
	allPositive = allPositive && prevV > 0
	for k := 1; !prevT.Equal(end); k++ {
		t := start.Add(time.Duration(k) * step)
		if !t.Before(end) {
			t = end
		}
		v := f(t)
		allPositive = allPositive && v > 0
		if (prevV > 0) != (v > 0) {
			lo, hi := prevT, t
			for hi.Sub(lo) >= time.Second {
				mid := lo.Add(hi.Sub(lo) / 2)
				if (f(mid) > 0) == (prevV > 0) {
					lo = mid
				} else {
					hi = mid
				}
			}
			events = append(events, event{hi, v > 0})
		}
		prevT, prevV = t, v
	}
	return events, allPositive
}

func crossing(start, end time.Time, f func(time.Time) float64) Crossing {
	events, allPos := scan(start, end, f)
	var c Crossing
	for _, e := range events {
		switch {
		case e.rising && c.Rise.IsZero():
			c.Rise = e.t
		case !e.rising && c.Set.IsZero():
			c.Set = e.t
		}
	}
	switch {
	case len(events) > 0:
	case allPos:
		c.Always = Above
	default:
		c.Always = Below
	}
	return c
}

// SunCrossing is when the sun's geometric altitude rises through and sets
// below alt, in degrees, on the local calendar day of day.
func SunCrossing(p Place, day time.Time, alt float64) Crossing {
	start, end := dayBounds(day)
	return crossing(start, end, func(t time.Time) float64 { return SunAltitude(p, t) - alt })
}

// SolarNoon is when the sun's hour angle reaches zero on the local day of day,
// or the zero time if it doesn't that day.
func SolarNoon(p Place, day time.Time) time.Time {
	start, end := dayBounds(day)
	events, _ := scan(start, end, func(t time.Time) float64 {
		ra, dec := sunEquatorial(jd(t))
		_, ha := altitude(p, t, ra, dec)
		return ha
	})
	// Hour angle wraps from +180 to −180 at midnight, a set, never a rise.
	for _, e := range events {
		if e.rising {
			return e.t
		}
	}
	return time.Time{}
}

// MoonCrossing is when the moon rises and sets on the local day of day: its
// geocentric altitude against h₀ for its distance at that moment.
func MoonCrossing(p Place, day time.Time) Crossing {
	start, end := dayBounds(day)
	return crossing(start, end, func(t time.Time) float64 {
		ra, dec, d := moonEq(jd(t))
		a, _ := altitude(p, t, ra, dec)
		return a - moonH0(d)
	})
}

// Moon is the moon's phase now.
type Moon struct {
	Phase        string  // one of the eight keys of phaseKey
	Illumination float64 // fraction lit, 0..1
}

// MoonAt is the moon's phase and illumination at t.
func MoonAt(t time.Time) Moon {
	j := jd(t)
	return Moon{
		Phase:        phaseKey(elongation(j)),
		Illumination: base.Illuminated(unit.AngleFromDeg(phaseAngle(j))),
	}
}

// phaseKey names the 45° sector of elongation e, in degrees.
func phaseKey(e float64) string {
	keys := [...]string{"new", "waxing-crescent", "first-quarter", "waxing-gibbous",
		"full", "waning-gibbous", "last-quarter", "waning-crescent", "new"}
	return keys[int(math.Floor((e+22.5)/45))]
}

// PhaseEvent is one principal phase of the moon.
type PhaseEvent struct {
	Phase string // "new", "first-quarter", "full" or "last-quarter"
	T     time.Time
}

func phaseJDE(kind string, year float64) float64 {
	switch kind {
	case "new":
		return moonphase.New(year)
	case "first-quarter":
		return moonphase.First(year)
	case "full":
		return moonphase.Full(year)
	}
	return moonphase.Last(year)
}

// NextPhases returns the next new moon, first quarter, full moon and last
// quarter after t, in time order.
func NextPhases(t time.Time) []PhaseEvent {
	var out []PhaseEvent
	for _, kind := range []string{"new", "first-quarter", "full", "last-quarter"} {
		y := base.JDEToJulianYear(jd(t))
		pt := fromJD(phaseJDE(kind, y))
		for !pt.After(t) {
			y += 29.530589 / 365.25
			pt = fromJD(phaseJDE(kind, y))
		}
		out = append(out, PhaseEvent{kind, pt})
	}
	for i := 1; i < len(out); i++ {
		for j := i; j > 0 && out[j].T.Before(out[j-1].T); j-- {
			out[j], out[j-1] = out[j-1], out[j]
		}
	}
	return out
}
