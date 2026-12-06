# HTTP API

The page is built on four endpoints, which are also usable directly.

Every value is in **°C, m/s, hPa, mm, mm/h and km**, whatever unit system
the weewx database uses; the page converts for display. A missing value is
`null`. Times are Unix seconds, or `null`.

## `GET /api/now`

Current conditions and the day's figures. Cached for five seconds.

| Field | Meaning |
| --- | --- |
| `time` | When the current conditions were measured. |
| `source` | `live` when they came from a broadcast, `archive` when no broadcast has arrived since the dashboard started and they are the newest archive record. |
| `current` | `temp`, `feels`, `dew`, `humidity`, `pressure` (sea level), `pressureTrend` (change over three hours), `stationPressure`, `wind`, `gust`, `lull`, `windDir`, `rainRate`, `uv`, `solar`, `illuminance`, `precipType` (0 none, 1 rain, 2 hail, 3 both). |
| `windNow`, `windRecent` | The latest three-second wind sample and the last ten minutes of them, each `{t, s, d}`: time, speed, direction. |
| `today` | `high`, `low`, `gust` as `{v, t}`, and `strikes`. A live reading past the archive's extremes counts. |
| `rain` | `hour`, `day` (last 24 hours), `today`, `yesterday`, `month`, `year`, and `started`, the station's last "rain has begun". |
| `lightning` | `count3h` and `last` (`{t, km}`), from broadcasts since the dashboard started. |
| `records` | `since` (the first archive record), and `high`, `low`, `gust`, `wettest` as `{v, t}`. |
| `health` | `lastPacket`, `battery` (volts), `rssi` and `hubRssi` (dBm), and `archive`, the newest archive record. |
| `errors` | Present when part of the response could not be read, naming which part: `archive`, `today`, `records`, and so on. The rest is still filled in. |

## `GET /api/history`

The archive summarized into points for a chart, in one of two forms.

### `?range=day|week|month|year`

Cached for a minute.

| Range | Span | Each point |
| --- | --- | --- |
| `day` | 24 hours | 10 minutes |
| `week` | 7 days | 1 hour |
| `month` | 30 days | 6 hours |
| `year` | 365 days | 1 calendar day |

### `?from=YYYY-MM-DD&to=YYYY-MM-DD`

Any stretch of up to 366 days. Both dates are local calendar dates in `TZ`
and both are inclusive: the range runs from local midnight at the start of
`from` to local midnight at the end of `to`, so `from=2025-01-01&to=2025-12-31`
is the year 2025. `to` may be today or in the future, and `from` may be before
the archive begins; points with no records, and points after now, are `null`.

Each point is the smallest of 10 minutes, 1 hour, 6 hours and 1 day that
gives at most 400 points: one day gives 144 points, a week 168, a year 365 or
366. Daily points are calendar days, each from one local midnight to the next,
so they start at midnight even across a daylight saving change. The response
has `range` set to `custom`.

`range` can't be combined with `from` and `to`, and one of `from` and `to`
without the other is an error. A request that breaks a rule gets a 400 whose
body says which: both forms in one request, only one date, a date that is not
`YYYY-MM-DD`, `to` before `from`, or more than 366 days.

A range that ends before today never changes, so it is cached for an hour; one
that includes today is cached for a minute. At most 32 custom ranges are cached
at once, the oldest dropped first.

### Response

The response holds `range`, `from`, `to`, `width` (seconds per point), and one
array per measure, all the same length: `t` (each point's start), `temp`, `dew`,
`humidity`, `pressure`, `wind` (means); `gust`, `uv` (highest); `rain`,
`strikes` (totals); `solar` (mean); `windDir` (mean direction, weighted by
speed). A point with no records is all `null`, so a chart shows the gap.

## `GET /api/almanac`

The sun, twilight and moon for the station's location and today's date in `TZ`.
Cached for 30 seconds. Subject to `WX_ALLOW_FROM`. Answers 404 with the body
`almanac needs WX_LATITUDE and WX_LONGITUDE` while those are empty. The
response never includes the coordinates. Times are Unix seconds, or `null` when
the event didn't happen that day.

| Field | Meaning |
| --- | --- |
| `time`, `date` | When it was computed, and today's date in `TZ` as `YYYY-MM-DD`. |
| `sun` | `rise`, `set`, `noon` (solar noon), `dayLength` and `dayLengthChange` (seconds), `elevation` (degrees), and `always`. |
| `twilight` | `civil`, `nautical` and `astronomical`, each `{dawn, dusk, always}`. |
| `golden`, `blue` | `morning` and `evening`, each `{start, end}`. |
| `moon` | `phase`, `illumination` (0 to 1), `rise`, `set`, `always`, and `next`: the next new moon, first quarter, full moon and last quarter as `{phase, t}`, in time order. |

`always` is `""` when the sun or moon crossed the threshold that day, `"above"`
when it stayed above it all day and `"below"` when it stayed below. `dayLength`
is the local day's length (86400, or 82800 or 90000 across a daylight saving
change) when the sun is `"above"` all day, and 0 when it is `"below"`. It is
`null` when only one of `rise` and `set` happened. `dayLengthChange` is today's
`dayLength` minus yesterday's, and `null` unless both days have a sunrise and a
sunset. `phase` is one of `new`, `waxing-crescent`, `first-quarter`,
`waxing-gibbous`, `full`, `waning-gibbous`, `last-quarter` and
`waning-crescent`.

Conventions:

- **Today** is the local calendar day in `TZ`, so a daylight saving day is 23
  or 25 hours long. An event after midnight belongs to the next day.
- **Horizon:** every time is for a level horizon at sea level, as NOAA and USNO
  publish them. `WX_ALTITUDE` is not used.
- **Sun altitudes** are the geometric altitude of the sun's center:

  | Event | Altitude |
  | --- | --- |
  | Sunrise, sunset | −50′ (−0.8333°) |
  | Civil twilight | −6° |
  | Nautical twilight | −12° |
  | Astronomical twilight | −18° |
  | Golden hour | −4° to +6° |
  | Blue hour | −6° to −4° |

  Golden and blue hour have no official definition; these are the common
  photographic ones.
- **Moonrise and moonset** are when the moon's upper limb reaches the horizon,
  with refraction and parallax included (Meeus ch. 15).
- **`elevation`** is apparent: refraction is added when the sun is at −1° or
  higher.
- Positions come from Meeus's *Astronomical Algorithms*. The difference between
  terrestrial and universal time (about 69 s) is ignored.

## `GET /api/stream`

[Server-sent events](https://html.spec.whatwg.org/multipage/server-sent-events.html)
as broadcasts arrive:

| Event | Data |
| --- | --- |
| `wind` | `{t, s, d}`, every three seconds |
| `obs` | `{t}`: a full observation has arrived; fetch `/api/now` |
| `strike` | `{t, km}` |
| `rain` | `{t}`: rain has begun |

A comment line every 20 seconds keeps idle proxies from closing the
connection.

## `GET /healthz`

`ok`, always, from anywhere: it is exempt from `WX_ALLOW_FROM` because the
kubelet probes from the node.
