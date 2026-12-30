# tidemark

Command-line tide times from NOAA CO-OPS and the Brazilian Navy (DHN) station tables. NOAA predictions are cached locally. Filter low and high water by daylight and height, or export the windows as an .ics file.

## Build

    go build ./cmd/tidemark
    go test ./...

Requires Go 1.22 or later.

## Usage

    tidemark stations seattle
    tidemark today 9447130
    tidemark week 9447130
    tidemark windows 9447130 --below 0.3 --before 10:00
    tidemark windows 9447130 --below 0.5 --daylight
    tidemark ics 9447130 --below 0.3 --before 10:00 > low.ics

`windows` lists the spans when the water is under `--below` metres, cut to the local hours between `--after` and `--before`, over `--days` days (default 7). `--daylight` also cuts them to between sunrise and sunset at the station. Heights between low and high water are interpolated along a half cosine.

`ics` takes the same flags and writes one calendar event per window to stdout, in UTC.

Times are shown in the station's local zone. Station lists and predictions are cached under the user cache directory (`~/.cache/tidemark` on Linux). Station lists are refetched after seven days; predictions are kept. Pass `--refresh` to refetch and overwrite the cache.

## DHN tables

`--source dhn` reads Brazilian Navy tide tables from a directory instead of NOAA:

    tidemark --source dhn stations santos
    tidemark --source dhn week santos
    tidemark --source dhn windows santos --below 0.3 --daylight

DHN publishes one PDF per station and year. Convert each with `pdftotext` and save it as `<station id>-<year>.txt` in `~/.config/tidemark/dhn` on Linux, or pass `--dhn-dir`. The station ID is whatever you name the file:

    pdftotext santos-2026.pdf ~/.config/tidemark/dhn/santos-2026.txt

The text needs the header (Latitude, Longitude, Fuso, Ano) before the first day, then each day's date followed by its first time and height, and one time and height per line after that, as in `internal/dhn/testdata`. Other lines are skipped.

The tables give local times in the station's fixed offset (Fuso) and do not mark high and low water, so each extreme is marked against its neighbours. Days not covered by a table are left out, and a range with no table at all is an error. DHN tables are not cached and `--refresh` has no effect on them.
