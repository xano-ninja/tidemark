package dhn

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/gustavosilva/tidemark/internal/tide"
)

// Source reads tables from a file system, one file per station and year
// named <station id>-<year>.txt.
type Source struct {
	fsys fs.FS
}

var _ tide.Source = (*Source)(nil)

func New(fsys fs.FS) *Source { return &Source{fsys: fsys} }

// Dir returns the default table directory.
func Dir() (string, error) {
	d, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(d, "tidemark", "dhn"), nil
}

func (s *Source) Name() string { return "dhn" }

var fileRe = regexp.MustCompile(`^(.+)-(\d{4})\.txt$`)

// Stations lists one station per ID, taken from its latest table.
func (s *Source) Stations(context.Context) ([]tide.Station, error) {
	ents, err := fs.ReadDir(s.fsys, ".")
	if err != nil {
		return nil, fmt.Errorf("dhn: %w", err)
	}
	latest := map[string]int{}
	for _, e := range ents {
		m := fileRe.FindStringSubmatch(e.Name())
		if m == nil || e.IsDir() {
			continue
		}
		if y, _ := strconv.Atoi(m[2]); y > latest[m[1]] {
			latest[m[1]] = y
		}
	}
	ids := make([]string, 0, len(latest))
	for id := range latest {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	out := make([]tide.Station, 0, len(ids))
	for _, id := range ids {
		t, err := s.table(id, latest[id])
		if err != nil {
			return nil, err
		}
		out = append(out, tide.Station{ID: id, Name: t.Name, Lat: t.Lat, Lon: t.Lon, Timezone: t.Zone()})
	}
	return out, nil
}

// Extremes returns predictions in [from, to) from whichever of the
// station's tables cover it. Years without a table are left out, so a
// range running past the last table is cut short rather than failing.
func (s *Source) Extremes(_ context.Context, stationID string, from, to time.Time) ([]tide.Extreme, error) {
	var out []tide.Extreme
	covered := false
	// Table years are local, and no zone is more than 14 hours from UTC.
	for y := from.Add(-14 * time.Hour).Year(); y <= to.Add(14*time.Hour).Year(); y++ {
		t, err := s.table(stationID, y)
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return nil, err
		}
		start := time.Date(y, 1, 1, 0, 0, 0, 0, time.FixedZone("", t.Offset*3600))
		if start.Before(to) && start.AddDate(1, 0, 0).After(from) {
			covered = true
		}
		for _, e := range t.Extremes {
			if !e.Time.Before(from) && e.Time.Before(to) {
				out = append(out, e)
			}
		}
	}
	if !covered {
		return nil, fmt.Errorf("dhn: no table for %s covering %s", stationID, from.UTC().Format("2006-01-02"))
	}
	return out, nil
}

func (s *Source) table(id string, year int) (Table, error) {
	name := fmt.Sprintf("%s-%d.txt", id, year)
	if strings.ContainsAny(id, `/\`) {
		return Table{}, &fs.PathError{Op: "open", Path: name, Err: fs.ErrNotExist}
	}
	f, err := s.fsys.Open(name)
	if err != nil {
		return Table{}, fmt.Errorf("dhn: %w", err)
	}
	defer f.Close()
	t, err := Parse(f)
	if err != nil {
		return Table{}, fmt.Errorf("dhn: %s: %w", name, err)
	}
	if t.Year != year {
		return Table{}, fmt.Errorf("dhn: %s: Ano is %d", name, t.Year)
	}
	return t, nil
}
