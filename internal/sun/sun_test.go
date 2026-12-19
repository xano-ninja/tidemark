package sun

import (
	"testing"
	"time"
)

func TestDaylight(t *testing.T) {
	tests := []struct {
		name     string
		tz       string
		lat, lon float64
		date     string
		rise     string
		set      string
	}{
		{"seattle summer", "America/Los_Angeles", 47.6026, -122.3393, "2026-06-21", "05:11", "21:10"},
		{"seattle autumn", "America/Los_Angeles", 47.6026, -122.3393, "2026-11-09", "07:05", "16:40"},
		{"greenwich winter", "Europe/London", 51.4769, 0, "2026-12-21", "08:03", "15:52"},
		{"rio summer", "America/Sao_Paulo", -22.9068, -43.1729, "2026-12-21", "05:04", "18:36"},
		{"auckland summer", "Pacific/Auckland", -36.85, 174.76, "2026-12-21", "05:58", "20:39"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			loc, err := time.LoadLocation(tt.tz)
			if err != nil {
				t.Skip(err)
			}
			day, _ := time.ParseInLocation("2006-01-02", tt.date, loc)
			rise, set := Daylight(day, tt.lat, tt.lon)
			near(t, "rise", rise, tt.date+" "+tt.rise, loc)
			near(t, "set", set, tt.date+" "+tt.set, loc)
		})
	}
}

func near(t *testing.T, what string, got time.Time, want string, loc *time.Location) {
	t.Helper()
	w, _ := time.ParseInLocation("2006-01-02 15:04", want, loc)
	if d := got.Sub(w); d < -2*time.Minute || d > 2*time.Minute {
		t.Errorf("%s %s, want about %s", what, got.In(loc).Format("2006-01-02 15:04"), want)
	}
}

func TestDaylightPolar(t *testing.T) {
	loc, err := time.LoadLocation("Europe/Oslo")
	if err != nil {
		t.Skip(err)
	}
	const lat, lon = 69.6492, 18.9553
	winter := time.Date(2026, 12, 21, 0, 0, 0, 0, loc)
	if rise, set := Daylight(winter, lat, lon); !rise.Equal(set) {
		t.Errorf("polar night: %v to %v, want empty", rise, set)
	}
	summer := time.Date(2026, 6, 21, 15, 0, 0, 0, loc)
	rise, set := Daylight(summer, lat, lon)
	if want := time.Date(2026, 6, 21, 0, 0, 0, 0, loc); !rise.Equal(want) || !set.Equal(want.AddDate(0, 0, 1)) {
		t.Errorf("midnight sun: %v to %v, want whole day", rise, set)
	}
}
