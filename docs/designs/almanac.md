# Almanac: sun, twilight and moon at the station

> Status: draft for review. Once merged, this doc is the whole spec for the change.

## Goal

Show an astronomical almanac for the station's location and today's date in `TZ`:

- the sun: sunrise, sunset, solar noon, day length and how it changed since
  yesterday, and the sun's current elevation;
- civil, nautical and astronomical twilight;
- golden hour and blue hour, morning and evening;
- the moon: phase, illumination, moonrise and moonset, and the dates of the next
  new moon, first quarter, full moon and last quarter.

It appears in two places, both fed by one new endpoint:

- a compact **Almanac tile** in the current-conditions tiles;
- a full **Almanac section** below History.

Astronomical positions come from `github.com/soniakeys/meeus/v3`, an
implementation of Jean Meeus's *Astronomical Algorithms*. Stormkeep's own code
finds when the sun and moon cross the needed altitudes, applies the conventions
below, and serves and lays out the results.

Nothing that exists today changes. In particular, the existing **Sun** tile
(UV, solar radiation, brightness) stays exactly as it is.

## The dependency

- `github.com/soniakeys/meeus/v3 v3.0.1` (MIT) and `github.com/soniakeys/unit
  v1.0.0` are already direct requirements in `go.mod`, with their hashes in
  `go.sum`. **Do not change `go.mod` or `go.sum`.** If either module is
  missing, stop and report it.
- `internal/astro` imports these directly, and nothing else from outside the
  standard library:
  - `github.com/soniakeys/meeus/v3/base`, `.../coord`, `.../julian`,
    `.../moonillum`, `.../moonphase`, `.../moonposition`, `.../nutation`,
    `.../refraction`, `.../rise`, `.../sidereal`, `.../solar`
  - `github.com/soniakeys/unit`
  - tests may also import `github.com/soniakeys/meeus/v3/globe`.
- **Do not import `github.com/soniakeys/sexagesimal`.** It is in `go.sum` only
  because meeus's own tests use it, and it is not in `go.mod`; importing it
  would change `go.mod`. Compare numbers, never formatted strings.
- **Do not call:**
  - anything that needs VSOP87 data files: `solar.TrueVSOP87`,
    `solar.ApparentVSOP87`, `solar.ApparentEquatorialVSOP87`, `rise.Planet`,
    `rise.ApproxPlanet`, or anything in `planetposition`. (`solar` imports
    `planetposition`; importing is fine, calling is not.)
  - `deltat`: its table ends in 2010.
- Do not reimplement any meeus algorithm.

### The meeus API this design uses (checked against v3.0.1)

- `julian.TimeToJD(t time.Time) float64`: the JD of t, in UTC.
- `julian.JDToTime(jd float64) time.Time`: the inverse, in UTC.
- `julian.CalendarGregorianToJD(y, m int, d float64) float64` (tests).
- `base.J2000Century(jde float64) float64`, `base.AU` (km),
  `base.Illuminated(i unit.Angle) float64` = (1 + cos i)/2.
- `solar.ApparentEquatorial(jde float64) (α unit.RA, δ unit.Angle)`
  (Meeus ch. 25, low precision, about 0.01°).
- `solar.ApparentLongitude(T float64) unit.Angle` and
  `solar.Radius(T float64) float64` (AU), where T = `base.J2000Century(jde)`.
- `moonposition.Position(jde float64) (λ, β unit.Angle, Δ float64)`:
  geocentric, mean equinox of date, **no nutation**; Δ in km.
- `moonposition.Parallax(Δ float64) unit.Angle`.
- `nutation.Nutation(jde float64) (Δψ, Δε unit.Angle)`,
  `nutation.MeanObliquity(jde float64) unit.Angle`.
- `coord.EclToEq(λ, β unit.Angle, sε, cε float64) (unit.RA, unit.Angle)`.
- `coord.EqToHz(α unit.RA, δ, φ, ψ unit.Angle, st unit.Time) (A, h unit.Angle)`
  (tests only). ψ is longitude **positive west**.
- `sidereal.Apparent(jd float64) unit.Time`: Greenwich apparent sidereal time,
  in seconds, range [0, 86400). `sidereal.Apparent0UT(jd float64) unit.Time`
  is the same at 0h UT of that date (tests).
- `moonillum.PhaseAngleEcl(λ, β unit.Angle, Δ float64, λ0 unit.Angle,
  R float64) unit.Angle`: Δ and R in the same unit.
- `moonphase.New`, `First`, `Full`, `Last(year float64) float64`: the JDE of
  that phase nearest the decimal year.
- `refraction.Saemundsson(h unit.Angle) unit.Angle`: refraction to add to a
  true altitude.
- `rise.Stdh0Solar` (= −50′), `rise.Stdh0Lunar(π unit.Angle) unit.Angle`
  (= 0.7275·π − 34′), and (tests) `rise.Times(p globe.Coord, ΔT unit.Time,
  h0 unit.Angle, Th0 unit.Time, α3 []unit.RA, δ3 []unit.Angle) (tRise,
  tTransit, tSet unit.Time, err error)` with `rise.ErrorCircumpolar`. Its
  results are seconds into the UT day, range [0, 86400).
- `globe.Coord{Lat, Lon unit.Angle}`, Lon **positive west** (tests).
- From `unit`: `AngleFromDeg`, `AngleFromMin`, `RAFromDeg`, and the methods
  `Angle.Deg()`, `Angle.Rad()`, `Angle.Sincos()`, `RA.Rad()`, `Time.Rad()`,
  `Time.Sec()`. For anything else in `unit`, read its source in the module
  cache.

If any of these differs from the source in the module cache
(`$(go env GOMODCACHE)/github.com/soniakeys/meeus/v3@v3.0.1/`), stop and
report it.

Convert at the boundary of `internal/astro`: outside it, angles are float64
degrees, longitude is **east positive**, and times are `time.Time`. No meeus or
`unit` type appears outside the package.

## Conventions

- **Horizon:** every rise, set and twilight time is for a level horizon at sea
  level, the convention NOAA and USNO publish. `WX_ALTITUDE` is **not** used:
  it is height above sea level, but horizon dip depends on height above the
  surrounding land, so applying it would make times wrong.
- **Sun altitudes for events** are the geometric (unrefracted) altitude of the
  sun's centre. Refraction and semidiameter for rise and set are already in the
  sunrise threshold.

| Event | Sun altitude |
| --- | --- |
| Sunrise, sunset | −50′ = −0.8333…° (`rise.Stdh0Solar`) |
| Civil twilight (dawn, dusk) | −6° |
| Nautical twilight | −12° |
| Astronomical twilight | −18° |
| Golden hour | from −4° to +6° |
| Blue hour | from −6° to −4° |

  Golden and blue hour have no official definition; these are the common
  photographic ones. The page states them in a footnote.
- **Moonrise and moonset** are when the moon's geocentric altitude reaches
  h₀ = `rise.Stdh0Lunar(moonposition.Parallax(Δ))`, i.e. 0.7275·π − 34′, with Δ
  the moon's distance at that moment (Meeus ch. 15): the upper limb on the
  horizon, with refraction and parallax included.
- **Displayed elevation** is apparent: the geometric altitude plus
  `refraction.Saemundsson` (Meeus ch. 16) when the geometric altitude is −1°
  or higher. Below −1° no refraction is added. (The formula is only meant for
  the sky above the horizon.)
- **"Today"** is the local calendar day in `TZ`: from
  `time.Date(y, m, d, 0, 0, 0, 0, loc)` to the same `.AddDate(0, 0, 1)`, so a
  daylight-saving day is 23 or 25 hours. An event after midnight belongs to the
  next day.
- **Time scale:** ignore ΔT (TT − UT, about 69 s). Use `julian.TimeToJD`
  wherever meeus asks for a JDE, and `julian.JDToTime` for JDEs it returns.
  Every tolerance below allows for this. In 69 s the moon moves about 0.01° and
  the sun 0.0008°.

## Configuration

Two new environment variables, read in `cmd/stormkeep/main.go` `loadConfig`:

- `WX_LATITUDE`: decimal degrees, north positive, from −90 to 90.
- `WX_LONGITUDE`: decimal degrees, **east positive**, from −180 to 180.

Rules:

- **Empty or unset means off**, and the page hides both the Almanac tile and
  the Almanac section. `0` is a valid value.
- **Both or neither.** Exactly one set, a value that doesn't parse as a float,
  or one out of range is an error naming the variable. It is joined with the
  other config errors as today, and the program exits.
- Pass the result as a new `web.Config` field, `Place *astro.Place`, nil when
  off.

Deployment and docs:

- `deploy/kustomization.yaml`: add `WX_LATITUDE=` and `WX_LONGITUDE=` (empty)
  to the `stormkeep-env` literals, after `WX_ALTITUDE`. Do not use `0`, which
  would show a real almanac for the wrong place. While there, fix the header
  comment's link: `docs/how-to/deploy.md` should be
  `docs/how-to/deploy-to-kubernetes.md`.
- `docs/reference/configuration.md`: add both rows. Say they should match
  `[Station]` `latitude`/`longitude` in `weewx.conf` (where longitude is also
  east positive), that the almanac is hidden while they are empty, and that
  `WX_ALTITUDE` does not affect it.
- `docs/how-to/deploy-to-kubernetes.md`: where it tells the reader to find the
  station's latitude and longitude, say they go in `stormkeep-env` as well as
  in `weewx.conf`.

## Package `internal/astro`

New package. Every exported function is a pure function of its arguments;
nothing reads the clock.

```go
type Place struct{ Lat, Lon float64 } // degrees, north and EAST positive

const (
    AltSunrise      = -50.0 / 60 // equals rise.Stdh0Solar
    AltCivil        = -6.0
    AltNautical     = -12.0
    AltAstronomical = -18.0
    AltGoldenHigh   = 6.0
    AltGoldenLow    = -4.0 // also the top of blue hour
    AltBlueLow      = -6.0
)

// Always says what happened on a day when a threshold was never crossed.
type Always int
const (
    Crosses Always = iota // at least one crossing that day
    Above                 // above the threshold all day
    Below                 // below it all day
)

type Crossing struct {
    Rise, Set time.Time // zero when that crossing didn't happen that day
    Always    Always
}

func SunAltitude(p Place, t time.Time) float64 // geometric, degrees
func Elevation(p Place, t time.Time) float64   // apparent, degrees
func SunCrossing(p Place, day time.Time, alt float64) Crossing
func SolarNoon(p Place, day time.Time) time.Time
func MoonAltitude(p Place, t time.Time) float64 // geocentric, degrees
func MoonCrossing(p Place, day time.Time) Crossing

type Moon struct {
    Phase        string  // one of the eight keys below
    Illumination float64 // fraction lit, 0..1
}
func MoonAt(t time.Time) Moon

type PhaseEvent struct {
    Phase string    // "new", "first-quarter", "full" or "last-quarter"
    T     time.Time
}
func NextPhases(t time.Time) []PhaseEvent
```

`day` arguments mean the local calendar day of `day`, in `day.Location()`.
Add a test asserting `AltSunrise == rise.Stdh0Solar.Deg()` within 1e-12.

### Unexported helpers (tests call them)

All angles in and out are float64 degrees.

- `jd(t time.Time) float64` = `julian.TimeToJD(t)`;
  `fromJD(jd float64) time.Time` = `julian.JDToTime(jd)`.
- `sunEquatorial(jde) (ra, dec float64)`: `solar.ApparentEquatorial`.
  ra = α.Rad()·180/π.
- `moonGeometric(jde) (lon, lat, distKm float64)`: `moonposition.Position`,
  unchanged (no nutation).
- `moonEquatorial(jde) (ra, dec float64)`:
  λ = Position's λ + Δψ; ε = `MeanObliquity` + Δε (both from `nutation`);
  then `coord.EclToEq(λ, β, sin ε, cos ε)`.
- `moonH0(distKm float64) float64` =
  `rise.Stdh0Lunar(moonposition.Parallax(distKm)).Deg()`.
- `phaseAngle(jde) float64`: exactly as meeus's `TestPhaseAngleEcl` in
  `v3/moonillum/moonillum_test.go`, so the book check below applies:
  λ, β, Δ from `moonposition.Position(jde)`; T = `base.J2000Century(jde)`;
  λ0 = `solar.ApparentLongitude(T)`; R = `solar.Radius(T) * base.AU`;
  `moonillum.PhaseAngleEcl(λ, β, Δ, λ0, R).Deg()`.
- `elongation(jde) float64`: Position's λ − `solar.ApparentLongitude(T)`, in
  degrees, normalised to [0, 360). Using the same inputs as `phaseAngle` keeps
  the two consistent; leaving out nutation shifts it by under 0.006°, which no
  sector boundary or display can show.
- `refract(h float64) float64`: `refraction.Saemundsson(unit.AngleFromDeg(h)).Deg()`
  when h ≥ −1, else 0.
- `altitude(p Place, t time.Time, ra, dec float64) (alt, ha float64)`, written
  out here so the longitude sign is explicit:
  - θ = `sidereal.Apparent(jd(t)).Rad()`·180/π **+ p.Lon** (east positive);
  - ha = θ − ra, wrapped to (−180, 180];
  - sin alt = sin φ sin δ + cos φ cos δ cos ha, with φ = p.Lat and δ = dec.
- `phaseJDE(kind string, year float64) float64`: calls `moonphase.New`,
  `First`, `Full` or `Last`.

`SunAltitude` is `altitude` with `sunEquatorial`. `Elevation` is
`SunAltitude + refract(SunAltitude)`. `MoonAltitude` is `altitude` with
`moonEquatorial`; it is geocentric, and the parallax is in h₀.

### Finding crossings

`SunCrossing` uses f(t) = `SunAltitude` − alt. `MoonCrossing` uses
f(t) = `MoonAltitude` − `moonH0`(distance at t). Over the local day
[start, end):

1. Sample f every 10 minutes from `start`, plus a final sample at `end`.
2. Between consecutive samples where the sign changes, bisect until the
   interval is under 1 second. Negative to positive is a rise; positive to
   negative is a set.
3. `Rise` is the first rise found and `Set` the first set.
4. If there is no crossing at all: `Always` is `Above` if every sample is
   positive, otherwise `Below`. Otherwise `Always` is `Crosses`, even if only
   one of `Rise` and `Set` happened.

A graze shorter than 10 minutes can be missed. That is acceptable.

### Solar noon

The same search on the sun's `ha` from `altitude`. Solar noon is where ha goes
from negative to non-negative. A jump from about +180 to about −180 is the
wrap, not a root. Bisect to under 1 second. If a local day has no such moment,
which can only happen at a station far from its `TZ` meridian, return the zero
time.

### Moon phase and illumination

- **Illumination:** `base.Illuminated(unit.AngleFromDeg(phaseAngle(jd(t))))`.
- **Phase key** from `elongation(jd(t))`. There are eight 45° sectors, centred
  on the principal phases:
  - `new`: E < 22.5 or E ≥ 337.5
  - `waxing-crescent`: [22.5, 67.5)
  - `first-quarter`: [67.5, 112.5)
  - `waxing-gibbous`: [112.5, 157.5)
  - `full`: [157.5, 202.5)
  - `waning-gibbous`: [202.5, 247.5)
  - `last-quarter`: [247.5, 292.5)
  - `waning-crescent`: [292.5, 337.5)

  Put the sector rule in an unexported `phaseKey(e float64) string`.
- **NextPhases:** for each of the four kinds:
  - let y = `base.JDEToJulianYear(jd(t))`, and set T = `fromJD(phaseJDE(kind, y))`;
  - while T is not after t, add 29.530589 / 365.25 to y and recompute.

  Return the four events sorted by time.

  Why this finds the *next* one: `moonphase` returns the phase nearest to y,
  so its first result is at most about 15 days from t. If that result is after
  t, the one before it of the same kind is a full lunation (29.5 days) earlier,
  so it is before t, and none is skipped.

## API: `GET /api/almanac`

Register it in `newServer` beside the other routes. It is subject to
`WX_ALLOW_FROM`, like everything except `/healthz`.

- When `Place` is nil, respond **404** with the body
  `almanac needs WX_LATITUDE and WX_LONGITUDE`.
- Otherwise, serve through `serveCached` with key `"almanac"` and a TTL of 30
  seconds. The build function never fails.
- **The response never includes the coordinates.**

The response uses the existing `num` and `ts` types: missing is `null`, and
times are Unix seconds. The values below only show the shape.

```json
{
  "time": 1764950400,
  "date": "2026-12-05",
  "sun": {
    "rise": 1764939780, "set": 1764977040, "always": "",
    "noon": 1764958410,
    "dayLength": 37260, "dayLengthChange": -48,
    "elevation": 32.4
  },
  "twilight": {
    "civil":        { "dawn": 1764938000, "dusk": 1764978800, "always": "" },
    "nautical":     { "dawn": 1764936000, "dusk": 1764980800, "always": "" },
    "astronomical": { "dawn": 1764934100, "dusk": 1764982700, "always": "" }
  },
  "golden": {
    "morning": { "start": 1764939000, "end": 1764942600 },
    "evening": { "start": 1764974200, "end": 1764977900 }
  },
  "blue": {
    "morning": { "start": 1764938000, "end": 1764939000 },
    "evening": { "start": 1764977900, "end": 1764978800 }
  },
  "moon": {
    "phase": "waning-crescent", "illumination": 0.21,
    "rise": 1764925000, "set": 1764963000, "always": "",
    "next": [
      { "phase": "new", "t": 1765100000 },
      { "phase": "first-quarter", "t": 1765700000 },
      { "phase": "full", "t": 1766300000 },
      { "phase": "last-quarter", "t": 1766900000 }
    ]
  }
}
```

Fields:

- `time` is `s.now()`. `date` is today in `TZ`, as `YYYY-MM-DD`.
- **`always`** (in `sun`, in each `twilight` entry, and in `moon`): `""` for
  `Crosses`, otherwise `"above"` or `"below"`.
- **`sun`:**
  - `rise` and `set` come from `SunCrossing(AltSunrise)`.
  - `dayLength` is `set − rise` in whole seconds. If `always` is `"above"`, it
    is the length of the local day (86400, or 82800/90000 on DST days). If
    `"below"`, it is 0. If only one of rise and set happened, it is `null`.
  - `dayLengthChange` is today's `dayLength` minus yesterday's. It is `null`
    unless both days have both a rise and a set.
  - `noon` is `SolarNoon`, or `null` if that is zero. `elevation` is
    `Elevation(now)`.
- **`twilight.*`:** the rise and set crossings of −6, −12 and −18.
- **`golden` and `blue`:**
  - golden morning: start = rise of −4, end = rise of +6;
  - golden evening: start = set of +6, end = set of −4;
  - blue morning: start = rise of −6, end = rise of −4;
  - blue evening: start = set of −4, end = set of −6.

  A boundary that didn't happen is `null`.
- **`moon`:** `rise`, `set` and `always` come from `MoonCrossing`; `phase` and
  `illumination` from `MoonAt(now)`; `next` from `NextPhases(now)`.

Add a `GET /api/almanac` section to `docs/reference/api.md`, in the same style
as the others, including the conventions and thresholds above. In its first
line, change "three endpoints" to four.

## Page

### The tile

Add `<article class="tile tile-almanac" id="almanac-tile" hidden>` as the
**last** tile in `section.tiles`, after Lightning, with `<h3>Almanac</h3>`.

**The arc** is an inline `<svg>` with `role="img"` and an `aria-label` that
the script keeps current, for example "Sun 4 h 12 min after sunrise, 32.4°
above the horizon". It has a semicircular track, a solar-noon tick labelled
"Solar noon", "Sunrise" and "Sunset" labels at the two ends, and a sun marker.
Follow the compass's conventions: a `viewBox`, classes styled in `app.css`,
and no inline styles (the CSP sets `style-src 'self'`).

**Placing the marker.** The arc is a timeline, not a plot of elevation:

- f = (now − rise) / (set − rise), with now taken from the browser clock;
- the marker sits at angle π·(1 − f), so sunrise is the left end and sunset
  the right;
- the noon tick uses the same formula with `noon`;
- when f is outside [0, 1], hide the marker and add the class `is-night` to
  the tile;
- sun `always` = `"above"`: the marker sits at the top;
- sun `always` = `"below"`: no marker, and add `is-night`;
- only one of rise and set present: no marker, but the tick and labels still
  show;
- recompute the marker's position on every fetch.

**Pairs** (`dl.pairs`): Sunrise, Sunset, Day length, Daylight change, Moon
(phase label and percent), Sun elevation.

### The section

Add `<section class="almanac" id="almanac" aria-labelledby="almanac-label"
hidden>` between History and Records, with
`<h2 id="almanac-label">Almanac</h2>`. It has three groups, each with an `h3`:

- **Sun:** a `dl` with Sunrise, Solar noon, Sunset, Day length, and Change
  from yesterday.
- **Twilight:** a `<table>` with a caption. Its rows are Civil, Nautical and
  Astronomical (`th scope="row"`), and its columns are Dawn and Dusk. Under it,
  a `dl` with Golden hour (morning, evening) and Blue hour (morning, evening).
- **Moon:** a `dl` with Phase, Illumination, Moonrise and Moonset, then a
  "Next phases" list of the four `next` events in order.

Add a footnote styled like `p.tile-foot`: "For a level horizon at sea level,
as NOAA and USNO publish them. Golden hour: the sun between 6° above and 4°
below the horizon. Blue hour: between 4° and 6° below."

The layout collapses to one column on narrow screens, as the tiles do.

### Text for each value

- **Times:** today's times use the existing `fTime`. Next-phase times use a
  new `Intl.DateTimeFormat` with `weekday: "short"`, `month: "short"`,
  `day: "numeric"`, `hour: "numeric"` and `minute: "2-digit"`.
- **Rise and set when `always` is set:** both read "Sun up all day", "Sun down
  all day", "Moon up all day" or "Moon down all day", as fits.
- **A single missing crossing** while `always` is `""` reads "Not today".
- **Twilight rows when `always` is set:** both cells read "Sun stays above
  −N° all day" or "Sun stays below −N° all day", where N is 6, 12 or 18. A
  single missing crossing reads "Not today".
- **Golden and blue periods:** `start – end` when both are present,
  `from start` with only a start, `until end` with only an end, and
  "Not today" with neither.
- **Day length:** `Xh Ym`, with minutes rounded down. `null` shows `–`.
- **Daylight change:**
  - under 60 s: a sign, then the value, e.g. `−48 sec`, with U+2212 MINUS SIGN
    for negative and `+` for positive;
  - 60 s or more: e.g. `+1 min 12 sec`;
  - zero: `No change`;
  - `null`: `–`.
- **Phase labels:** a map from the eight keys to `New moon`,
  `Waxing crescent`, `First quarter`, `Waxing gibbous`, `Full moon`,
  `Waning gibbous`, `Last quarter` and `Waning crescent`. The `next` list uses
  the same map.
- **Illumination:** a whole percent.
- **Elevation:** one decimal place and `°`, with U+2212 for negative values.
- The unit toggle doesn't affect anything in the almanac.

### Data flow

- `fetchAlmanac()` sits beside `fetchNow()`. It gets `/api/almanac` and
  renders both the tile and the section.
  - On a **404**, it keeps both hidden and stops polling.
  - On any other failure, it keeps the last render, as `fetchHistory` does.
  - The first success un-hides both.
- Call it in `start()`, every 60 seconds with `setInterval`, and in the
  existing `visibilitychange` listener. It is not tied to `/api/stream`.
- Times display in the browser's time zone, as elsewhere on the page.

## Edge cases

- **Midnight:** the first fetch after local midnight returns the new day's
  events.
- **High-latitude summer:** at London (51.48°N) around the June solstice, the
  sun's lowest point is about −15.1° (−(90 − 51.48 − 23.44)), so astronomical
  twilight reports `"above"`.
- **Polar day and night:** the sun's `always` is `"above"` or `"below"`.
  Twilight and golden or blue hour follow from their own crossings.
- **Days without moonrise or moonset:** about one of each a month. That
  crossing is `null` with `always` `""`, and shows as "Not today".

## Out of scope

- Using `WX_ALTITUDE`, or any observer height, for horizon dip.
- Showing the almanac for any date but today.
- Moon distance, libration, azimuths, or the sun's azimuth.
- Topocentric moon positions, beyond the parallax already in h₀.
- Any change to the existing Sun tile or to `/api/now`.
- Reading coordinates from `weewx.conf` or from the station.
- Any change to `go.mod` or `go.sum`.

## Tests

The tests are Go tests in `internal/astro`, `internal/web` and
`cmd/stormkeep`, run by `make check`. Load time zones the way the existing DST
test in `internal/web/web_test.go` does, and add `_ "time/tzdata"` to test
files if needed.

There is no hand-filled reference table. Correctness rests on:

1. Meeus's worked examples, as meeus's own tests print them;
2. a cross-check against meeus's separate rise/set algorithm;
3. limits worked out from basic geometry, which catch sign and time-zone
   mistakes;
4. internal consistency.

**Never change a tolerance, a threshold or a convention to make a test pass.**
If a test fails and the cause isn't a bug in this change, stop and report it.

Every tolerance below has its working beside it. "Half a digit" means half of
one unit in the last printed digit. Go's `fmt` rounds correctly, so a value
printed with `%.nf` is within half a digit of the true result. Values meeus
prints through `sexagesimal` get **one full digit**, because that package's
rounding hasn't been checked.

Places used below:

- Denver: 39.74, −104.99, `America/Denver`
- London: 51.48, 0.0, `Europe/London`
- Sydney: −33.87, 151.21, `Australia/Sydney`
- Equator: 0.0, 0.0, `UTC`
- Longyearbyen: 78.22, 15.65, `Arctic/Longyearbyen`

### 1. The book's examples, through our helpers

Each expected value below is copied from the meeus v3.0.1 test file named
with it. Put that file and function in a comment next to each assertion.

**Time:**

- `jd` of 1970-01-01 00:00 UTC is 2440587.5, and `jd` of 2000-01-01 12:00 UTC
  is 2451545.0, both within 1e-9 day.
- `jd(time.Date(1992, 4, 12, 0, 0, 0, 0, time.UTC))` equals
  `julian.CalendarGregorianToJD(1992, 4, 12)` within 1e-9 day.
- `fromJD(2451545.0)` is 2000-01-01 12:00:00 UTC within 1 ms.
- For every JDE returned in the phase tests below, `jd(fromJD(x))` is within
  1e-8 day of x. Working: a float64 near 2.4e6 resolves about 4.7e-10 day
  (40 µs), and `JDToTime` works in nanoseconds, so the error is about 5e-10
  day. 1e-8 is a 20× margin.

**Sun, example 25.a** (`v3/solar/solar_test.go`, `ExampleApparentEquatorial`;
printed through `sexagesimal`, so one full digit):
`sunEquatorial(julian.CalendarGregorianToJD(1992, 10, 13))`:

- ra = (13 + 13/60 + 31.4/3600)·15 = 198.380833…°, within 0.1 s of time =
  0.1·15/3600 = 0.000417°;
- dec = −(7 + 47/60 + 6/3600) = −7.785°, within 1″ = 0.000278°.

Compute the expected values in the test from those expressions. Don't type
the decimals.

**Moon, example 47.a** (`v3/moonposition/moonposition_test.go`,
`ExamplePosition` and `ExampleParallax`; printed with `%.6f` and `%.1f`, so
half a digit): `moonGeometric(julian.CalendarGregorianToJD(1992, 4, 12))`:

- lon 133.162655 within 5e-7;
- lat −3.229126 within 5e-7;
- distKm 368409.7 within 0.05.

For the same distance, `moonH0(distKm)` equals 0.7275·0.991990 − 34/60
within 4e-7 + 1e-9. Working: π = 0.991990 is printed to half a digit
(5e-7), and 0.7275·5e-7 = 3.6e-7.

**Illumination, example 48.a** (`v3/moonillum/moonillum_test.go`,
`TestPhaseAngleEcl`; that test uses a relative 1e-4, so we do too):
`phaseAngle(julian.CalendarGregorianToJD(1992, 4, 12))` equals 69.0756 within
69.0756·1e-4 = 0.0069°.

`MoonAt(1992-04-12 00:00 UTC).Illumination` equals (1 + cos 69.0756°)/2,
computed in the test, within 1e-4. Working: dk/di = sin(i)/2 = 0.467 per
radian, so 0.0069° (1.2e-4 rad) gives 5.6e-5. 1e-4 is about a 1.8× margin.

**Phases, examples 49.a and 49.b** (`v3/moonphase/moonphase_test.go`,
`ExampleNew` and `ExampleLast`; printed with `%.5f`, so half a digit):

- `phaseJDE("new", 1977.13)` is 2443192.65118 within 5e-6 day;
- `phaseJDE("last-quarter", 2044.04)` is 2467636.49186 within 5e-6 day.

**Refraction, example 16.a** (`v3/refraction/refract_test.go`, `Example`;
printed through `sexagesimal` as `%.3m`, so one full digit). Repeat the
example's steps in the test:

- h0 = 0.5°;
- tL = h0 − `refraction.Bennett(h0)`;
- tU = tL + 32′.

Then `refract(tU in degrees)·60` is 24.618′ within 0.001′.

### 2. Cross-check against meeus's `rise` package

Meeus ch. 15 (`rise.Times`) finds rise and set times a different way from our
sampling and bisection: it interpolates positions over three days and makes
one correction step. Agreement checks our search, our sidereal time and our
date handling.

**Cases:** Denver, London, Sydney and Equator, on the 1st and 15th of every
month in 2026 (24 local days per place), for the sun at `AltSunrise` and for
the moon.

**For each local day:**

1. Let D be the UTC date of local noon. For each UT date U in {D−1, D, D+1}:
   - jd0 = `julian.CalendarGregorianToJD(U)`, and Th0 =
     `sidereal.Apparent0UT(jd0)`;
   - α3 and δ3 are the positions at jd0−1, jd0 and jd0+1. For the sun, use
     `solar.ApparentEquatorial`. For the moon, convert `moonEquatorial` back
     with `unit.RAFromDeg` and `unit.AngleFromDeg`;
   - **unwrap α3:** add or subtract 2π to α3[0] and α3[2] so each is within π
     of α3[1]. `rise.Times` interpolates raw radians, and the moon crosses 0h
     about once a month. Unwrapping is safe because the rise/set correction
     only uses the sine and cosine of the hour angle;
   - h0 is `rise.Stdh0Solar` for the sun. For the moon it is
     `rise.Stdh0Lunar(moonposition.Parallax(Δ at jd0))`;
   - p = `globe.Coord{Lat: φ, Lon: unit.AngleFromDeg(-p.Lon)}`. Put this
     longitude flip in one helper;
   - ΔT = 0;
   - call `rise.Times`. On `rise.ErrorCircumpolar`, that UT date contributes
     no events;
   - each rise is U 00:00 UTC + tRise seconds. **Do not wrap tRise:** after
     the correction it can fall slightly outside [0, 86400), and the raw
     offset is the correct time. Do the same for sets.
2. Merge the rises from the three dates. Two rises less than 1 hour apart are
   the same event, so keep one (successive rises are at least 23 hours apart).
   Keep the rises inside [start, end). Do the same for sets.
3. Compare the first remaining rise with `Crossing.Rise`, and the first
   remaining set with `Crossing.Set`. Skip a comparison when either side has
   none.

**Tolerances:**

- **Sun, 60 s.** Working: we ignore ΔT on both sides, and both use the same
  position formula. Over a day the sun moves about 1° in RA, so `ApproxTimes`
  starts within a few minutes. After one Newton step the error left is second
  order: well under 10 s. Our bisection adds under 1 s.
- **Moon, 30 min.** Working: the moon moves up to about 18° in RA per day, so
  `ApproxTimes` can be up to about 75 minutes off. One correction step leaves
  the rate mismatch (about 7% of that, 5 min) plus curvature (up to about
  7 min). On top of that, rise uses a parallax fixed for the day where we use
  it moment by moment: up to 0.02° in h₀, a few minutes at these latitudes.
  The worst case is about 12–15 min, so 30 min leaves about a 2× margin. This
  still catches every sign or date error, since those are hours off. Moon
  precision is checked separately in part 4.

### 3. Limits from geometry

These limits are worked out from basic geometry. The margins are wide on
purpose: they exist to catch a wrong longitude sign or a wrong time zone, which
the cross-check alone wouldn't catch if both sides got the same wrong input.

- **Solar noon** = 12:00 UTC − lon/15 h − the equation of time (EoT), which
  stays within ±17 min all year:
  - Denver on 2026-06-21 and 2026-12-21: 104.99/15 = 7.00 h, so noon is about
    19:00 UTC (EoT −2 and +2 min). It must be between 18:50 and 19:10 UTC.
  - Sydney on 2026-01-15: 151.21/15 = 10.08 h, so 01:55 UTC, plus about 9 min
    (EoT about −9 min), gives about 02:04 UTC. It must be between 01:45 and
    02:15 UTC.
- **Day length:**
  - Denver 2026-12-21 (about 9h20m): between 9h15m and 9h27m;
  - Denver 2026-06-21 (about 15h00m): between 14h53m and 15h05m;
  - Equator 2026-03-20: 12h, plus 2·0.8333°/(15°/h) = 6.7 min, gives about
    12h07m. It must be between 12h04m and 12h10m.
- **Astronomical summer:** London on 2026-06-21 is `Above` for
  `AltAstronomical` and `Crosses` for `AltNautical`, since its lowest point is
  about −15.1°.
- **Polar:**
  - Longyearbyen on 2026-06-21: `SunCrossing(AltSunrise)` is `Above`, with
    zero times;
  - on 2026-12-21 it is `Below`;
  - `SolarNoon` is non-zero on both days.
- **Missing moon events:** count the local days of 2026 at Denver with no
  moonrise. Working: there are about 365.25 − 12.37 = 352.9 moonrises a year,
  so about 12.4 days have none, give or take one at the year's ends. The count
  must be between 11 and 14. The same holds for moonset.

### 4. Consistency

- **Order of events** for Denver on 2026-06-21 and 2026-12-21:
  - astro dawn < nautical dawn < civil dawn < sunrise < noon < sunset
    < civil dusk < nautical dusk < astro dusk;
  - civil dawn equals blue morning start, exactly;
  - blue morning end equals golden morning start, exactly;
  - golden morning end falls between sunrise and noon.
- **Crossings land on their thresholds.** Every sun crossing from part 2 has
  `SunAltitude` within 0.01° of its threshold. Every moon crossing has
  `MoonAltitude − moonH0` within 0.01°. Working: bisection stops under 1 s,
  and neither body's altitude changes faster than 15°/h = 0.0042°/s, so the
  error is under 0.0042°. 0.01 is a 2.4× margin.
- **Solar noon is the day's highest point.** For Denver, London, Sydney and
  Equator, on 2026-03-20, 06-21, 09-23 and 12-21, `Elevation(SolarNoon)` must
  be **at least** the highest `Elevation` sampled every minute that day, minus
  0.01°. Working:
  - the samples can't exceed the true maximum, so the check is one-sided;
  - the noon search stops within 1 s of the hour angle reaching zero, which
    costs at most 0.0042°, even near the zenith, where the curve peaks
    sharply;
  - the sun's declination drift moves the true peak off H = 0 by under 1e-6°;
  - refraction rises with altitude, so it doesn't move the peak.

  (A two-sided check would fail at the equator, where one-minute samples can
  fall 0.125° below the sharp peak.)
- **Day length through the year** at Denver grows every day from 2026-01-01 to
  2026-06-19 and shrinks every day from 2026-06-23 to 2026-12-19.
- **Refraction:**
  - `refract(-1)` is between 0.64 and 0.66. Working: −1 + 10.3/4.11 =
    1.50608°, tan of that is 0.026292, and 1.02/0.026292 = 38.80′ = 0.6466°.
  - `refract(90)` is between −0.0001 and 0. Working: 90 + 10.3/95.11 =
    90.1083°, and 1.02/tan(90.1083°) = −0.00193′ = −3.2e-5°.
  - `refract(-1.0001)` is exactly 0.
  - Sampling h from −1 to 90 in steps of 0.01°, and `Elevation − SunAltitude`
    hourly over 2026 at Denver: every value is in [−0.001, 0.7] when the true
    altitude is ≥ −1, and exactly 0 below. Working: the formula's argument
    h + 10.3/(h + 5.11) has slope 1 − 10.3/(h + 5.11)², which is positive for
    h > −1.9. So R falls steadily from 0.6466° at −1° to −3.2e-5° at 90°. The
    bounds leave margins of 0.053° and 0.00097°.
- **Phases:**
  - `NextPhases` from twelve start times (the 1st of each month in 2026,
    00:00 UTC) returns four events, all after the start and within 31 days of
    it, in time order, one of each phase, and 6 to 9 days apart in turn (a
    quarter of a lunation runs about 6.5 to 8.3 days);
  - at each returned instant, `MoonAt` gives the matching phase key. Its
    elongation is then within a degree of 0, 90, 180 or 270, well inside each
    ±22.5° sector;
  - illumination is ≤ 0.01 at new moon and ≥ 0.99 at full moon. Working: the
    moon's latitude reaches 5.15°, so the phase angle is at least 174.85° at
    new moon, giving k ≤ (1 + cos 174.85°)/2 = 0.0020. Full moon mirrors this;
  - illumination is 0.50 ± 0.02 at either quarter. Working: at 90° of
    elongation the sun's finite distance (Δ/R ≈ 0.0026) moves i by about
    0.15°, so k ≈ 0.5013.
- **Sector boundaries:** `phaseKey` maps each boundary to the sector it opens.
  For example, 22.5 gives `waxing-crescent`, 337.5 gives `new`, and 0 gives
  `new`.
- **Illumination** stays within [0, 1], sampled hourly over 60 days.
- `AltSunrise == rise.Stdh0Solar.Deg()` within 1e-12.
- **Longitude sign:** for Denver at 2026-06-21 18:00 UTC and Sydney at
  2026-01-15 02:00 UTC, `SunAltitude` equals the h from `coord.EqToHz`, given
  the same α and δ, ψ = −p.Lon and st = `sidereal.Apparent(jd(t))`, within
  1e-5°. Working: both compute the same formula in float64, and `asin`
  magnifies about 1e-16 of rounding to at most about 1e-8 rad (6e-7°), even
  near the zenith. That leaves a margin of 15×.

### `internal/web` (fixed clock via `Config.Now`, as the existing tests do)

- **No place:** `/api/almanac` with `Place` nil returns 404.
- **Shape:** with Denver and a fixed time:
  - every field is present, and `date` matches `TZ`;
  - `next` has four entries in time order;
  - `dayLength` equals `set − rise`, ±1 s;
  - the body contains neither coordinate.
- **Polar day:** with Longyearbyen on 2026-06-21:
  - `sun.always` is `"above"`;
  - `sun.rise` and `sun.set` are `null`;
  - `dayLength` is 86400;
  - `dayLengthChange` is `null`.
- **Cache:** a second request within 30 s returns the same `time`, and one
  after 30 s returns a new one.

### `cmd/stormkeep`

`loadConfig`:

- both empty: off, no error;
- both set: on;
- `0` and `0`: on;
- only one set: an error;
- unparsable or out of range: an error naming the variable.

### The page

There is no test harness for the page. Add a "Trying the Almanac" section to
`docs/how-to/run-it-locally.md`, in the style of "Trying the History
controls". Run with `WX_LATITUDE` and `WX_LONGITUDE` set (Denver's, for
example) and check that:

- the tile and the section appear, and the marker moves within a couple of
  minutes;
- every value has text, including "Not today" where it applies;
- the twilight table reads correctly with a screen reader;
- the layout collapses to one column in a narrow window;
- with both variables empty, neither appears.

## Done when

- `make check` passes: gofmt, vet, and tests with the race detector.
- The CI lint job's checks pass: `golangci-lint run` (v2.12.2, with the
  repository's `.golangci.yaml`), `node --check internal/web/static/app.js`,
  and `misspell -error -locale US` on the changed files.
- Every test above passes, with no tolerance, threshold or convention changed.
- `go.mod` and `go.sum` are byte-for-byte unchanged. Nothing imports
  `github.com/soniakeys/sexagesimal`, `deltat`, or the VSOP87 functions.
- No meeus or `unit` type appears outside `internal/astro`.
- With the location empty, the page looks and behaves exactly as before.
- With it set, the tile and the section show every value above, and the marker
  and elevation update without a reload.
- `docs/reference/api.md`, `docs/reference/configuration.md`,
  `docs/how-to/deploy-to-kubernetes.md`, `docs/how-to/run-it-locally.md` and
  `deploy/kustomization.yaml` are updated.
