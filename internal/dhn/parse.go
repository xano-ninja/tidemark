// Package dhn implements tide.Source over the tide tables published by the
// Brazilian Navy (DHN), one table per station and year.
//
// The tables are published as PDFs. Parse reads their text, as written by
// pdftotext: a header with the station name, Latitude, Longitude, Fuso and
// Ano, then one line per day with the date and its first time and height,
// and a line for each further time and height of that day. Times are local
// in the table's Fuso and heights are metres above chart datum.
package dhn

import (
	"bufio"
	"fmt"
	"io"
	"math"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/gustavosilva/tidemark/internal/tide"
)

// Table is one station's predictions for a year.
type Table struct {
	Name     string
	Lat, Lon float64
	Offset   int // hours east of UTC
	Year     int
	Extremes []tide.Extreme
}

var (
	coordRe = regexp.MustCompile(`(\d{1,3})\s*[º°]\s*(\d{1,2}(?:[.,]\d+)?)\s*['’]?\s*([NSEWO])`)
	fusoRe  = regexp.MustCompile(`Fuso:?\s*([+-]?\d{1,2})(?:[.,](\d+))?`)
	anoRe   = regexp.MustCompile(`Ano:?\s*(\d{4})`)
	dateRe  = regexp.MustCompile(`\b(\d{2})/(\d{2})/(\d{4})\b`)
	pairsRe = regexp.MustCompile(`^(?:\s*\d{4}\s+-?\d+[.,]\d+)+\s*$`)
	pairRe  = regexp.MustCompile(`(\d{2})(\d{2})\s+(-?\d+[.,]\d+)`)
)

// Parse reads one station table. Lines that are neither header fields nor
// predictions, such as page titles and column headings, are skipped.
func Parse(r io.Reader) (Table, error) {
	var (
		t               Table
		prev            string
		lat, lon        float64
		fuso, year      int
		hasLat, hasLon  bool
		hasFuso, hasAno bool
		loc             *time.Location
		day             time.Time
	)
	sc := bufio.NewScanner(r)
	for n := 1; sc.Scan(); n++ {
		line := strings.TrimSpace(strings.Trim(sc.Text(), "\f"))
		if line == "" {
			continue
		}
		lineErr := func(format string, a ...any) error {
			return fmt.Errorf("line %d: %s", n, fmt.Sprintf(format, a...))
		}

		if loc == nil {
			if i := strings.Index(line, "Latitude"); i >= 0 {
				v, err := coord(line[i:], "NS")
				if err != nil {
					return t, lineErr("Latitude: %v", err)
				}
				lat, hasLat = v, true
				if name := strings.TrimSpace(line[:i]); name != "" {
					prev = name
				}
				t.Name = strings.Join(strings.Fields(prev), " ")
			}
			if i := strings.Index(line, "Longitude"); i >= 0 {
				v, err := coord(line[i:], "EWO")
				if err != nil {
					return t, lineErr("Longitude: %v", err)
				}
				lon, hasLon = v, true
			}
			if m := fusoRe.FindStringSubmatch(line); m != nil {
				if strings.Trim(m[2], "0") != "" {
					return t, lineErr("fractional Fuso %s.%s", m[1], m[2])
				}
				fuso, _ = strconv.Atoi(m[1])
				hasFuso = true
			}
			if m := anoRe.FindStringSubmatch(line); m != nil {
				year, _ = strconv.Atoi(m[1])
				hasAno = true
			}
		}

		rest := line
		if m := dateRe.FindStringSubmatchIndex(line); m != nil {
			if loc == nil {
				switch {
				case !hasLat:
					return t, lineErr("no Latitude before first day")
				case !hasLon:
					return t, lineErr("no Longitude before first day")
				case !hasFuso:
					return t, lineErr("no Fuso before first day")
				case !hasAno:
					return t, lineErr("no Ano before first day")
				}
				t.Lat, t.Lon, t.Offset, t.Year = lat, lon, fuso, year
				loc = time.FixedZone("", fuso*3600)
			}
			d, _ := strconv.Atoi(line[m[2]:m[3]])
			mo, _ := strconv.Atoi(line[m[4]:m[5]])
			y, _ := strconv.Atoi(line[m[6]:m[7]])
			day = time.Date(y, time.Month(mo), d, 0, 0, 0, 0, loc)
			if day.Day() != d || int(day.Month()) != mo {
				return t, lineErr("bad date %s", line[m[0]:m[1]])
			}
			if y != t.Year {
				return t, lineErr("date %s outside Ano %d", line[m[0]:m[1]], t.Year)
			}
			rest = line[m[1]:]
			if !pairsRe.MatchString(rest) {
				return t, lineErr("want time and height after date, got %q", strings.TrimSpace(rest))
			}
		} else if !pairsRe.MatchString(line) || loc == nil {
			prev = line
			continue
		}

		for _, p := range pairRe.FindAllStringSubmatch(rest, -1) {
			h, _ := strconv.Atoi(p[1])
			mi, _ := strconv.Atoi(p[2])
			if h > 23 || mi > 59 {
				return t, lineErr("bad time %s%s", p[1], p[2])
			}
			ht, err := strconv.ParseFloat(strings.Replace(p[3], ",", ".", 1), 64)
			if err != nil {
				return t, lineErr("bad height %q", p[3])
			}
			e := tide.Extreme{Time: day.Add(time.Duration(h)*time.Hour + time.Duration(mi)*time.Minute).UTC(), Height: ht}
			if k := len(t.Extremes); k > 0 && !t.Extremes[k-1].Time.Before(e.Time) {
				return t, lineErr("%s%s is not after the previous time", p[1], p[2])
			}
			t.Extremes = append(t.Extremes, e)
		}
	}
	if err := sc.Err(); err != nil {
		return t, err
	}
	if loc == nil {
		return t, fmt.Errorf("no predictions")
	}
	kinds(t.Extremes)
	return t, nil
}

// Zone returns the IANA name of the table's fixed offset.
func (t Table) Zone() string {
	switch {
	case t.Offset == 0:
		return "UTC"
	case t.Offset < 0:
		return fmt.Sprintf("Etc/GMT+%d", -t.Offset)
	default:
		return fmt.Sprintf("Etc/GMT-%d", t.Offset)
	}
}

// coord reads the first degrees and decimal minutes in s, such as
// 23º 59,0' S. West is written W or O.
func coord(s, hemis string) (float64, error) {
	m := coordRe.FindStringSubmatch(s)
	if m == nil || !strings.Contains(hemis, m[3]) {
		return 0, fmt.Errorf("want degrees, minutes and one of %s", hemis)
	}
	deg, _ := strconv.ParseFloat(m[1], 64)
	mins, _ := strconv.ParseFloat(strings.Replace(m[2], ",", ".", 1), 64)
	if mins >= 60 {
		return 0, fmt.Errorf("bad minutes %s", m[2])
	}
	v := deg + mins/60
	if m[3] == "S" || m[3] == "W" || m[3] == "O" {
		v = -v
	}
	return math.Round(v*1e4) / 1e4, nil
}

// kinds marks each extreme high or low against its neighbours, since the
// tables only list times and heights.
func kinds(es []tide.Extreme) {
	for i := range es {
		high := false
		switch {
		case i+1 < len(es) && es[i].Height != es[i+1].Height:
			high = es[i].Height > es[i+1].Height
		case i > 0 && es[i].Height != es[i-1].Height:
			high = es[i].Height > es[i-1].Height
		case i > 0:
			high = es[i-1].Kind == tide.Low
		}
		es[i].Kind = tide.Low
		if high {
			es[i].Kind = tide.High
		}
	}
}
