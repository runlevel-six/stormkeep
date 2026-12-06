# Run it locally

The dashboard needs two things: broadcasts to listen to, and a weewx database
to chart. Locally the first can come from the simulator; the second is
optional.

You need Go (the version in `go.mod`) and `make`.

## With simulated weather only

```sh
make run
```

This builds both programs, starts `tempest-sim` sending made-up broadcasts to
`127.0.0.1:50222`, and serves the dashboard at <http://127.0.0.1:8080>. The
current conditions fill in within a minute and the wind moves every three
seconds. The history charts stay empty, since there is no database; the page
says so rather than failing.

To make the simulated day pass faster, run the pieces yourself:

```sh
make build
bin/tempest-sim -to 127.0.0.1:50222 -speed 30 &
WX_LISTEN=127.0.0.1:8080 bin/stormkeep
```

## With real history

Copy a weewx database somewhere outside the repository's tracked files (any
`*.sdb` is ignored by git) and point `WX_DB` at it:

```sh
WX_DB=/path/to/weewx.sdb make run
```

Copy the file with SQLite's backup API, not `cp`, if weewx is writing to it:

```sh
sqlite3 /var/lib/weewx/weewx.sdb ".backup '/tmp/weewx.sdb'"
```

Set `TZ` to the time zone the database's weewx runs in, or "today" will be the
wrong day: see [Configuration](../reference/configuration.md#tz).

## Trying the History controls

With a database in place (see above), open the page and, under History, press
**Choose…**. Pick a year from the list and the charts show it at once; or set
**From** and **To** and press **Show**. Check that:

- the button's label becomes the range ("2025", "3 Mar – 17 Apr 2025") and it
  is the pressed button, and a preset button takes the page back;
- a range over 366 days, or one that ends before it starts, shows a message
  and isn't requested;
- a reload shows the same range;
- the axis labels suit the length: hours for a day or two, weekdays for a week,
  dates up to about two months, months beyond;
- the panel works from the keyboard alone, and Escape closes it.

The page's own logic has no automated tests, so this is how it is checked.

## Trying the Almanac

Run with `WX_LATITUDE` and `WX_LONGITUDE` set, Denver's for example:

```sh
WX_LATITUDE=39.74 WX_LONGITUDE=-104.99 make run
```

Check that:

- the Almanac tile (the last one) and the Almanac section (below History)
  appear, and the sun marker moves within a couple of minutes;
- every value has text, including "Not today" where an event didn't happen,
  such as a moonrise on one day a month;
- the twilight table reads correctly with a screen reader: each row is
  announced with its name, and each time with Dawn or Dusk;
- the layout collapses to one column in a narrow window;
- with both variables empty, neither appears and the page is as it was before.

## Before sending a change

```sh
make check   # gofmt, vet, the tests with -race, and a JavaScript syntax check
```

CI also runs golangci-lint (the version is pinned in
`.github/workflows/ci.yaml`) and misspell with the US locale.
