// Package sun computes sunrise and sunset with the sunrise equation,
// which is good to about a minute away from the poles.
package sun

import (
	"math"
	"time"
)

const j2000 = 2451545.0

// Daylight returns sunrise and sunset for the local day of day (taken in
// day's location) at lat, lon in degrees, east positive. When the sun does
// not set it returns the whole day; when it does not rise, an empty span
// at midnight.
func Daylight(day time.Time, lat, lon float64) (rise, set time.Time) {
	y, m, d := day.Date()
	start := time.Date(y, m, d, 0, 0, 0, 0, day.Location())
	noon := time.Date(y, m, d, 12, 0, 0, 0, day.Location())

	n := math.Round(julian(noon) - j2000 + lon/360)
	js := n - lon/360
	ma := math.Mod(357.5291+0.98560028*js, 360)
	c := 1.9148*sin(ma) + 0.02*sin(2*ma) + 0.0003*sin(3*ma)
	lam := math.Mod(ma+c+180+102.9372, 360)
	transit := j2000 + js + 0.0053*sin(ma) - 0.0069*sin(2*lam)
	sd := sin(lam) * sin(23.4397)
	cd := math.Cos(math.Asin(sd))
	cw := (sin(-0.833) - sin(lat)*sd) / (math.Cos(rad(lat)) * cd)
	switch {
	case cw < -1:
		return start, start.AddDate(0, 0, 1)
	case cw > 1:
		return start, start
	}
	w := math.Acos(cw) * 180 / math.Pi / 360
	return fromJulian(transit - w).In(day.Location()), fromJulian(transit + w).In(day.Location())
}

func julian(t time.Time) float64 {
	return float64(t.Unix())/86400 + 2440587.5
}

func fromJulian(j float64) time.Time {
	return time.Unix(0, int64((j-2440587.5)*86400*1e9)).UTC()
}

func rad(deg float64) float64 { return deg * math.Pi / 180 }

func sin(deg float64) float64 { return math.Sin(rad(deg)) }
