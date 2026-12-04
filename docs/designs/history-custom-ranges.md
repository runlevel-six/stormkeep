# History: choose a year or a range

> Status: draft for review. Once merged, this doc is the whole spec for the change.

## Goal

The History charts show the last 24 hours, 7 days, 30 days or 1 year. Add two
ways to look at any earlier stretch:

- **Choose a year:** one calendar year, 1 January to 31 December, from the
  years the archive has data for.
- **Choose a range:** any start and end date. The range can be at most 366 days.

The four existing buttons, their URLs and their responses stay exactly as
they are.

## API

Extend `GET /api/history` with a second form:

```
GET /api/history?from=YYYY-MM-DD&to=YYYY-MM-DD
```

- **Both dates are local calendar dates in `TZ`, and both are inclusive.**
  The range runs from local midnight at the start of `from` to local midnight
  at the end of `to`. `from=2025-01-01&to=2025-12-31` is the year 2025.
- **Rules:**
  - `range` and `from`/`to` are exclusive. A request with both, or with only one
    of `from` and `to`, is a 400.
  - Dates must parse as `YYYY-MM-DD`. `to` must not be before `from`, and the
    span must be at most 366 days. Anything else is a 400, with a message that
    says which rule failed.
  - `to` may be today or in the future. Points after now come back all `null`,
    the same as gaps. `from` may be before the archive's first record; those
    points are `null` too.
- **Point width:** the response picks the smallest width from 10 minutes, 1 hour,
  6 hours and 1 day that gives at most 400 points. One day gives 144 points
  10 minutes apart; a year gives 365 or 366 daily points.
- **Response:** the same shape as today. `range` is `"custom"`, and `from`, `to`
  and `width` say what was returned.
- **Daylight saving:** daily points start at local midnight on every day, even
  across a change. If `Archive.Series` can't do that with a fixed width, give
  it a calendar-day mode: each daily bucket runs from one local midnight to the
  next. Fix the existing `year` range the same way, if it has the same problem.
- **Caching:**
  - A custom range that ends before today never changes, so cache it for an hour.
  - One that includes today is cached for a minute, like the presets.
  - Hold at most 32 custom ranges, and drop the oldest when full, so that
    requests for many different ranges can't grow memory without bound.

Update `docs/reference/api.md` to match.

## Page

- **Controls:** after the four buttons, add a fifth button, **Choose…**. It opens a
  small panel under the buttons with:
  - a **year** `<select>`, listing each year from the year of `records.since`
    (in `/api/now`) to the current year, newest first. Picking one shows that
    year straight away.
  - **From** and **To** `<input type="date">` fields, limited to the
    archive's first date and today, and a **Show** button. A range longer than
    366 days, or one that ends before it starts, shows a short message by the
    fields and isn't requested.
- While a custom range is showing, **Choose…** is the pressed button. Its label
  becomes the range, such as "2025" or "3 Mar – 17 Apr 2025". Clicking a preset
  goes back to that preset.
- **The selection is kept** in local storage, the same way `range` is today.
  After a reload, the page shows the same custom range.
- **Axis labels:** choose them from the response's `from`, `to` and `width`, not
  from the preset name, so that custom ranges get sensible ticks: hours for a day
  or two, weekdays for about a week, dates for up to about two months, and
  months beyond that.
- **The 5-minute refresh** applies only when the range includes today.
- **Accessibility:** the panel can be used by keyboard alone, and the controls
  have labels. The table view shows the custom range like any other.

## Out of scope

- Ranges longer than 366 days. Those need aggregation in SQL instead of loading
  every record. That's a later change.
- Comparing two periods on one chart.
- New dependencies of any kind. `go.mod` and `go.sum` don't change.

## Tests

Go tests in `internal/web` and `internal/archive`, run by `make check`:

- **The existing `TestHistory` cases pass unchanged.**
- **Valid custom ranges:**
  - One day: 144 points.
  - One week: 168 points, at 1-hour width.
  - A full year: 365 points, and 366 for a leap year.
  - The first and last points start on the right local dates.
- **Daylight saving:** a range across a change, with `TZ` set to a zone that has
  one, still has every daily point at local midnight.
- **Each 400 response:** both forms in one request, only one date, a bad format,
  `to` before `from`, and more than 366 days.
- **Caching:**
  - A past range is served from the cache inside an hour.
  - A range that includes today is refreshed after a minute.
  - The cache holds no more than 32 custom ranges.
- **The page's logic** (tick choice, label text) has no test harness today. Keep
  it small, and check it by hand in the local run described in
  `docs/how-to/run-it-locally.md`.

## Done when

- `make check` passes: gofmt, vet, and tests with the race detector.
- The CI lint job's checks pass: `golangci-lint run` (v2.12.2, with the
  repository's `.golangci.yaml`), `node --check internal/web/static/app.js`,
  and `misspell -error -locale US` on the changed files.
- The four presets look and behave exactly as before.
- Choosing a year and choosing a range both work in the local run with
  `cmd/tempest-sim`.
