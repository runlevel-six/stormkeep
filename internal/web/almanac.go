package web

import (
	"net/http"
	"time"

	"github.com/runlevel-six/stormkeep/internal/astro"
)

type almanacResponse struct {
	Time ts     `json:"time"`
	Date string `json:"date"`
	Sun  struct {
		Rise            ts     `json:"rise"`
		Set             ts     `json:"set"`
		Always          string `json:"always"`
		Noon            ts     `json:"noon"`
		DayLength       *int64 `json:"dayLength"`
		DayLengthChange *int64 `json:"dayLengthChange"`
		Elevation       num    `json:"elevation"`
	} `json:"sun"`
	Twilight struct {
		Civil        twilight `json:"civil"`
		Nautical     twilight `json:"nautical"`
		Astronomical twilight `json:"astronomical"`
	} `json:"twilight"`
	Golden periods `json:"golden"`
	Blue   periods `json:"blue"`
	Moon   struct {
		Phase        string       `json:"phase"`
		Illumination num          `json:"illumination"`
		Rise         ts           `json:"rise"`
		Set          ts           `json:"set"`
		Always       string       `json:"always"`
		Next         []phaseEvent `json:"next"`
	} `json:"moon"`
}

type twilight struct {
	Dawn   ts     `json:"dawn"`
	Dusk   ts     `json:"dusk"`
	Always string `json:"always"`
}

type period struct {
	Start ts `json:"start"`
	End   ts `json:"end"`
}

type periods struct {
	Morning period `json:"morning"`
	Evening period `json:"evening"`
}

type phaseEvent struct {
	Phase string `json:"phase"`
	T     ts     `json:"t"`
}

func (s *server) handleAlmanac(w http.ResponseWriter, _ *http.Request) {
	p := s.cfg.Place
	if p == nil {
		http.Error(w, "almanac needs WX_LATITUDE and WX_LONGITUDE", http.StatusNotFound)
		return
	}
	s.serveCached(w, "almanac", 30*time.Second, func() (any, error) {
		return buildAlmanac(*p, s.now()), nil
	})
}

func alwaysWord(a astro.Always) string {
	switch a {
	case astro.Above:
		return "above"
	case astro.Below:
		return "below"
	}
	return ""
}

// buildAlmanac assembles /api/almanac for the local day of now. It never
// includes the coordinates.
func buildAlmanac(p astro.Place, now time.Time) almanacResponse {
	var r almanacResponse
	r.Time = ts(now)
	r.Date = now.Format(time.DateOnly)

	sun := astro.SunCrossing(p, now, astro.AltSunrise)
	r.Sun.Rise, r.Sun.Set, r.Sun.Always = ts(sun.Rise), ts(sun.Set), alwaysWord(sun.Always)
	r.Sun.Noon = ts(astro.SolarNoon(p, now))
	r.Sun.Elevation = num(astro.Elevation(p, now))
	today, ok := dayLength(sun, now)
	if ok {
		r.Sun.DayLength = &today
		yesterday := now.AddDate(0, 0, -1)
		if y := astro.SunCrossing(p, yesterday, astro.AltSunrise); bothTimes(sun) && bothTimes(y) {
			change := today - y.Set.Unix() + y.Rise.Unix()
			r.Sun.DayLengthChange = &change
		}
	}

	tw := func(alt float64) twilight {
		c := astro.SunCrossing(p, now, alt)
		return twilight{Dawn: ts(c.Rise), Dusk: ts(c.Set), Always: alwaysWord(c.Always)}
	}
	r.Twilight.Civil = tw(astro.AltCivil)
	r.Twilight.Nautical = tw(astro.AltNautical)
	r.Twilight.Astronomical = tw(astro.AltAstronomical)

	golden := astro.SunCrossing(p, now, astro.AltGoldenLow)
	goldenHigh := astro.SunCrossing(p, now, astro.AltGoldenHigh)
	blue := astro.SunCrossing(p, now, astro.AltBlueLow)
	r.Golden = periods{
		Morning: period{ts(golden.Rise), ts(goldenHigh.Rise)},
		Evening: period{ts(goldenHigh.Set), ts(golden.Set)},
	}
	r.Blue = periods{
		Morning: period{ts(blue.Rise), ts(golden.Rise)},
		Evening: period{ts(golden.Set), ts(blue.Set)},
	}

	moon := astro.MoonCrossing(p, now)
	at := astro.MoonAt(now)
	r.Moon.Phase, r.Moon.Illumination = at.Phase, num(at.Illumination)
	r.Moon.Rise, r.Moon.Set, r.Moon.Always = ts(moon.Rise), ts(moon.Set), alwaysWord(moon.Always)
	r.Moon.Next = []phaseEvent{}
	for _, e := range astro.NextPhases(now) {
		r.Moon.Next = append(r.Moon.Next, phaseEvent{e.Phase, ts(e.T)})
	}
	return r
}

func bothTimes(c astro.Crossing) bool { return !c.Rise.IsZero() && !c.Set.IsZero() }

// dayLength is the sun's time above the horizon in whole seconds. It is not
// known when only one of rise and set happened.
func dayLength(c astro.Crossing, day time.Time) (int64, bool) {
	switch {
	case c.Always == astro.Above:
		start := time.Date(day.Year(), day.Month(), day.Day(), 0, 0, 0, 0, day.Location())
		return int64(start.AddDate(0, 0, 1).Sub(start) / time.Second), true
	case c.Always == astro.Below:
		return 0, true
	case bothTimes(c):
		return c.Set.Unix() - c.Rise.Unix(), true
	}
	return 0, false
}
