<!-- Frontend_Home_Presentation.md: explains the built-in Home presentation: text styles, the Home palette and background media. -->
<!-- Connects the Home palette and presentation setting with their renderer, CSS and administrator APIs. -->
<!-- Exists to keep Home page guidance aligned with the product. -->
<!-- Part of the Frontend Guide; Frontend_Guide.md lists every focused frontend guide. -->

# Frontend Guide: Home Presentation

Part of the [Frontend Guide](Frontend_Guide.md); the Home page itself is described in [Home page](Frontend_Home_Page.md).

## Built-in Home presentation

### Home without introductory text

Choose **No text below title** in the Home palette to keep the Serif story heading, including its short italic accent. A longer slogan and the description stay
hidden; the content boxes follow the heading. This choice starts at the top and keeps the current horizontal position. The position picker remains available
afterwards. On phones the existing horizontal layout still applies. The stored text and line reveal preferences are retained; the reveal controls are hidden until
another style is chosen. Saving uses the ordinary Home presentation endpoint. Before rolling back to an application without this preset, select and save a supported
style.

### Serif story text style

The Home palette offers **Text style** (Default / Serif story / No text below title), **Line reveal** (Off / Line by line), bounded start-delay/interval ranges, and
a Serif-only phone-size stepper (12–18 px, step 1, default 15): translated −/+ buttons have 44 px targets, disable at the bounds and announce the px value through
`aria-live`. The owner's 17 October exception to K381 permits text style; K466 also permits logical alignment and its phone override; K474 permits phone story size.
Other expansion remains frozen. Copy belongs to the source-owned Finnish/English palette dictionary, without language keys or a migration.

The opt-in `text_style` in presentation schema 5 selects `default`, `serif_story_v1` or `none`; `reveal` holds `mode` (`none` / `lines`), `start_ms` (0–5000,
initial 3000) and `interval_ms` (200–2000, initial 800). Unknown, missing, null, extra and wrongly typed fields fail strict Go/browser validation. Old v1/v2 rows
read with default typography and reveal off, preserving their stored revision. Every palette save carries the complete text style even when it was untouched.

Serif story uses upright Georgia / Times New Roman; a non-empty slogan of at most 40 trimmed Unicode code points joins the title as an italic accent (emoji surrogate pairs count once).
Longer slogans appear once as the first paragraph below the title, before the story lines, in italic Georgia / Times New Roman and the accent colour.
The lead keeps its desktop 17–22 px clamp, 1.4 line height and story shadow (17 px at the 1180 px step); at the unchanged 760 px container step, story lines use `phone_story_size` with a 15 px fallback and 1.45 line height (15 → 21.75 px), and the lead follows at size + 1 px (12→13 … 18→19). It is visible from first paint, outside the reveal, without changing story-line indexes; title sizes stay unchanged.
Blank slogans render neither accent nor lead; the site-name title fallback remains, and the hero's language follows its rendered copy.
Keep title and slogan short, e.g. “Matkatiedot ja -edut” + “yhdellä silmäyksellä”.
Each description line becomes one paragraph; blank lines start sections and a
whole line `**…**` marks bold emphasis. Only the outer markers are removed;
other asterisks stay literal. All copy uses text nodes. Default keeps the existing
separate slogan and literal paragraph rendering.

`front_page_serif_story.css` owns responsive fonts, colours and shadows under
`.front-page-hero--serif-story-v1`, with explicit body theme classes overriding
OS preference. Text inherits hero alignment; story and emphasis paragraphs wrap at every
width, keeping authored lines separate and the configured maximum story-column
width. Font sizes use container units (`cqi`) and the 1180/760 px container queries
follow the content scroller's width, accounting for a docked side menu. The hero
uses the full stage width when needed: a title and accent that fit stay on one
line; otherwise the heading wraps in balanced lines inside Home's gutters, and a single word
too long for the content width breaks rather than running off-screen. No navigation,
listing, media or background setting is changed. There are no custom font,
colour or CSS-string controls, and WL170 only reserves this existing ownership.

All lines occupy their full height on the initial render. Optional CSS keyframes
fade for 650 ms and slide from −12 px for 750 ms, after the configured start and
interval; lines beyond 40 share line 40's delay. Reduced motion shows all lines
at once. Entering reduced motion latches completion until the next text render;
leaving it never re-hides lines. Preview, save, Reset and language changes rebuild
the text and restart once; theme changes retain the running nodes and animation.
Deactivation removes the motion listener. No reveal timers or authored inline
styles are used; bounded delays and indexes use CSSOM custom properties.

`T21_home_text_style.spec.ts` is a GET-only fixture proof using the actual signed-in
viewer id. It covers the reference's exact Finnish/English 12-line story, desktop
and phone wrapping, a long slogan at 1920 px with the menu docked, timing, stable
geometry, theme continuity, language restart and reduced motion. Native
screenshots go under `data/testing/wo38a/after/`
(or the configured test runtime root's `wo38a/after/`). It never enables Home.
At 15 px with inherited phone alignment, a non-default text style stores schema 3.
The default style then stores v2 and stays readable by older binaries. Pre-v3 binaries
cannot read a v3 row: before a downgrade, set Text style to Default and Line reveal
to Off and save (which stores v2), or restore the row from a compatible backup.

### Home palette and presentation setting

The administrator-only house-and-palette button beside the gear lazy-loads
`admin_tools/home_palette_builder.js` with the same `/api/admin/front-page`
permission. Both Home and dataset palettes use `presentation_palette_shell.js`
and `presentation_palette.css`: dragging, native resizing, translated controls,
close/Escape focus, status toasts and draft ownership have one implementation.
Closing keeps preview; Reset restores saved values and panel geometry; leaving
Home releases preview. Save preserves edits made while its request is pending.

Home's JSON setting `front_page_presentation` reads as schema version 7: `anchor`,
`horizontal_margin_px`, `vertical_margin_px`, `box_heading_gap_px`, `box_row_gap_px`, `alignment`, `phone_alignment`,
`phone_story_size`, `max_width_px`, four theme wash/opacity fields, and `text_style`. The definition
in `frontend/shared/front_page_presentation/definition.json` is imported by the
browser and embedded by Go.
The hero margins are 0–320 px (step 1, initial 40). **Space below box headings** sets the gap from a Home box heading to its first row (5–30 px, step 1, initial 8); the same gap applies to Home search results on phones and desktops. **Space between rows in a box** controls adjacent database rows on those same surfaces (initial 23 px). The slider moves in whole pixels up to 30 px; stored values keep the definition's 9.6–30 px in steps of 0.1, so a saved fractional value such as 23.2 px stays valid, shows its exact size and rests on the nearest whole pixel until the next move. Older saved layouts without a row spacing of their own use the 23 px default. A pixel setting, the default included, uses the original 0.6 rem spacing as its floor up to 30 px. Choosing the minimum restores the original spacing, 0.6 rem at every reader font size. The last row keeps its original distance from **Show all**. In the light theme, row and **Show all** links use a darker shade of the existing link colour. The maximum width is 320–1600 px (step 10, initial 1120). A graphical 3 × 3 button grid
chooses the anchor; arrows select and focus adjacent cells, Home/End choose the
first/last. The existing glyphs choose logical start, centre, end or justify,
with translated names and `aria-pressed`; Enter/Space activate buttons. Start/end
follow the language direction; Finnish/English retain their left/right appearance.
Alignment changes lines within the content-sized block, preserving its anchored
edge. Justify keeps the title and final paragraph lines at the logical start.
Equal axis margins apply at all nine anchors; narrow desktop insets are capped
at 8% of available Home width per side (`min(saved margin, 8cqw, remaining space
above the 320 px text minimum)`). Long text expands downward, making vertical
anchors equivalent when text exceeds the available height; full narrow text
similarly makes horizontal anchors equivalent. Phones (width ≤700 px) use 16 px
insets and ignore the horizontal anchor: the block fills the space between the
gutters, so alignment shows even for short text. The vertical anchor still
applies; long text flows from the top and scrolls. **On phones** offers
`phone_alignment: inherit | start | center`, initially `inherit` (As elsewhere).
Overrides affect hero text, including Serif story; top-row buttons keep their layout. Phone story size is hidden for Default because only Serif story consumes it; switching styles retains the size in the same preview/save/reset draft.

A missing setting returns the centred default with revision `none`: the block
is centred on both axes with logical start alignment. Version-one reads convert
normal → start, artistic → centre, one margin → both and supply default media.
Version-two/three reads map left → start, right → end, retaining centre/justify;
v1–v3 gain inherited phone alignment; v1/v2 gain default text style; v1–v4 gain a 15 px phone story size; v1–v5 gain an 8 px box heading gap; v1–v6 gain the 23 px default row spacing (older binaries fill in the original 9.6 px).
Strict Go/browser writes require complete v7; the admin API also accepts complete
v2/v3/v4/v5/v6 storage forms. One Go policy (`CanonicalStored`) selects downgrade-safe
storage: a row spacing other than the 23 px default, the 9.6 px original included, stores v7. Restoring 23 px uses the prior storage format; a v7 row that an older binary saved with 23 px stays readable and is normalized by the next palette save. An older binary whose default is 9.6 px shows rows without their own spacing at 9.6 px. A non-default box heading gap then stores v6. Restore 8 px and save before rolling back to an older binary. With the default gap and 15 px phone story size, inherited phone alignment stores v3 with start → left, end → right,
or ten-field v2 without `text_style` when style is default and reveal is off.
That v2 form discards inactive timings, which read back as 3000/800. Only an
explicit phone alignment stores v4; a size other than 15 px stores v5. Pre-change 9.5.x binaries refuse v5: before rollback, set the size to 15 px and save (v4 or lower).
Before rollback to 9.5.1, also re-save phone alignment **As elsewhere** to remove v4.
Public/admin GETs return v7 and its revision together; reads hash the original
stored bytes and timestamp without rewriting them. POST `{presentation,version}`
writes only presentation under its advisory lock and revision; stale or competing
first writes return 409. Saves stamp the row and return `{version,presentation}`
with actual stored revision and normalized v7. The palette adopts both. Other
Home writes preserve presentation. Generic settings accept canonical v2/v3/v4/v5/v6/v7
only; malformed stored values fail visibly.

Light and dark sections each offer Theme wash and Media opacity (0–100%, step 1).
Wash blends toward white in light mode and the dark background in dark mode;
media opacity controls images and videos separately from that wash. The dark
default retains 20% media opacity and no wash. Light mode uses 75% opacity and
15% wash so media remains visible. Both pairs participate in preview, reset and
save, and CSS follows the application's resolved theme class even when the OS
preference differs. Video cross-fades and image focal points retain their behavior.
`front_page_presentation_renderer.js` applies the whole presentation before the
first content frame; no second settings request or late layout shift is needed.
The grid stage fills the scroller (less the sticky phone bar) and grows for long text. `front_page_box_spacing_observer.js` measures its unused tail after the hero, including anchor-only previews; visit teardown disconnects both observers.
CSS subtracts that tail only from the boxes' top margin, preserving the hero's anchor/alignment. Both layouts use `--home-block-gap` (40 px), `--home-hero-blocks-gap` and `--home-page-bottom-space`; phone bottom padding adds the safe-area inset inside the scroller.

### Background uploads

When a file is rejected for its type or size, Home settings reports the reason,
the selected size, the allowed size and how to continue next to the file field.
A rejected replacement clears the pending file without replacing the saved
background. Select a valid file to resume saving the replacement.

Background uploads retain PNG/JPEG/WebP with a 10 MiB file ceiling, plus
MP4/WebM with a 50 MiB ceiling matching the media library. The request body
allows 1 MiB of multipart overhead. Videos are signature-checked and stored
only under `site_media/front_page/original/`; the protected route refuses
resized video URLs, other files and disabled Home access. The decorative video
uses autoplay, mute, loop, inline playback and focal-point positioning with
`object-fit:cover`. Reduced motion disables autoplay, changes pause playback,
and teardown releases its source and preference listener. Image variants,
focal points and transactional replacement cleanup retain their existing rules.
While the bars are frosted, beside the docked menu (> 1850 px) the same layer
reaches back beneath the menu (Option 2, #189), so the menu shows Home's own picture or video blurred.
The cover box then spans the whole application shell, which is the same box and framing as with the menu closed.
No second player or picture copy is made, and the picture holds still while the menu slides
([bar surfaces](Frontend_Coding_Conventions.md#73-bar-surfaces-and-the-frosted-bars-experiment)).
