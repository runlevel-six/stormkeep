package web

import (
	"net/http"
	"net/netip"
	"strings"
	"testing"
	"time"
	_ "time/tzdata"

	"github.com/runlevel-six/stormkeep/internal/astro"
	"github.com/runlevel-six/stormkeep/internal/live"
)

func almanacHandler(t *testing.T, p *astro.Place, now *time.Time) http.Handler {
	t.Helper()
	_, h := newServer(Config{Place: p, Station: live.New(""), Now: func() time.Time { return *now }})
	return h
}

func loadLoc(t *testing.T, name string) *time.Location {
	t.Helper()
	l, err := time.LoadLocation(name)
	if err != nil {
		t.Fatal(err)
	}
	return l
}

func TestAlmanacNoPlace(t *testing.T) {
	now := time.Date(2026, 12, 5, 12, 0, 0, 0, time.UTC)
	w := get(t, almanacHandler(t, nil, &now), "/api/almanac", "")
	if w.Code != http.StatusNotFound || !strings.Contains(w.Body.String(), "almanac needs WX_LATITUDE and WX_LONGITUDE") {
		t.Errorf("%d %q, want 404 naming the variables", w.Code, w.Body.String())
	}
}

func TestAlmanacShape(t *testing.T) {
	denver := loadLoc(t, "America/Denver")
	now := time.Date(2026, 12, 5, 21, 30, 0, 0, denver) // 04:30 UTC on the 6th
	p := &astro.Place{Lat: 39.74, Lon: -104.99}
	w := get(t, almanacHandler(t, p, &now), "/api/almanac", "")
	if w.Code != http.StatusOK {
		t.Fatalf("status %d: %s", w.Code, w.Body)
	}
	body := w.Body.String()
	for _, c := range []string{"39.74", "104.99"} {
		if strings.Contains(body, c) {
			t.Errorf("body contains the coordinate %s", c)
		}
	}
	m := decode(t, w)
	if m["date"] != "2026-12-05" {
		t.Errorf("date %v, want 2026-12-05", m["date"])
	}
	if m["time"] != float64(now.Unix()) {
		t.Errorf("time %v", m["time"])
	}
	sun := m["sun"].(map[string]any)
	for _, k := range []string{"rise", "set", "always", "noon", "dayLength", "dayLengthChange", "elevation"} {
		if v, ok := sun[k]; !ok || (v == nil) {
			t.Errorf("sun.%s = %v", k, v)
		}
	}
	if sun["always"] != "" {
		t.Errorf("sun.always = %v", sun["always"])
	}
	if got, want := sun["dayLength"].(float64), sun["set"].(float64)-sun["rise"].(float64); got < want-1 || got > want+1 {
		t.Errorf("dayLength %v, set−rise %v", got, want)
	}
	if c := sun["dayLengthChange"].(float64); c > 0 || c < -300 {
		t.Errorf("dayLengthChange %v: days shorten by about a minute in early December", c)
	}
	tw := m["twilight"].(map[string]any)
	for _, k := range []string{"civil", "nautical", "astronomical"} {
		e := tw[k].(map[string]any)
		if e["dawn"] == nil || e["dusk"] == nil || e["always"] != "" {
			t.Errorf("twilight.%s = %v", k, e)
		}
	}
	for _, g := range []string{"golden", "blue"} {
		for _, part := range []string{"morning", "evening"} {
			e := m[g].(map[string]any)[part].(map[string]any)
			if e["start"] == nil || e["end"] == nil {
				t.Errorf("%s.%s = %v", g, part, e)
			}
		}
	}
	moon := m["moon"].(map[string]any)
	for _, k := range []string{"phase", "illumination", "always", "next"} {
		if _, ok := moon[k]; !ok {
			t.Errorf("moon.%s missing", k)
		}
	}
	next := moon["next"].([]any)
	if len(next) != 4 {
		t.Fatalf("%d next phases", len(next))
	}
	for i := 1; i < len(next); i++ {
		if next[i].(map[string]any)["t"].(float64) <= next[i-1].(map[string]any)["t"].(float64) {
			t.Errorf("next phases out of order: %v", next)
		}
	}
}

func TestAlmanacPolarDay(t *testing.T) {
	loc := loadLoc(t, "Arctic/Longyearbyen")
	now := time.Date(2026, 6, 21, 12, 0, 0, 0, loc)
	p := &astro.Place{Lat: 78.22, Lon: 15.65}
	m := decode(t, get(t, almanacHandler(t, p, &now), "/api/almanac", ""))
	sun := m["sun"].(map[string]any)
	if sun["always"] != "above" || sun["rise"] != nil || sun["set"] != nil {
		t.Errorf("sun = %v, want above with null rise and set", sun)
	}
	if sun["dayLength"] != 86400.0 {
		t.Errorf("dayLength %v, want 86400", sun["dayLength"])
	}
	if v, ok := sun["dayLengthChange"]; !ok || v != nil {
		t.Errorf("dayLengthChange %v, want null", v)
	}
}

func TestAlmanacCache(t *testing.T) {
	now := time.Date(2026, 12, 5, 12, 0, 0, 0, time.UTC)
	h := almanacHandler(t, &astro.Place{Lat: 39.74, Lon: -104.99}, &now)
	first := decode(t, get(t, h, "/api/almanac", ""))["time"]
	now = now.Add(20 * time.Second)
	if got := decode(t, get(t, h, "/api/almanac", ""))["time"]; got != first {
		t.Errorf("within 30 s: time %v, want the cached %v", got, first)
	}
	now = now.Add(11 * time.Second)
	if got := decode(t, get(t, h, "/api/almanac", ""))["time"]; got == first {
		t.Errorf("after 30 s: time still %v", got)
	}
}

func TestAlmanacAllowFrom(t *testing.T) {
	now := time.Date(2026, 12, 5, 12, 0, 0, 0, time.UTC)
	_, h := newServer(Config{
		Place: &astro.Place{Lat: 1, Lon: 1}, Station: live.New(""), Now: func() time.Time { return now },
		AllowFrom: []netip.Prefix{netip.MustParsePrefix("10.0.0.0/8")},
	})
	if w := get(t, h, "/api/almanac", "192.168.1.1:1234"); w.Code != http.StatusForbidden {
		t.Errorf("outside the allowlist: %d, want 403", w.Code)
	}
	if w := get(t, h, "/api/almanac", "10.1.2.3:1234"); w.Code != http.StatusOK {
		t.Errorf("inside the allowlist: %d, want 200", w.Code)
	}
}
