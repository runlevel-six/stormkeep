# Almanac: draw the sun marker as a sun

> Status: draft for review. Once merged, this doc is the whole spec for the change.

## Goal

The Almanac tile's arc marks the sun's place in the day with a plain orange
dot. Draw it as a small sun instead: a yellow disc with eight short rays. It
should read as a sun at a glance, at every size the tile renders, in light and
dark themes and in forced-colors mode, without crowding the arc's labels.

Nothing else changes: the arc's geometry, where the marker sits, when it's
hidden, the `aria-label` text, the API and the rest of the page.

## How the marker works today

- **Markup** (`internal/web/index.html`): the last child of `svg#arc`
  (`viewBox="-66 -68 132 90"`) is `<circle id="arc-sun" r="5" class="arc-sun is-off"/>`.
- **Style** (`internal/web/static/app.css`): `.arc-sun` is filled with
  `--series-2` (the orange chart series). A 2-unit stroke in `--surface` makes a
  halo that cuts the track and horizon under it. Under `forced-colors: active`
  the fill is `CanvasText`.
- **Placement** (`renderArc` in `internal/web/static/app.js`): the script sets
  `cx` and `cy` from `arcPoint(f, ARC_R)` and toggles `is-off` to hide the
  marker when the sun is down. Nothing else reads the marker. It isn't
  interactive, animated or hit-tested. Its meaning is carried in text by the
  SVG's `aria-label` ("Sun 4 h 12 min after sunrise, 32.4° above the
  horizon").

### Rendered size

The arc is `width: 100%; max-width: 240px` inside the tile's content box, so one
SVG unit is between **1.58 px and 1.82 px**:

| Where | Arc width | px per unit |
|---|---|---|
| Phones (one column, viewport ≥ 314 px) | 240 px | 1.82 |
| Desktop, 1180 px page (four columns) | about 233 px | 1.77 |
| Narrowest tile (250 px wide) | about 208 px | 1.58 |

Phones show the marker at its **largest**. The smallest case is a desktop
window whose tiles are close to their 250 px minimum. Today's dot is 10 units
across (15.8–18.2 px), or 12 units (18.9–21.8 px) including its halo.

## The new marker

### Shape

All sizes are in SVG units, centered on the marker's position.

| Part | Geometry | At 1.58–1.82 px/unit |
|---|---|---|
| Backing (cuts the track and horizon) | circle, r = 8, fill `--surface` | 25–29 px across, invisible on the tile |
| Disc | circle, r = 3, fill `--sun`, 1-unit stroke `--sun-ink` (outer edge r = 3.5) | 11–12.7 px across |
| Rays | 8 lines at 0°, 45°, … 315°, from r = 5.25 to r = 6.75; stroke 1.5, `--sun-ink`, round caps (drawn from r = 4.5 to 7.5) | 2.4–2.7 px thick, 4.7–5.5 px long |
| Overall | 15 units across | 23.6–27.3 px |

Why these numbers:

- **Eight rays, short and round-capped.** This is the usual small sun glyph.
  At about 24 px, eight rays separate cleanly. More rays run together, and
  fewer start to look like a cross or an asterisk. The rays keep one fixed
  orientation (one points straight up) and don't turn as the marker moves
  along the arc.
- **A one-unit gap between the disc's edge (r = 3.5) and the ray caps
  (r = 4.5).** That's 1.6–1.8 px, enough for the rays to stay separate from
  the disc on a 1× screen.
- **Similar visual weight.** The disc is smaller than today's dot, but disc
  plus rays cover about the same area (about 71 square units against 79), so
  the marker doesn't look heavier next to the 8-unit labels.
- **It fits between the labels.** The outer edge is 7.5 units and the backing
  8. At sunrise (−50, 0), the closest part of the "Sunrise" label is the top
  corner of its "S", about 9 units away. At solar noon (0, −50) the backing
  reaches y = −58, and the "Solar noon" label sits above its baseline at
  y = −59. Neither overlaps. Like today's dot, the backing covers the noon
  tick while the sun is within about 8 units of it (roughly 30 to 40 minutes
  either side of solar noon, depending on day length).
- **No layout shift is possible.** The arc's `viewBox` is fixed and the SVG has
  `overflow: visible`, so the marker's size never changes the tile's layout.

### Color

Add two color roles next to the others. Each theme sets them once, which
follows the comment at the top of `app.css`:

| Role | Light | Dark |
|---|---|---|
| `--sun` (disc fill) | `#fab219` | `#fab219` |
| `--sun-ink` (rays and disc edge) | `#b45309` | `#fab219` |

- **Light theme:** yellow on the light surface (`#fcfcfb`) is only about
  1.8:1, below the 3:1 that WCAG 1.4.11 asks of graphics that carry meaning.
  The dark amber rays and disc edge are about 4.9:1 against the surface, so
  they draw the sun's outline. The yellow fill inside them keeps it looking
  like a sun.
- **Dark theme:** the yellow is about 9.5:1 on the dark surface (`#1a1a19`),
  so no outline is needed. `--sun-ink` equals `--sun`. The 1-unit edge is
  still drawn but merges into the disc, so the geometry is the same in both
  themes.
- `#fab219` is the value `--warning` already uses. The sun gets its own role
  anyway, so that the two can diverge later. `--series-2` stays the chart
  color and is no longer used by the arc.
- **Color isn't the only cue.** The rays make the marker's shape different
  from every other mark on the page, and the `aria-label` carries the same
  information as text.
- The dark values go in **both** dark blocks (the `prefers-color-scheme: dark`
  media query and `:root[data-theme="dark"]`), as the existing roles do.

### Markup

Replace the circle with a group in the same place (still the last child of
`svg#arc`):

```html
<g id="arc-sun" class="arc-sun is-off">
  <circle r="8" class="arc-sun-back"/>
  <path class="arc-sun-rays"
        d="M0-5.25V-6.75M0 5.25V6.75M-5.25 0H-6.75M5.25 0H6.75M3.71-3.71L4.77-4.77M-3.71-3.71L-4.77-4.77M3.71 3.71L4.77 4.77M-3.71 3.71L-4.77 4.77"/>
  <circle r="3" class="arc-sun-disc"/>
</g>
```

(The diagonal ends are 5.25 and 6.75 multiplied by cos 45°, rounded to two
decimals.)

### CSS

Replace the `.arc-sun` rule with:

```css
.arc-sun-back { fill: var(--surface); }
.arc-sun-rays { fill: none; stroke: var(--sun-ink); stroke-width: 1.5; stroke-linecap: round; }
.arc-sun-disc { fill: var(--sun); stroke: var(--sun-ink); stroke-width: 1; }
```

In the almanac's `@media (forced-colors: active)` block, replace
`.arc-sun { fill: CanvasText; }` with:

```css
.arc-sun-back { fill: Canvas; }
.arc-sun-rays { stroke: CanvasText; }
.arc-sun-disc { fill: CanvasText; stroke: CanvasText; }
```

`.is-off` already hides any element, so hiding the group works unchanged. No
inline styles are used, which keeps the CSP (`style-src 'self'`) intact.

### Script

In `renderArc`, place the group with a transform instead of setting `cx` and
`cy`:

```js
if (up) {
  const [x, y] = arcPoint(f, ARC_R);
  marker.setAttribute("transform", "translate(" + x + " " + y + ")");
}
```

`transform` is an SVG attribute, not a style, so the CSP allows it. Nothing
else in the script changes.

## Alternatives considered

- **Keep the orange and only add rays.** It's the smallest change, but the
  request is for a yellow sun, and the orange is the second chart series
  elsewhere on the page.
- **All yellow in both themes.** This fails contrast on the light theme (about
  1.8:1).
- **All dark amber in the light theme.** This passes contrast, but at this size
  it reads as orange or brown rather than as a sun.
- **A glow (blur filter or soft halo).** It adds ink without helping legibility
  at about 24 px, looks muddy on the light surface, and a filter costs more to
  paint than three plain shapes.
- **An icon from an open icon set.** The shape is simple enough to draw in a
  few lines and fit to this arc. Drawing it here avoids a license notice and a
  new asset.

A separate survey of how weather apps draw their sun icons was requested but
hasn't been run yet. If it recommends a different ray count, ray length or
color, adjusting this design means changing the path, the radii and the two
color roles only. No other part of the design depends on those numbers.

## Out of scope

- The moon, the noon tick, the labels, the track, or any other part of the
  Almanac tile or section.
- Animation of any kind.
- New dependencies or assets: `go.mod`, `go.sum` and `static/` (apart from
  `app.css` and `app.js`) don't change.

## Tests

The page's drawing code has no automated tests. The arc is checked by hand, as
`docs/how-to/run-it-locally.md` describes for the Almanac.

- **`make check`** passes, including `node --check` on `app.js`.
- **The existing Go tests** in `internal/web` pass unchanged. Nothing in them
  reads the marker.
- **By hand**, run with `WX_LATITUDE` and `WX_LONGITUDE` set, then check:
  - the marker reads as a sun, in light and dark themes, at the arc's
    largest size (a phone-width window, 240 px arc) and its smallest (a
    window whose tiles are near 250 px wide), and at both 1× and 2× device
    pixel ratios;
  - the track and horizon are cut cleanly around the marker, and the rays
    don't cross them;
  - near sunrise and sunset the sun doesn't overlap the "Sunrise" or
    "Sunset" label, and near solar noon it doesn't overlap "Solar noon". The
    marker follows the browser clock, so to see these positions, run with a
    `WX_LONGITUDE` whose local solar time is currently just after sunrise,
    just before sunset, or at noon (15° of longitude per hour);
  - with forced colors emulated in the browser's developer tools, the sun
    shows as a solid `CanvasText` shape on `Canvas`;
  - when the sun is down, the marker is hidden and the tile has `is-night`,
    as before;
  - the arc's `aria-label` still updates.
- **Screenshots** of the arc before and after, in light and dark themes, go
  with the pull request.

## Done when

- `make check` passes. The CI lint job's checks pass: `golangci-lint run`,
  `node --check internal/web/static/app.js`, and `misspell -error -locale US`
  on the changed files.
- The marker is the disc with eight rays described above, in both themes and
  in forced-colors mode, and the hand checks above pass.
- No other element of the page looks or behaves differently.
- `docs/designs/almanac.md`'s description of the arc says "a sun marker" and
  still holds. It needs no change.
