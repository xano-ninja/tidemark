package dhn

import (
	"os"
	"strings"
	"testing"
	"time"

	"github.com/gustavosilva/tidemark/internal/tide"
)

func TestParse(t *testing.T) {
	f, err := os.Open("testdata/santos-2026.txt")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	tb, err := Parse(f)
	if err != nil {
		t.Fatal(err)
	}
	if tb.Name != "PORTO DE SANTOS - TORRE GRANDE (ESTADO DE SÃO PAULO)" {
		t.Errorf("name %q", tb.Name)
	}
	if tb.Lat != -23.9983 || tb.Lon != -46.2983 || tb.Offset != -3 || tb.Year != 2026 {
		t.Errorf("header %v %v %v %v", tb.Lat, tb.Lon, tb.Offset, tb.Year)
	}
	if len(tb.Extremes) != 12 {
		t.Fatalf("got %d extremes, want 12", len(tb.Extremes))
	}
	utc := func(d, h, m int) time.Time { return time.Date(2026, 1, d, h, m, 0, 0, time.UTC) }
	for i, want := range []tide.Extreme{
		{Time: utc(1, 6, 28), Height: 1.2, Kind: tide.High},
		{Time: utc(1, 12, 47), Height: 0.2, Kind: tide.Low},
		{Time: utc(2, 1, 8), Height: 0.5, Kind: tide.Low},
		{Time: utc(3, 14, 10), Height: 0.0, Kind: tide.Low},
		{Time: utc(4, 2, 29), Height: 0.4, Kind: tide.Low},
	} {
		idx := []int{0, 1, 3, 9, 11}[i]
		if got := tb.Extremes[idx]; !got.Time.Equal(want.Time) || got.Height != want.Height || got.Kind != want.Kind {
			t.Errorf("extreme %d: got %+v, want %+v", idx, got, want)
		}
	}
	for i := 1; i < len(tb.Extremes); i++ {
		if tb.Extremes[i].Kind == tb.Extremes[i-1].Kind {
			t.Errorf("extremes %d and %d are both %s", i-1, i, tb.Extremes[i].Kind)
		}
	}
}

const header = "PORTO X\nLatitude: 1º 30,0' N   Longitude: 2º 15,0' O   Fuso: +02.0   Ano: 2026\n"

func TestParseHeader(t *testing.T) {
	tests := []struct {
		name     string
		in       string
		wantName string
		lat, lon float64
		offset   int
		zone     string
	}{
		{"north east", header + "01/01/2026 0100 1.0\n", "PORTO X", 1.5, -2.25, 2, "Etc/GMT-2"},
		{"name on header line", "TERMINAL  Y   Latitude: 3°06.0'S Longitude: 41°00.0'W\nFuso: -03.0 Ano: 2026\n01/01/2026 0100 1.0\n", "TERMINAL Y", -3.1, -41, -3, "Etc/GMT+3"},
		{"utc", "Z\nLatitude: 0º 0,0' N Longitude: 0º 0,0' E Fuso: 00.0 Ano: 2026\n01/01/2026 0100 1,0\n", "Z", 0, 0, 0, "UTC"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tb, err := Parse(strings.NewReader(tt.in))
			if err != nil {
				t.Fatal(err)
			}
			if tb.Name != tt.wantName || tb.Lat != tt.lat || tb.Lon != tt.lon || tb.Offset != tt.offset {
				t.Errorf("got %q %v %v %v", tb.Name, tb.Lat, tb.Lon, tb.Offset)
			}
			if tb.Zone() != tt.zone {
				t.Errorf("zone %q, want %q", tb.Zone(), tt.zone)
			}
			if _, err := time.LoadLocation(tb.Zone()); err != nil {
				t.Error(err)
			}
			want := time.Date(2026, 1, 1, 1-tt.offset, 0, 0, 0, time.UTC)
			if len(tb.Extremes) != 1 || !tb.Extremes[0].Time.Equal(want) || tb.Extremes[0].Height != 1 {
				t.Errorf("extremes %+v, want one at %v", tb.Extremes, want)
			}
		})
	}
}

func TestParseErrors(t *testing.T) {
	tests := []struct {
		name, in, want string
	}{
		{"empty", "", "no predictions"},
		{"header only", header, "no predictions"},
		{"no fuso", "X\nLatitude: 1º 0,0' S Longitude: 1º 0,0' W Ano: 2026\n01/01/2026 0100 1.0\n", "line 3: no Fuso before first day"},
		{"no latitude", "X\nLongitude: 1º 0,0' W Fuso: -03.0 Ano: 2026\n01/01/2026 0100 1.0\n", "line 3: no Latitude before first day"},
		{"bad hemisphere", "X\nLatitude: 1º 0,0' W\n", "line 2: Latitude: want degrees, minutes and one of NS"},
		{"bad minutes", "X\nLatitude: 1º 61,0' S\n", "line 2: Latitude: bad minutes 61,0"},
		{"fractional fuso", "X\nFuso: -03.5\n", "line 2: fractional Fuso -03.5"},
		{"bad date", header + "31/02/2026 0100 1.0\n", "line 3: bad date 31/02/2026"},
		{"other year", header + "01/01/2025 0100 1.0\n", "line 3: date 01/01/2025 outside Ano 2026"},
		{"no pair", header + "01/01/2026\n", `line 3: want time and height after date, got ""`},
		{"bad time", header + "01/01/2026 2460 1.0\n", "line 3: bad time 2460"},
		{"out of order", header + "01/01/2026 0500 1.0\n0400 0.2\n", "line 4: 0400 is not after the previous time"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := Parse(strings.NewReader(tt.in))
			if err == nil || err.Error() != tt.want {
				t.Errorf("got %v, want %q", err, tt.want)
			}
		})
	}
}

func TestKinds(t *testing.T) {
	tests := []struct {
		heights []float64
		want    string
	}{
		{[]float64{1.2, 0.2, 1.3, 0.5}, "HLHL"},
		{[]float64{0.1, 1.0, 0.2}, "LHL"},
		{[]float64{0.5, 0.5, 1.0}, "LLH"},
		{[]float64{1.0, 0.4, 0.4, 0.4}, "HLHL"},
		{[]float64{0.7}, "L"},
	}
	for _, tt := range tests {
		es := make([]tide.Extreme, len(tt.heights))
		for i, h := range tt.heights {
			es[i].Height = h
		}
		kinds(es)
		var got strings.Builder
		for _, e := range es {
			got.WriteString(strings.ToUpper(string(e.Kind[0])))
		}
		if got.String() != tt.want {
			t.Errorf("%v: got %s, want %s", tt.heights, got.String(), tt.want)
		}
	}
}
