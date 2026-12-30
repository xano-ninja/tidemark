package dhn

import (
	"context"
	"os"
	"testing"
	"testing/fstest"
	"time"

	"github.com/gustavosilva/tidemark/internal/tide"
)

func TestStations(t *testing.T) {
	got, err := New(os.DirFS("testdata")).Stations(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	want := []tide.Station{
		{ID: "fiscal", Name: "PORTO DO RIO DE JANEIRO - ILHA FISCAL (ESTADO DO RIO DE JANEIRO)", Lat: -22.8967, Lon: -43.1667, Timezone: "Etc/GMT+3"},
		{ID: "santos", Name: "PORTO DE SANTOS - TORRE GRANDE (ESTADO DE SÃO PAULO)", Lat: -23.9983, Lon: -46.2983, Timezone: "Etc/GMT+3"},
	}
	if len(got) != len(want) {
		t.Fatalf("got %d stations, want %d: %+v", len(got), len(want), got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("station %d: got %+v, want %+v", i, got[i], want[i])
		}
	}
}

func TestStationsSkipsOtherFiles(t *testing.T) {
	b, err := os.ReadFile("testdata/santos-2026.txt")
	if err != nil {
		t.Fatal(err)
	}
	fsys := fstest.MapFS{
		"santos-2026.txt":  {Data: b},
		"santos-2026.pdf":  {Data: []byte("%PDF")},
		"notes.txt":        {Data: []byte("x")},
		"old-2020.txt/x":   {Data: []byte("x")},
		"santos-2025.txt~": {Data: []byte("x")},
		"santos-26.txt":    {Data: []byte("x")},
	}
	got, err := New(fsys).Stations(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].ID != "santos" {
		t.Errorf("got %+v", got)
	}
}

func TestStationsBadTable(t *testing.T) {
	fsys := fstest.MapFS{"x-2026.txt": {Data: []byte(header)}}
	_, err := New(fsys).Stations(context.Background())
	if err == nil || err.Error() != "dhn: x-2026.txt: no predictions" {
		t.Errorf("got %v", err)
	}
}

func TestExtremes(t *testing.T) {
	utc := func(y, m, d, h int) time.Time { return time.Date(y, time.Month(m), d, h, 0, 0, 0, time.UTC) }
	tests := []struct {
		name     string
		id       string
		from, to time.Time
		want     int
		err      string
	}{
		{"one day", "santos", utc(2026, 1, 1, 3), utc(2026, 1, 2, 3), 4, ""},
		{"whole table", "santos", utc(2026, 1, 1, 0), utc(2026, 1, 8, 0), 12, ""},
		{"across years", "fiscal", utc(2025, 12, 31, 12), utc(2026, 1, 1, 12), 3, ""},
		{"before first table", "santos", utc(2025, 12, 31, 0), utc(2026, 1, 1, 3), 0, "dhn: no table for santos covering 2025-12-31"},
		{"partly covered", "santos", utc(2025, 12, 31, 0), utc(2026, 1, 1, 7), 1, ""},
		{"after last table", "santos", utc(2027, 1, 1, 3), utc(2027, 1, 8, 3), 0, "dhn: no table for santos covering 2027-01-01"},
		{"unknown", "nowhere", utc(2026, 1, 1, 3), utc(2026, 1, 2, 3), 0, "dhn: no table for nowhere covering 2026-01-01"},
		{"path", "../dhn/testdata/santos", utc(2026, 1, 1, 3), utc(2026, 1, 2, 3), 0, "dhn: no table for ../dhn/testdata/santos covering 2026-01-01"},
	}
	s := New(os.DirFS("testdata"))
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := s.Extremes(context.Background(), tt.id, tt.from, tt.to)
			if tt.err != "" {
				if err == nil || err.Error() != tt.err {
					t.Fatalf("got %v, want %q", err, tt.err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if len(got) != tt.want {
				t.Fatalf("got %d extremes, want %d", len(got), tt.want)
			}
			for i, e := range got {
				if e.Time.Before(tt.from) || !e.Time.Before(tt.to) {
					t.Errorf("%v outside [%v, %v)", e.Time, tt.from, tt.to)
				}
				if i > 0 && !got[i-1].Time.Before(e.Time) {
					t.Errorf("not sorted at %d", i)
				}
			}
		})
	}
}

func TestExtremesWrongYear(t *testing.T) {
	b, err := os.ReadFile("testdata/fiscal-2025.txt")
	if err != nil {
		t.Fatal(err)
	}
	s := New(fstest.MapFS{"fiscal-2026.txt": {Data: b}})
	_, err = s.Extremes(context.Background(), "fiscal", time.Date(2026, 1, 1, 3, 0, 0, 0, time.UTC), time.Date(2026, 1, 2, 3, 0, 0, 0, time.UTC))
	if err == nil || err.Error() != "dhn: fiscal-2026.txt: Ano is 2025" {
		t.Errorf("got %v", err)
	}
}
