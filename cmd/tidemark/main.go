package main

import (
	"fmt"
	"os"
	"strings"
	"text/tabwriter"

	"github.com/spf13/cobra"

	"github.com/gustavosilva/tidemark/internal/cache"
	"github.com/gustavosilva/tidemark/internal/dhn"
	"github.com/gustavosilva/tidemark/internal/noaa"
	"github.com/gustavosilva/tidemark/internal/tide"
)

func main() {
	if err := rootCmd().Execute(); err != nil {
		fmt.Fprintln(os.Stderr, "tidemark:", err)
		os.Exit(1)
	}
}

func rootCmd() *cobra.Command {
	root := &cobra.Command{
		Use:           "tidemark",
		Short:         "Low and high water times for a tide station",
		SilenceUsage:  true,
		SilenceErrors: true,
	}
	f := root.PersistentFlags()
	f.BoolVar(&refresh, "refresh", false, "refetch instead of reading the cache")
	f.StringVar(&sourceName, "source", "noaa", "prediction source: noaa or dhn")
	f.StringVar(&dhnDir, "dhn-dir", "", "directory of DHN tables (default <config dir>/tidemark/dhn)")
	root.AddCommand(stationsCmd(), todayCmd(), weekCmd(), windowsCmd(), icsCmd())
	return root
}

var (
	refresh    bool
	sourceName string
	dhnDir     string
)

func source() (tide.Source, error) {
	switch sourceName {
	case "noaa":
		dir, err := cache.Dir()
		if err != nil {
			return nil, err
		}
		c := cache.New(noaa.New(), dir)
		c.Refresh = refresh
		return c, nil
	case "dhn":
		// Not cached: the tables are already on disk, and the cache would
		// keep days missing from them as empty for good.
		dir := dhnDir
		if dir == "" {
			var err error
			if dir, err = dhn.Dir(); err != nil {
				return nil, err
			}
		}
		if _, err := os.Stat(dir); err != nil {
			return nil, fmt.Errorf("dhn tables: %w", err)
		}
		return dhn.New(os.DirFS(dir)), nil
	}
	return nil, fmt.Errorf("unknown source %q, want noaa or dhn", sourceName)
}

func stationsCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "stations [name filter]",
		Short: "List stations",
		RunE: func(cmd *cobra.Command, args []string) error {
			src, err := source()
			if err != nil {
				return err
			}
			list, err := src.Stations(cmd.Context())
			if err != nil {
				return err
			}
			filter := strings.ToLower(strings.Join(args, " "))
			w := tabwriter.NewWriter(cmd.OutOrStdout(), 0, 0, 2, ' ', 0)
			for _, s := range list {
				if filter != "" && !strings.Contains(strings.ToLower(s.Name), filter) {
					continue
				}
				fmt.Fprintf(w, "%s\t%s\t%.4f\t%.4f\t%s\n", s.ID, s.Name, s.Lat, s.Lon, s.Timezone)
			}
			return w.Flush()
		},
	}
}
