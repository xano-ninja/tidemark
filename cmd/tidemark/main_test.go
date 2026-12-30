package main

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/gustavosilva/tidemark/internal/dhn"
)

const dhnTables = "../../internal/dhn/testdata"

func run(t *testing.T, args ...string) (string, error) {
	t.Helper()
	t.Cleanup(func() { refresh, sourceName, dhnDir = false, "noaa", "" })
	var buf bytes.Buffer
	cmd := rootCmd()
	cmd.SetOut(&buf)
	cmd.SetArgs(args)
	err := cmd.Execute()
	return buf.String(), err
}

func TestDHNStations(t *testing.T) {
	out, err := run(t, "--source", "dhn", "--dhn-dir", dhnTables, "stations", "santos")
	if err != nil {
		t.Fatal(err)
	}
	want := "santos  PORTO DE SANTOS - TORRE GRANDE (ESTADO DE SÃO PAULO)  -23.9983  -46.2983  Etc/GMT+3\n"
	if out != want {
		t.Errorf("got %q, want %q", out, want)
	}
}

func TestSourceErrors(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "none")
	tests := []struct {
		args []string
		want string
	}{
		{[]string{"--source", "xyz", "stations"}, `unknown source "xyz", want noaa or dhn`},
		{[]string{"--source", "dhn", "--dhn-dir", missing, "stations"}, "dhn tables: stat " + missing + ": no such file or directory"},
	}
	for _, tt := range tests {
		_, err := run(t, tt.args...)
		if err == nil || err.Error() != tt.want {
			t.Errorf("%v: got %v, want %q", tt.args, err, tt.want)
		}
	}
}

func TestPrintDaysDHN(t *testing.T) {
	src := dhn.New(os.DirFS(dhnTables))
	now := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)
	var buf bytes.Buffer
	if err := printDays(context.Background(), &buf, src, "santos", now, 2); err != nil {
		t.Fatal(err)
	}
	out := buf.String()
	for _, want := range []string{"(santos)\n", "Thu 01 Jan  03:28  high   1.20 m", "Fri 02 Jan  22:47  low    0.50 m"} {
		if !strings.Contains(out, want) {
			t.Errorf("output missing %q:\n%s", want, out)
		}
	}
	if n := strings.Count(out, " m\n"); n != 8 {
		t.Errorf("got %d extremes, want 8:\n%s", n, out)
	}
}
