package main

import (
	"strings"
	"testing"
)

func TestLoadConfigPlace(t *testing.T) {
	for _, tt := range []struct {
		name, lat, lon string
		on             bool
		errHas         string
		wantLat        float64
		wantLon        float64
	}{
		{name: "both empty"},
		{name: "both set", lat: "39.74", lon: "-104.99", on: true, wantLat: 39.74, wantLon: -104.99},
		{name: "zero and zero", lat: "0", lon: "0", on: true},
		{name: "limits", lat: "-90", lon: "180", on: true, wantLat: -90, wantLon: 180},
		{name: "only latitude", lat: "39.74", errHas: "WX_LONGITUDE"},
		{name: "only longitude", lon: "10", errHas: "WX_LATITUDE"},
		{name: "unparsable latitude", lat: "north", lon: "10", errHas: "WX_LATITUDE"},
		{name: "unparsable longitude", lat: "10", lon: "1e", errHas: "WX_LONGITUDE"},
		{name: "latitude out of range", lat: "90.5", lon: "10", errHas: "WX_LATITUDE"},
		{name: "longitude out of range", lat: "10", lon: "-180.1", errHas: "WX_LONGITUDE"},
		{name: "nan", lat: "NaN", lon: "10", errHas: "WX_LATITUDE"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("WX_LATITUDE", tt.lat)
			t.Setenv("WX_LONGITUDE", tt.lon)
			c, err := loadConfig()
			if tt.errHas != "" {
				if err == nil || !strings.Contains(err.Error(), tt.errHas) {
					t.Fatalf("error %v, want one naming %s", err, tt.errHas)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if (c.place != nil) != tt.on {
				t.Fatalf("place %v, want on=%v", c.place, tt.on)
			}
			if tt.on && (c.place.Lat != tt.wantLat || c.place.Lon != tt.wantLon) {
				t.Errorf("place %+v, want %v, %v", *c.place, tt.wantLat, tt.wantLon)
			}
		})
	}
}

func TestLoadConfigPlaceJoinsOtherErrors(t *testing.T) {
	t.Setenv("WX_UNITS", "furlongs")
	t.Setenv("WX_LATITUDE", "99")
	t.Setenv("WX_LONGITUDE", "0")
	_, err := loadConfig()
	if err == nil || !strings.Contains(err.Error(), "WX_UNITS") || !strings.Contains(err.Error(), "WX_LATITUDE") {
		t.Errorf("error %v, want both WX_UNITS and WX_LATITUDE", err)
	}
}
