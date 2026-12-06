package astro

import (
	"math"
	"testing"
	"time"
	_ "time/tzdata"

	"github.com/soniakeys/meeus/v3/coord"
	"github.com/soniakeys/meeus/v3/globe"
	"github.com/soniakeys/meeus/v3/julian"
	"github.com/soniakeys/meeus/v3/moonposition"
	"github.com/soniakeys/meeus/v3/refraction"
	"github.com/soniakeys/meeus/v3/rise"
	"github.com/soniakeys/meeus/v3/sidereal"
	"github.com/soniakeys/unit"
)

type site struct {
	name string
	p    Place
	tz   string
}

var (
	denver       = site{"Denver", Place{39.74, -104.99}, "America/Denver"}
	london       = site{"London", Place{51.48, 0}, "Europe/London"}
	sydney       = site{"Sydney", Place{-33.87, 151.21}, "Australia/Sydney"}
	equator      = site{"Equator", Place{0, 0}, "UTC"}
	longyearbyen = site{"Longyearbyen", Place{78.22, 15.65}, "Arctic/Longyearbyen"}
)

func (s site) loc(t *testing.T) *time.Location {
	t.Helper()
	l, err := time.LoadLocation(s.tz)
	if err != nil {
		t.Fatal(err)
	}
	return l
}

func near(t *testing.T, what string, got, want, tol float64) {
	t.Helper()
	if math.Abs(got-want) > tol {
		t.Errorf("%s = %v, want %v ± %v", what, got, want, tol)
	}
}

func between(t *testing.T, what string, got, lo, hi float64) {
	t.Helper()
	if got < lo || got > hi {
		t.Errorf("%s = %v, want in [%v, %v]", what, got, lo, hi)
	}
}

func utc(y int, m time.Month, d, h, mi int) time.Time {
	return time.Date(y, m, d, h, mi, 0, 0, time.UTC)
}

func TestAltSunrise(t *testing.T) {
	near(t, "AltSunrise", AltSunrise, rise.Stdh0Solar.Deg(), 1e-12)
}

func TestTime(t *testing.T) {
	near(t, "jd 1970", jd(utc(1970, 1, 1, 0, 0)), 2440587.5, 1e-9)
	near(t, "jd 2000", jd(utc(2000, 1, 1, 12, 0)), 2451545.0, 1e-9)
	near(t, "jd 1992", jd(utc(1992, 4, 12, 0, 0)), julian.CalendarGregorianToJD(1992, 4, 12), 1e-9)
	d := fromJD(2451545.0).Sub(utc(2000, 1, 1, 12, 0))
	if d > time.Millisecond || d < -time.Millisecond {
		t.Errorf("fromJD(2451545) off by %v", d)
	}
}

func TestSunEquatorialBook(t *testing.T) {
	// v3/solar/solar_test.go, ExampleApparentEquatorial (example 25.a).
	ra, dec := sunEquatorial(julian.CalendarGregorianToJD(1992, 10, 13))
	near(t, "ra", ra, (13+13.0/60+31.4/3600)*15, 0.1*15/3600)
	near(t, "dec", dec, -(7 + 47.0/60 + 6.0/3600), 1.0/3600)
}

func TestMoonBook(t *testing.T) {
	// v3/moonposition/moonposition_test.go, ExamplePosition and ExampleParallax (47.a).
	j := julian.CalendarGregorianToJD(1992, 4, 12)
	lon, lat, d := moonGeometric(j)
	near(t, "lon", lon, 133.162655, 5e-7)
	near(t, "lat", lat, -3.229126, 5e-7)
	near(t, "distKm", d, 368409.7, 0.05)
	near(t, "h0", moonH0(d), 0.7275*0.991990-34.0/60, 4e-7+1e-9)
}

func TestIlluminationBook(t *testing.T) {
	// v3/moonillum/moonillum_test.go, TestPhaseAngleEcl (example 48.a).
	j := julian.CalendarGregorianToJD(1992, 4, 12)
	near(t, "phaseAngle", phaseAngle(j), 69.0756, 69.0756*1e-4)
	m := MoonAt(utc(1992, 4, 12, 0, 0))
	near(t, "illumination", m.Illumination, (1+math.Cos(69.0756/rad2deg))/2, 1e-4)
}

func TestPhaseBook(t *testing.T) {
	// v3/moonphase/moonphase_test.go, ExampleNew (49.a) and ExampleLast (49.b).
	n := phaseJDE("new", 1977.13)
	near(t, "new", n, 2443192.65118, 5e-6)
	l := phaseJDE("last-quarter", 2044.04)
	near(t, "last", l, 2467636.49186, 5e-6)
	for _, x := range []float64{n, l} {
		near(t, "round trip", jd(fromJD(x)), x, 1e-8)
	}
}

func TestRefractionBook(t *testing.T) {
	// v3/refraction/refract_test.go, Example (example 16.a).
	h0 := unit.AngleFromDeg(0.5)
	tL := h0 - refraction.Bennett(h0)
	tU := tL + unit.AngleFromMin(32)
	near(t, "refract", refract(tU.Deg())*60, 24.618, 0.001)
}

func TestRefractLimits(t *testing.T) {
	between(t, "refract(-1)", refract(-1), 0.64, 0.66)
	between(t, "refract(90)", refract(90), -0.0001, 0)
	if r := refract(-1.0001); r != 0 {
		t.Errorf("refract(-1.0001) = %v", r)
	}
	for h := -1.0; h <= 90; h += 0.01 {
		between(t, "refract", refract(h), -0.001, 0.7)
	}
	loc := denver.loc(t)
	for tm := time.Date(2026, 1, 1, 0, 0, 0, 0, loc); tm.Year() == 2026; tm = tm.Add(time.Hour) {
		d := Elevation(denver.p, tm) - SunAltitude(denver.p, tm)
		if SunAltitude(denver.p, tm) >= -1 {
			between(t, "elevation-altitude", d, -0.001, 0.7)
		} else if d != 0 {
			t.Fatalf("refraction %v below -1° at %v", d, tm)
		}
	}
}

func TestPhaseKey(t *testing.T) {
	for _, c := range []struct {
		e    float64
		want string
	}{
		{0, "new"}, {22.4999, "new"}, {22.5, "waxing-crescent"}, {67.5, "first-quarter"},
		{90, "first-quarter"}, {112.5, "waxing-gibbous"}, {157.5, "full"}, {202.5, "waning-gibbous"},
		{247.5, "last-quarter"}, {292.5, "waning-crescent"}, {337.5, "new"}, {359.99, "new"},
	} {
		if got := phaseKey(c.e); got != c.want {
			t.Errorf("phaseKey(%v) = %s, want %s", c.e, got, c.want)
		}
	}
}

func TestLongitudeSign(t *testing.T) {
	for _, c := range []struct {
		p Place
		t time.Time
	}{
		{denver.p, utc(2026, 6, 21, 18, 0)},
		{sydney.p, utc(2026, 1, 15, 2, 0)},
	} {
		j := jd(c.t)
		ra, dec := sunEquatorial(j)
		st := sidereal.Apparent(j)
		_, h := coord.EqToHz(unit.RAFromDeg(ra), unit.AngleFromDeg(dec), unit.AngleFromDeg(c.p.Lat),
			unit.AngleFromDeg(-c.p.Lon), st)
		near(t, "SunAltitude", SunAltitude(c.p, c.t), h.Deg(), 1e-5)
	}
}

// --- cross-check against meeus's rise package ---

// meeusPlace flips the longitude to meeus's west-positive convention.
func meeusPlace(p Place) globe.Coord {
	return globe.Coord{Lat: unit.AngleFromDeg(p.Lat), Lon: unit.AngleFromDeg(-p.Lon)}
}

// meeusEvents returns the rises and sets rise.Times finds around a local day.
func meeusEvents(p Place, moon bool, localNoon time.Time) (rises, sets []time.Time) {
	y, m, d := localNoon.UTC().Date()
	for off := -1; off <= 1; off++ {
		u := time.Date(y, m, d+off, 0, 0, 0, 0, time.UTC)
		jd0 := julian.CalendarGregorianToJD(u.Year(), int(u.Month()), float64(u.Day()))
		var ra [3]unit.RA
		var dec [3]unit.Angle
		for i := range ra {
			j := jd0 + float64(i-1)
			var r, dl float64
			if moon {
				r, dl = moonEquatorial(j)
			} else {
				r, dl = sunEquatorial(j)
			}
			ra[i], dec[i] = unit.RAFromDeg(r), unit.AngleFromDeg(dl)
		}
		for _, i := range []int{0, 2} {
			switch diff := ra[i].Rad() - ra[1].Rad(); {
			case diff > math.Pi:
				ra[i] -= 2 * math.Pi
			case diff < -math.Pi:
				ra[i] += 2 * math.Pi
			}
		}
		h0 := rise.Stdh0Solar
		if moon {
			_, _, dist := moonGeometric(jd0)
			h0 = rise.Stdh0Lunar(moonposition.Parallax(dist))
		}
		tr, _, ts, err := rise.Times(meeusPlace(p), 0, h0, sidereal.Apparent0UT(jd0), ra[:], dec[:])
		if err != nil {
			continue
		}
		rises = append(rises, u.Add(time.Duration(tr.Sec()*float64(time.Second))))
		sets = append(sets, u.Add(time.Duration(ts.Sec()*float64(time.Second))))
	}
	return rises, sets
}

// firstIn merges events less than an hour apart and returns the first inside [start, end).
func firstIn(ev []time.Time, start, end time.Time) time.Time {
	var best time.Time
	for _, e := range ev {
		if e.Before(start) || !e.Before(end) {
			continue
		}
		if best.IsZero() || e.Before(best) {
			best = e
		}
	}
	return best
}

func TestCrossCheckMeeus(t *testing.T) {
	compared := 0
	for _, s := range []site{denver, london, sydney, equator} {
		loc := s.loc(t)
		for month := time.January; month <= time.December; month++ {
			for _, d := range []int{1, 15} {
				day := time.Date(2026, month, d, 0, 0, 0, 0, loc)
				start, end := dayBounds(day)
				noon := time.Date(2026, month, d, 12, 0, 0, 0, loc)
				for _, moon := range []bool{false, true} {
					var c Crossing
					tol := 60 * time.Second
					if moon {
						c = MoonCrossing(s.p, day)
						tol = 30 * time.Minute
					} else {
						c = SunCrossing(s.p, day, AltSunrise)
					}
					rises, sets := meeusEvents(s.p, moon, noon)
					for _, x := range []struct {
						name      string
						got, want time.Time
					}{
						{"rise", c.Rise, firstIn(rises, start, end)},
						{"set", c.Set, firstIn(sets, start, end)},
					} {
						if x.got.IsZero() || x.want.IsZero() {
							continue
						}
						if diff := x.got.Sub(x.want); diff > tol || diff < -tol {
							t.Errorf("%s %s moon=%v %v: %s %v, meeus %v (off %v)", s.name, day.Format("01-02"), moon, month, x.name, x.got, x.want, diff)
						}
						compared++
						// Crossings land on their thresholds.
						if moon {
							ra, dec, dist := moonEq(jd(x.got))
							a, _ := altitude(s.p, x.got, ra, dec)
							near(t, "moon h-h0", a-moonH0(dist), 0, 0.01)
						} else {
							near(t, "sun h-h0", SunAltitude(s.p, x.got), AltSunrise, 0.01)
						}
					}
				}
			}
		}
	}
	if compared < 300 {
		t.Errorf("only %d comparisons made", compared)
	}
}

// --- limits from geometry ---

func TestSolarNoonLimits(t *testing.T) {
	for _, c := range []struct {
		s      site
		y      int
		m      time.Month
		d      int
		lo, hi time.Time
	}{
		{denver, 2026, 6, 21, utc(2026, 6, 21, 18, 50), utc(2026, 6, 21, 19, 10)},
		{denver, 2026, 12, 21, utc(2026, 12, 21, 18, 50), utc(2026, 12, 21, 19, 10)},
		{sydney, 2026, 1, 15, utc(2026, 1, 15, 1, 45), utc(2026, 1, 15, 2, 15)},
	} {
		n := SolarNoon(c.s.p, time.Date(c.y, c.m, c.d, 12, 0, 0, 0, c.s.loc(t)))
		if n.Before(c.lo) || n.After(c.hi) {
			t.Errorf("%s %v noon = %v, want %v..%v", c.s.name, c.m, n.UTC(), c.lo, c.hi)
		}
	}
}

func dayLength(c Crossing) time.Duration { return c.Set.Sub(c.Rise) }

func TestDayLengthLimits(t *testing.T) {
	h := func(hh, mm int) time.Duration { return time.Duration(hh)*time.Hour + time.Duration(mm)*time.Minute }
	for _, c := range []struct {
		s      site
		m      time.Month
		d      int
		lo, hi time.Duration
	}{
		{denver, 12, 21, h(9, 15), h(9, 27)},
		{denver, 6, 21, h(14, 53), h(15, 5)},
		{equator, 3, 20, h(12, 4), h(12, 10)},
	} {
		day := time.Date(2026, c.m, c.d, 12, 0, 0, 0, c.s.loc(t))
		l := dayLength(SunCrossing(c.s.p, day, AltSunrise))
		if l < c.lo || l > c.hi {
			t.Errorf("%s %v-%d day length %v, want %v..%v", c.s.name, c.m, c.d, l, c.lo, c.hi)
		}
	}
}

func TestAstronomicalSummer(t *testing.T) {
	day := time.Date(2026, 6, 21, 12, 0, 0, 0, london.loc(t))
	if c := SunCrossing(london.p, day, AltAstronomical); c.Always != Above {
		t.Errorf("astronomical: %+v, want Above", c)
	}
	if c := SunCrossing(london.p, day, AltNautical); c.Always != Crosses {
		t.Errorf("nautical: %+v, want Crosses", c)
	}
}

func TestPolar(t *testing.T) {
	loc := longyearbyen.loc(t)
	for _, c := range []struct {
		m    time.Month
		want Always
	}{{6, Above}, {12, Below}} {
		day := time.Date(2026, c.m, 21, 12, 0, 0, 0, loc)
		cr := SunCrossing(longyearbyen.p, day, AltSunrise)
		if cr.Always != c.want || !cr.Rise.IsZero() || !cr.Set.IsZero() {
			t.Errorf("month %v: %+v, want %v with no times", c.m, cr, c.want)
		}
		if SolarNoon(longyearbyen.p, day).IsZero() {
			t.Errorf("month %v: no solar noon", c.m)
		}
	}
}

func TestMissingMoonEvents(t *testing.T) {
	loc := denver.loc(t)
	noRise, noSet := 0, 0
	for day := time.Date(2026, 1, 1, 0, 0, 0, 0, loc); day.Year() == 2026; day = day.AddDate(0, 0, 1) {
		c := MoonCrossing(denver.p, day)
		if c.Rise.IsZero() {
			noRise++
		}
		if c.Set.IsZero() {
			noSet++
		}
	}
	between(t, "days without moonrise", float64(noRise), 11, 14)
	between(t, "days without moonset", float64(noSet), 11, 14)
}

// --- consistency ---

func TestEventOrder(t *testing.T) {
	loc := denver.loc(t)
	for _, m := range []time.Month{6, 12} {
		day := time.Date(2026, m, 21, 12, 0, 0, 0, loc)
		ast := SunCrossing(denver.p, day, AltAstronomical)
		naut := SunCrossing(denver.p, day, AltNautical)
		civ := SunCrossing(denver.p, day, AltCivil)
		sun := SunCrossing(denver.p, day, AltSunrise)
		noon := SolarNoon(denver.p, day)
		gLow := SunCrossing(denver.p, day, AltGoldenLow)
		gHigh := SunCrossing(denver.p, day, AltGoldenHigh)
		seq := []time.Time{ast.Rise, naut.Rise, civ.Rise, sun.Rise, noon, sun.Set, civ.Set, naut.Set, ast.Set}
		for i := 1; i < len(seq); i++ {
			if !seq[i-1].Before(seq[i]) {
				t.Errorf("month %v: event %d (%v) not before %d (%v)", m, i-1, seq[i-1], i, seq[i])
			}
		}
		// Blue morning is rise of −6 to rise of −4, so these share their sources.
		if !civ.Rise.Equal(SunCrossing(denver.p, day, AltBlueLow).Rise) {
			t.Errorf("civil dawn differs from blue morning start")
		}
		if !gLow.Rise.Before(gHigh.Rise) || !gHigh.Rise.After(sun.Rise) || !gHigh.Rise.Before(noon) {
			t.Errorf("month %v: golden morning end %v outside sunrise..noon", m, gHigh.Rise)
		}
	}
}

func TestNoonIsHighest(t *testing.T) {
	for _, s := range []site{denver, london, sydney, equator} {
		loc := s.loc(t)
		for _, md := range [][2]int{{3, 20}, {6, 21}, {9, 23}, {12, 21}} {
			day := time.Date(2026, time.Month(md[0]), md[1], 0, 0, 0, 0, loc)
			start, end := dayBounds(day)
			best := math.Inf(-1)
			for tm := start; tm.Before(end); tm = tm.Add(time.Minute) {
				best = math.Max(best, Elevation(s.p, tm))
			}
			noon := SolarNoon(s.p, day)
			if noon.IsZero() {
				t.Errorf("%s %v: no noon", s.name, md)
				continue
			}
			if e := Elevation(s.p, noon); e < best-0.01 {
				t.Errorf("%s %v: noon elevation %v below sampled max %v", s.name, md, e, best)
			}
		}
	}
}

func TestDayLengthThroughYear(t *testing.T) {
	loc := denver.loc(t)
	length := func(d time.Time) time.Duration {
		return dayLength(SunCrossing(denver.p, d, AltSunrise))
	}
	check := func(from, to time.Time, sign time.Duration) {
		prev := length(from)
		for d := from.AddDate(0, 0, 1); !d.After(to); d = d.AddDate(0, 0, 1) {
			l := length(d)
			if (l-prev)*sign <= 0 {
				t.Fatalf("day length %v on %v after %v", l, d.Format("01-02"), prev)
			}
			prev = l
		}
	}
	check(time.Date(2026, 1, 1, 0, 0, 0, 0, loc), time.Date(2026, 6, 19, 0, 0, 0, 0, loc), 1)
	check(time.Date(2026, 6, 23, 0, 0, 0, 0, loc), time.Date(2026, 12, 19, 0, 0, 0, 0, loc), -1)
}

func TestNextPhases(t *testing.T) {
	order := map[string]int{"new": 0, "first-quarter": 1, "full": 2, "last-quarter": 3}
	wantKey := map[string]string{"new": "new", "first-quarter": "first-quarter", "full": "full", "last-quarter": "last-quarter"}
	for month := time.January; month <= time.December; month++ {
		start := utc(2026, month, 1, 0, 0)
		ev := NextPhases(start)
		if len(ev) != 4 {
			t.Fatalf("%v: %d events", month, len(ev))
		}
		seen := map[string]bool{}
		for i, e := range ev {
			seen[e.Phase] = true
			if !e.T.After(start) || e.T.Sub(start) > 31*24*time.Hour {
				t.Errorf("%v: %s at %v out of range", month, e.Phase, e.T)
			}
			if i > 0 {
				gap := e.T.Sub(ev[i-1].T).Hours() / 24
				between(t, "gap days", gap, 6, 9)
				if (order[ev[i-1].Phase]+1)%4 != order[e.Phase] {
					t.Errorf("%v: %s follows %s", month, e.Phase, ev[i-1].Phase)
				}
			}
			m := MoonAt(e.T)
			if m.Phase != wantKey[e.Phase] {
				t.Errorf("%v: MoonAt(%s) phase %s", month, e.Phase, m.Phase)
			}
			el := elongation(jd(e.T))
			target := float64(order[e.Phase] * 90)
			d := math.Abs(el - target)
			if d > 180 {
				d = 360 - d
			}
			if d > 1 {
				t.Errorf("%v: %s elongation %v", month, e.Phase, el)
			}
			switch e.Phase {
			case "new":
				between(t, "new illumination", m.Illumination, 0, 0.01)
			case "full":
				between(t, "full illumination", m.Illumination, 0.99, 1)
			default:
				near(t, "quarter illumination", m.Illumination, 0.5, 0.02)
			}
		}
		if len(seen) != 4 {
			t.Errorf("%v: phases %v", month, seen)
		}
	}
}

func TestIlluminationRange(t *testing.T) {
	for tm := utc(2026, 1, 1, 0, 0); tm.Before(utc(2026, 3, 2, 0, 0)); tm = tm.Add(time.Hour) {
		between(t, "illumination", MoonAt(tm).Illumination, 0, 1)
	}
}
