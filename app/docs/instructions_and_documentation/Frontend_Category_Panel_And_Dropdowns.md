<!-- Frontend_Category_Panel_And_Dropdowns.md: explains category selection, the category panel and dropdowns. -->
<!-- Connects row-group categories and unified filters with the shared multiselect popup and result views. -->
<!-- Exists to keep category, selected-filter and dropdown guidance aligned with the product. -->
<!-- Part of the Frontend Guide; Frontend_Guide.md lists every focused frontend guide. -->

# Frontend Guide: Category Panel and Dropdowns

Part of the [Frontend Guide](Frontend_Guide.md). Section numbers continue those of the former single-file guide, so older references to them stay valid.

The administrator’s Classes and categories window uses the existing row-group endpoints and captures the row selection when opened. Catalogue requests use `target` and membership writes carry `dataset` in the body, keeping the administrator pool. Saving sends only edited names and changed assignments, then calls the unified refresh so the first-page category reconciliation and committed search caches retain their existing owners. Partial failures retain the remaining draft and report that earlier successful requests persist.

A class replacement uses one atomic membership POST, which removes peer values
and assigns the chosen value in the backend transaction. The editor advances
all membership baselines under that heading only after the replacement
succeeds; a failed POST leaves the old assignment available for retry or
cancellation when the chosen value or heading is disabled. Explicit clearing
uses DELETE, and category checkboxes keep independent membership changes.

A successful, current full first-page response resolves category selections and modes
from `row_group_selection: {slugs, modes}` (never from the capped facets)
through `row_group_facet_printer.js`. Removing unavailable values also updates
the same search's filter/execution signatures and its AI request context, and rekeys a matching remembered row prefix in `dataset_loaded_rows.js`. It keeps
ordinary filters, search identity, rows, projection and next offset, without
another fetch. Ordinary view builds remember their rows after reconciliation;
searched listing reloads rekey the prefix already remembered by infinite scroll.
Omitted selection metadata, failures, later pages and stale responses cannot resolve it.

## Category panel and selected filters

The existing row-group printer (`filterbar/filter_list/row_group_facet_printer.js`)
shows a 550 px category card before selected tags and the shared result count;
`dataset_view_printer.js` owns that placement. Heading buttons open one shared multiselect popup at a time over the results,
without changing the card's height or the results' position. The persistent card
controller (`row_group_facet_card_builder.js`) lazily creates one instance per
heading, anchored to its stable button and owned by the connected dataset tab.
This explicit owner keeps a popup alive across a full redraw: the old results and category card remain mounted while the next view builds off screen, then a current completed view replaces the result surface once. Heading badges count selections; row numbers count
hits. The first three headings are shown initially, with selected headings
always reachable and remaining headings available through Show more. The panel
lists up to 200 readable values; the server caps the vocabulary in administrator
`sort_order` order before counting, with selected values pinned before the cap.
Every heading's dropdown, including the untitled group, opens with the largest
`row_count` first. Equal counts retain server order, so `sort_order` breaks ties.
The opening order stays fixed through count refreshes until the popup closes;
new values follow known values, ordered by their arrival counts. The next open
sorts all current values again. Other consumers retain the server's value order.

The site-wide text setting `category_filter_button_width_mode` chooses
`fill_row_with_centered_label` (Model D, the default: buttons fill each row and
centre the label plus arrow) or `fit_to_label` (Model C: buttons hug their content).
Both retain a 6 px label-to-arrow gap when unselected. Empty selection badges
have no box at any width; selecting a value adds a badge and may re-wrap a row.
`/api/auth-modes` reads the setting per request for visitors and signed-in users,
independently of Home. Missing, unreadable or unknown values use Model D.
The document's `data-category-filter-button-width-mode` attribute drives the CSS;
guarded local storage supplies only a refresh hint and the server answer wins.
There is currently no per-tab override or palette control for button width.

The appearance palette's Dataset tabs toolbox offers **Category heading
order**: **Administrator's order** (`manual`, the default) retains heading
`sort_order`, then ID, with the untitled heading treated as 0/0. **Most results
first** (`result_count`) sorts by the sum of each heading's returned value counts,
descending, with the same manual tie breakers; the untitled heading participates.
The first authoritative first-page response establishes a reference on the newly
built card. Selections, search, filters, match-mode changes and clearing reuse
that reference throughout the visit. Manual retains dormant sums for a later live switch; they never affect its order or visibility. A new dataset container or page reload
recomputes it. A reload or deep link already carrying selections/search uses
that filtered first response, without an extra unfiltered request. Headings absent
from the reference follow known ones, using their current sums and manual tie
breakers. The first three by this order are initially visible; Show more exposes
the remaining headings, and selected/open headings stay reachable. A live palette
preview/save re-sorts the existing card from its stored sums without refetching.
Only a site choosing Most results first stores the new key. Older binaries cannot read that site's appearance; before a downgrade, choose Administrator's order and save (which removes the key), or restore a backup. Sites that never choose Most results first stay readable.
Zero-hit values stay visible, dimmed through theme text tokens, and selectable;
only the 20-selection limit blocks an unchecked value, exposing `aria-disabled`
without evicting a previous selection. Dimming never disables a value.
The popup is a named nonmodal dialog containing a named multiselect listbox.
Include-only options are single interaction targets with decorative checkbox
marks and accessible names that include hit counts. The compact header centres the title,
Settings gear and close button on one row. Match radios and expandable help
are hidden behind the gear; the limit notice sits above search inside the popup; category clear and
zero-results recovery stay on the card.
Its name search is local to that returned list, never a complete vocabulary
query. Escape closes settings first and returns focus to the gear; the next Escape
or the main close cross closes the popup and returns focus to the heading; refreshes and language
switches retain the open panel, query, focus, caret and list scroll position.

Selections use unified filters and the `row_group` URL parameter with a 20-value
limit. Multi-valued and untitled legacy headings with at least two returned values
offer a settings gear named after what it opens (`row_group_match_legend`: **Kun
valitset useita** / **When you select several**). It exposes `aria-expanded`, `aria-controls` and opens
a settings section before name search. Its own header centres **When you
select several** / **Kun valitset useita**, the ? help button and a close button
on one row; closing it restores focus to the gear. Two stacked native radio
rows follow that header. **Accept any** / **Mikä tahansa käy**
(default) has a fixed **More results** / **Enemmän tuloksia** tag; **Require all** /
**Kaikki vaaditaan** has **Fewer results** / **Vähemmän tuloksia**. The tags are part
of the accessible radio names. They describe the relative direction, including
equal totals with zero or one selection; they are not calculated counts.
The 44 × 44 px help button in the settings header expands
three lines below the radios: the existing ANY explanation, the existing ALL explanation
(including candidate-value counts), and **Selections under different headings
always narrow the search together.** Its translated name is **Explain how
selections combine** / **Selitä valintojen yhdistäminen**. `aria-expanded` and
`aria-controls` expose its state and target; it stays open through result and
language updates, retains focus, and resets when the popup closes. Native arrow
keys select modes; Tab follows the main header, settings header, radios, expanded
help and search, then options and the resize handle. While
open, the named explanation region also takes keyboard focus for native scrolling.
The changing mode hint remains connected to the dialog, fieldset and radios by
`aria-describedby`, hidden visually for multi-valued headings. Single-valued
headings retain their visible hint and ANY matching. A heading with fewer than
two values hides the whole selector, including help. On narrow popups, effect
tags wrap below their labels; selection and focus use native radios plus borders
and theme tokens. Headings always combine with AND. `row_group_mode=1:all,3:all`
records only ALL preferences, sorted by heading ID; legacy values use ID 0. A
readable heading can retain its mode without selections, with no filtering effect.
Removing one selection tag retains its mode; there is no separate mode tag. Clearing
categories removes both category parameters and preserves search/ordinary filters. The shared selected-tags row
(`active_filter_tag_printer.js`) adds Selected: and Clear all; Clear all invokes
`top_row_builder.js`'s existing whole reset, including text search, ordinary
filters, modes and paging, while preserving view and ordinary sorting. Tag redraws keep Clear all connected and reuse its listener, preserving keyboard focus when a chip-removal build settles before the next Enter. All three selected chips (text search, ordinary filters and category values) use
`active_filter_chip_builder.js`; their owners retain label formatting, translation and removal commands.
`active_filter_tags.css` owns their geometry: Selected: first,
chips in the middle and Clear all last, with each wrapped line centred. The row and category card share the search column's `--filterbar-hero-content-max-width` and auto inline margins above 700 px; up to 700 px the hero's row spans the whole column like the tools box, wrapping within it. The phone top bar does not move this row; only an opened article uses its sidebar. Chips have
6 px corners, inherited font size, zero vertical padding and a 33 px minimum height; logical inline padding
is 12 px on the label side and 4 px on the button side. At desktop widths the remove
button is 24 × 24 px and Clear all has no 44 px minimum, so a single-line chip is
33 px tall (the owner's 11.10.2026 choice, 7 px above the former 26 px chip). At widths up to 700 px or
on any coarse pointer both controls keep real 44 × 44 px touch targets, giving
46 px single-line chips. The K282 size values live together as custom properties
in the row's stylesheet block; the media query only chooses the touch values.
The palette's Dataset tabs group offers Remove button: Before the label / After
the label. This site-wide, theme-independent choice
(`shared.active_filter_remove_side`: `start` / `end`, default `start`) cannot be
overridden by a tab. The [dataset appearance guide](Frontend_Dataset_Appearance.md)
owns its storage, editing rights and revision-protected save contract. The
palette's own copy dictionary supplies its translated labels.
Appearance fields also participate in database validation;
new fields require a versioned rules migration and regenerated bootstrap/snapshot. Preview and reset reorder
existing labels in real DOM order, preserving the remove button's focus and
listeners without rebuilding filters or sending requests. Site patches omitting
the field preserve the saved side. Tags continue
to move into an open article's sidebar, whose explicit left alignment stays. The shared count publishes its numeric
value so zero-result guidance never parses translated labels or requests new
counts. Guidance is shown only for zero results with selected categories.

Category toggles, tag removal, match-mode changes and category clear each use one first-page listing refresh. Busy state announces work without discarding subsequent choices; listing/search generations reject older replies and card builds. During a committed search, its listing owns row replacement: the search does not empty rows first, and replacement cards build off screen before one guarded swap. Later-page requests still belong to endless scrolling, which stops before observing or fetching when the current search/filter/sort count is already loaded. Card fields have their card ancestor during construction but wait for the accepted, connected swap before receiving `easelect:card-mounted`. `card_resource_lifecycle.js` releases keyword/detail observers, timers and card listeners on replacement or abandonment; reordering a keyword inside its parent keeps it alive. The search-owned AI “See also” group uses this same connected mount notification and disposal on replacement, explicit search clearing and cancelled staging builds. A current build failure clears stale rows and counts, keeps the selected filters and shows the existing keyed failure notice as a toast and persistent result alert. Cancelled work leaves the committed surface alone; the next selection can replace the alert. Search never retries a null listing reload: missing initial card hosts already use the listing owner's guarded rebuild and its same first page, while failed or abandoned work ends that action.

Both application themes use `variables.css` tokens; fonts and spacing are scoped to the card and the opt-in class on
the portalled popup. The option list scrolls within a screen-sized shell capped
at `min(600px, available height)`. A visible bottom grip is a focusable resize
separator: drag it or use Up/Down in 20 px steps (reversed for an upward popup),
Home for minimum and End for maximum. A chosen height is browser-local viewer
memory, separate for rich and plain popup kinds (`filterest.multiselect.height.rich`
and `.plain`), never a shared setting. All storage access is guarded; denied or
invalid storage leaves the control usable. A smaller viewport temporarily clamps
the height without overwriting the remembered preference. Search and the main
header stay fixed; the settings section can scroll independently on short screens.
Controls offer 44 px touch targets. Category popups are at least 360 px wide
on desktop, bounded by the viewport; through the inclusive 700 px phone
boundary they use the visual viewport minus 16 px on each side.
The controller measures fixed controls and budgets three option rows (the whole
list if shorter); plain dropdowns retain their minimum opening space. It opens
below when that fits, otherwise on the larger side. The initial fitting rule
is shared with the language menu through `reusable_components/floating_panel_placement.js`;
see [language menu placement](Frontend_Coding_Conventions.md#language-menu-placement-and-interaction).
The option budget is sampled after the opening query renders and retained until
close. Only opening and viewport resize choose a side and clamp to the visual
viewport, including keyboard offsets. The portal retains fixed CSS positioning
so scroll containers and modal callers cannot clip it; captured scroll events
re-anchor it on the chosen side using its opening offset, without viewport
re-clamping. It therefore moves offscreen with its button. Filtering, translated
content growth and result updates cannot flip it. Resize fits it again.
Enter, Space and ArrowDown open from the heading and focus search without scrolling the page.
Focus changes and preserved updates reveal their target only inside the option list, keeping
fixed controls and the page stationary. Unmoved targets retain the option scroll position;
a fresh opening starts at the top. Repositioning on resize and scroll sets no scroll position,
so a person's own scrolling inside the popup is never undone. Native radio keys
retain their behavior. Tab exits to the page without a focus
trap; Escape and header-close return focus, while outside click and view
deactivation close without moving focus. Facet counts omit the candidate heading in ANY; in ALL they
count rows satisfying the current selections plus the candidate value, with other
headings applied in both modes. Listing freshness (`getDatasetListingSignature`) and search filter context
include modes, ordinary filters and order where applicable, and leave page
language out. Only the loaded-rows cache adds page language to the listing
signature, so a late page-language initialization cannot make a current response stale.
Search execution identity also includes sorting: a late saved sort starts a fresh listing instead of joining the obsolete request that its change cancels. Identical synchronized controls still share one execution. Obsolete AI streams are aborted. Hierarchy and server facet paging remain later slices.
Finnish/English selector copy is seeded in both language stores by
`20261015000005_seed_row_group_match_selector_language_keys.sql` for DB 9.12.0,
also registered in the public bootstrap. It replaces the old ANY/ALL wording
only when each stored text exactly equals its superseded seed text; other site
wording remains. Empty columns also retain authored normalized-only copy.
The card owns full-key catalogues for its selector and other panel text; a Go
test checks them with the real startup scan patterns. The former legend key has
no code reference; see its [retirement record](lang_key_lifecycle.md#retirement-record--2026-10-16-wo26).
Exact per-mode totals follow the mobile/desktop release (WL164), as described in
[Category match-mode counts](../future_documentation/Category_Match_Mode_Counts.md).
The Categories heading and heading-dropdown hints remain; the general guidance
paragraph was removed and its key is no longer used in code (see its
[language-key record](lang_key_lifecycle.md#retirement-record--2026-10-15-wo22)).
In the inline hero, sorting, filter/reset actions and Categories share one shaded
section, each on its own row. Selected chips and result counts follow outside it.
The section, its sort select, Filter results, Reset search and category heading buttons share the global `--search_tools_radius` soft radius in both themes and at every width; the dataset search field (`text_search.css`) uses the same token.
The selected-chip row matches the shaded section's outer width and left edge,
including on phones. In `morphing_filterbar_content.css`, the hero and listing
result controls consume the same responsive `--filterbar-hero-inline-space`
for their outer padding and share the inner column-width expression. The row
and section retain the same content-width cap and centring above 700 px; up to 700 px both drop the cap and inline margins in the same phone block. The section's own
padding stays inside its border box; aligning chips with the inset Categories
child would make their row too narrow. Comparing only the 550 px cap misses
narrow-screen differences between the two hosts. Chip wrapping and removal
targets stay unchanged.
The ordinary filter panel keeps text search visible under Filter results, with
Sort by on its own row and Clear beside the Filter results heading. It has no
Categories card, so it does not duplicate this section. Phone layouts reuse the
same inline-hero section. Site-authored translations are preserved; only the
exact superseded selector seed wording is replaced as described above.
The section preserves each control's existing sizing rules, rather than adding
a common touch-target minimum. Filter results keeps the 40 px minimum in
`filters_opener_and_closer.css`; Reset search keeps `.fw-btn`'s 44 px minimum
and its own line-height and narrow-screen wrapping rules in `filterbar.css`.
Category heading buttons keep the 44 px minimum in `row_group_facets.css`.
The filter panel, hero and top row use the same vertically centred sort label
and dropdown. In rows with Reset search, the button wraps below the selector
when space runs out. The shared dropdown keeps its read-only input for selection
and translation. Its wrapper owns the border and places the input and chevron
in separate grid columns so long values truncate before the arrow.

`E_search_filter/E19_shared_filter_section.spec.ts` compares these controls with
inert copies outside the section at both 375 px and desktop, in both themes and
languages. Copies use the same allocated width to preserve translated wrapping;
the reference is the unchanged component cascade, not the section's computed
minimum. The proof compares actual heights, padding, borders, font metrics and
size constraints, and checks each existing minimum width. Responsive row widths
continue to follow the available space inside the shared section.

### Sort by

The menu uses the column data type to identify dates and timestamps. Their
translated `{column}` templates put newest first above oldest first. The suffix
keeps its punctuation and remains visible when a long column name is shortened.
Text and number examples keep their existing order and spacing.

The closed field is a plain read-only input. A sort-only font aligns the
right arrow in both the field and the menu without changing other characters.
Ship `/frontend/fonts/` (including the font and OFL licence) alongside
`/frontend/dist/`. The compiled stylesheet references the font separately.
If the asset is missing, the browser uses the body font for the arrow.

Column headers keep the title and optional visibility checkbox together.
Accordion headers also have a disclosure chevron on the right edge. In both
accordion and always-open layouts, the first row inside the content holds the
available actions. Numeric and date ranges offer a full-width mode switch and
sorting. Range fields show From and To labels. Text filters offer sorting alone.
Sections without actions omit the row. Keyboard expansion keeps focus on
the disclosure so Tab reaches the checkbox and actions before the field.

Column inputs and selected-filter chips follow the
[column filter visibility contract](Frontend_Dataset_Appearance.md#column-filter-visibility):
hiding a reference source hides its generated name filter too. Saved hidden-name
selections are discarded and the remaining listing is reloaded; saved panel
layouts cannot expose them. Visible-source duplicate suppression is unchanged.

The column filter also supplies shared search, selected/excluded count,
empty-results and clear-action labels. Its extracted input builder retains raw
option payloads and updates labels and localized options in place on language
changes, preserving query, focus and include/exclude state. Missing shared copy
is seeded by `20261007000002_seed_multiselect_language_keys.sql`, also under
DB 9.10.1, for Finnish and English only. Existing dropdown callers keep their
input row, search-reset (also when an opening key reaches an already open list)
and oldest-selection replacement defaults; categories opt into preserved view
state and a blocking global selection limit. Every caller gets five shared
changes: Escape inside a list closes only the list and returns focus to its
field, so a surrounding form or modal stays open (it used to close the form
too); keys on an exclude action activate the action (Enter there used to toggle
the value); keyboard focus brings the option into view without scrolling the
page; positions follow the visual viewport, for example above an on-screen
keyboard; and include-only lists keep their two-column rows in the portalled list.

The additional `E_search_filter/E14_selected_category_refresh.spec.ts` checks centred wrapping, K282 target sizes, keyboard removal/clear (including a delayed removal build settling while Clear all is focused), one populated commit, and rapid changes with reversed response delivery. It uses the same native dataset fixture, Finnish/English and both explicit themes over the opposite OS preference. Set `FILTEREST_E2E_CATEGORY_LANGUAGES` to a comma-separated list to exercise other installed languages. Run mobile-card, tablet-card and desktop-card. `E_search_filter/E17_card_refresh_lifecycle.spec.ts` uses the same fixture and matrix for ordinary and searched replacements: intercepted read-only responses supply synthetic keyword rows, and a rejected real avatar build verifies connected mounting, observer cleanup, translated failure and recovery. It counts outgoing first-page requests and accepted swaps separately (card-host replacements remove previous cards; later-page additions are not swaps) for four category clicks, the rejected build and recovery (one request and one swap each), waits for action/reply completion and observer ticks, then removes routes with `unrouteAll({ behavior: 'ignoreErrors' })` after the counts. Its keyword widths use an adopted constructed stylesheet through CSSOM, keeping the constraints on replacement cards without CSP-refused inline style elements.

The opt-in browser proof `E_search_filter/E13_row_group_category_panel.spec.ts` reads an existing categorized dataset named by `FILTEREST_E2E_CATEGORY_DATASET`; it needs one heading with two returned values that have hits and a second heading.
The mode proof also needs a multi-valued heading with two values whose readable support differs, so ANY/ALL counts can visibly change.
It resolves the popup through the heading's ARIA reference and checks stable card/result geometry
and scrolling, counts, both focus-return paths, match
controls inside the popup, and state retained through refresh. It checks a selectable dimmed value when one is returned, and never edits classifications.
The selector proof checks Finnish/English accessible names, fixed tags in both
explicit themes over the opposite OS preference, keyboard help open/close,
native arrow keys, 44 px label/button targets and no horizontal popup overflow
at 320 px. Screenshots include the opened explanation.
The browser matrix covers 320, 375, 600, 601 px and desktop, short height, Finnish
and English, and application light/OS light, application dark/OS light, and
application light/OS dark. The placement unit tests separately prove the
inclusive 700 px phone boundary at 699/700/701 px.

## 3. Reusable Components: Vanilla Dropdown

`filterest/app/frontend/reusable_components/vanilla_dropdown/` contains a small dropdown component with search and clear functionality.

-   **JS**: `vanilla_dropdown_builder.js` creates the dropdown via `createVanillaDropdown`.
-   **CSS**: `vanilla_dropdown.css` defines styles. The list opens absolutely (`top: 100%`), floating over content.
-   **Icons**: Uses `chevron.svg` for the arrow icon (CSP prevents `data:` URLs).
-   **Usage**: Options are provided as `{ value, label }`. Events are handled via `onChange`.
