<!-- Frontend_Results_Cards_And_Articles.md: explains how results reach views, cards and articles. -->
<!-- Connects search results, per-tab view state and article media with their frontend modules. -->
<!-- Exists to keep result-view and article guidance aligned with the product. -->
<!-- Part of the Frontend Guide; Frontend_Guide.md lists every focused frontend guide. -->

# Frontend Guide: Results, Cards and Articles

Part of the [Frontend Guide](Frontend_Guide.md). Section numbers continue those of the former single-file guide, so older references to them stay valid.

## 1. Showing Results in Different Views

Row support for listings and streamed/blocking search is owned by the server ([row_response_support.go](../../backend/core_components/dynamic_table_tools/dtt_1_row_crud/dtt_1_row_read/row_response_support.go)): `view_key=card|article_view|product_card|image_first_page_view` requires picture support, `view_key=map` requires permitted geometry. Article aliases are normalized. Legacy `include_card_support=1` / `include_map_support=1` add support; zero never disables a projection's requirements. Missing/other views request no rich support unless flagged. Picture and geometry support is intersected with the caller's readable columns before projection or enrichment, including Home's card delegate. A denied optional support read preserves authorized rows and omits that value; parent picture values are never retried through the owner connection. Support leaves presented columns unchanged and cached gallery pictures remain authorized even without enrichment.

Browser row callers send only the explicit projection (`view_key`), never support flags; legacy flags remain a server API compatibility contract. Refresh and deep-linked row previews send their current normalized view. Listing reloads and later pages retain the committed list's projection when available, otherwise use the current view. Main intelligent-search streams send their request's view; other datasets' matches use `card`, the fields their short preview shows; permission-editor reads and translation repair explicitly use `table`, preserving their existing fields without requesting rich support. Expanded articles and Image First Article View history restoration independently request `article_view`; Page requests `image_first_page_view`. Home summaries continue to delegate with `card`; Home article button titles use an authorized Article or Page projection. A retained navigation list is not authorized article content: transferring it preserves its projection, rows and raw offset, while opening a selected article still fetches that row independently.

### Overview
The text search box follows the readable-dataset catalogue (`can_read_rows`), the same `/api/get-results` Read path that admits the row view, including signed-out visitors; guest UI-route lists do not decide it. The existing `/api/get-intelligent-results` route permission enables only the separate AI stage with its location control, suggestions and AI count; without it, searches (including restored URLs) call only ordinary text listings and never request AI, vector or embedding work. The other datasets' matches are ordinary text search for every viewer, AI right or not: up to three rows per readable main-tab dataset from `/api/get-results`, admitted by that dataset's own read right ([dataset_text_match_reader.js](../../frontend/core_components/filterbar/text_search/dataset_text_match_reader.js)). These frontend checks control presentation; the server's route grants authorize row access. New datasets with `grant_guests_read` grant the six ordinary read routes only; AI grants require an explicit administrator choice. The signed-in `grant_users_read` bundle and existing grants are unchanged. The dataset editor recognizes the six ordinary guest grants as full read, even with extra AI grants. For both guests and signed-in users, holding at least one AI read route and no ordinary read routes shows a mixed checkbox with the translated “AI search only” label; every other nonempty incomplete bundle shows a mixed checkbox with “Partial reading right”. Explicitly checking adds only missing bundle routes (six for guests, eight for users); unchecking removes every held route among the eight, including both guest AI routes. Saving without touching a group's checkbox preserves all its stored grants in every state.
Withdrawal sends each held row's stored schema and dataset identity, including multiple schema values for the same route, and the editor re-reads permissions before accepting the saved state.

1.  **Search**: The user submits a search query. `do_intelligent_search()` reloads the dataset's ordinary `/api/get-results` listing with the `search` parameter; its count, filters, sorting and offset pages remain part of that listing.
2.  **Backend**: The supplemental `/api/get-intelligent-results` stream supplies AI suggestions after the listing. Its text candidates use the same identifier rule, and the AI group excludes every row the text listing matches. The request carries the reader's interface language as `lang`: the AI stage searches every stored embedding, general and per language, and only ranks a match in that language slightly ahead.
3.  **Notices**: An empty text listing shows `text_search_no_results`. If the AI stage returns suggestions, a `see_also` notice appears.
4.  **Rendering**: `filterest/app/frontend/core_components/table_views/dataset_view_printer.js` renders the data using the selected view module.
5.  **Filters**: The global search term appears as an `.active-filter-item` above the results.

How a full first-page response resolves category selections, and the category panel shown before the results, are described in [Category panel and dropdowns](Frontend_Category_Panel_And_Dropdowns.md).

### Integer identifier searches

Under any sort, a whole integer term such as `843`, `#843` or ` 843 ` puts row
843 first when the dataset has a single-column
`id` primary key of type smallint, integer or bigint. That row matches even when
its indexed text contains no digits. Every other text match keeps its existing
order under the active sort, whether picked, saved or default, including newest
or images first. With no sort (`sort_column` absent), other matches keep their
relevance and identifier order. Identifier priority is applied before paging,
so the row appears only once, on the first page when visible under the current
permissions and filters; counts still include the same matching rows.

The term may contain ASCII digits, one optional sign (`+` or `-`), and one
optional leading `#` before the sign. Outer whitespace and leading zeros are
accepted; inner whitespace, a bare `#`, repeated markers, mixed text such as
`843a`, and numbers outside the signed 64-bit range do not enable identifier
matching. The optional marker is removed from text matching for eligible ID
searches; the digits, including leading zeros, are retained. Other keys and
non-integer terms retain ordinary text matching.

The rule lives in
[text_search_condition.go](../../backend/core_components/dynamic_table_tools/search_vectors/text_search_condition.go).
It widens only the text condition, inside the same authorized, filtered query;
row access rules, mandatory visibility flags, RLS, row groups and dataset
visibility still apply. Counting uses that same condition, and SQL orders
before LIMIT/OFFSET, so the identifier is counted once and later pages neither
repeat it nor lose another match. Assisted text search and the merged blocking
answer use this same rule; semantic similarity itself is unchanged.

### Record titles

Every result card (including its compact article rail summary), product tile,
article, Image First Article View label and experimental card uses
[`record_title_resolver.js`](../../frontend/core_components/table_views/record_title_resolver.js).
Its precedence is:

1. All usable, visible configured `header` fields, preserving their layout order.
   The first usable heading supplies the summary name and avatar initial.
2. Exact `display_name`, `name`, `title`, then `key`, trying every candidate.
3. The dataset's natural relation label (`fk_display_column`), delivered in the
   existing `table_meta` response only when its column is in this request's
   authorized visible projection.
4. The first safe short single-line text value in stable column order
   (`co_number`, then response order).
5. Localized `Record {id}` when the visible authorized ID is available, otherwise
   localized `Record` (`record_title_with_id` / `record_title_without_id`).

Inference never changes roles or fetches another record. Only fields already in
this authorized presentation are eligible. Every heading excludes hidden,
restricted or server-only fields, secret-like names, binary/vector and other
unsafe types, and arbitrary JSON. Configured headers keep the existing field
formatter for numbers, dates, booleans and text, including long and multiline
values; each view retains its own truncation. Description roles, text-only types,
the single-line/160-character limit and JSON-looking text rejection apply only to
inference. Inferred titles also exclude body-like field names. The card and
article use just the inferred value as the heading. Field labels stay with their
configured presentation, including the Details section. Unconfigured display
fields returned with an article appear in its body when they have a value.

Configured and inferred record headings take their size and heading level from the view.
Stored HTML heading and paragraph wrappers contribute their words, with a space
between blocks. Full headings retain supported inline emphasis and links. The
compact rail, search result links, tooltips and browser tab use the visible
words, and so do row addresses: a heading stored as `<h1>…</h1>` gives the
address its words, never "h1". Article editing uses the original source. The
server redirects an older address that still carries markup words, so earlier
links and bookmarks arrive (`resolveArticleDocument`).

A relation field needs its already-authorized generated display alias; a missing
alias never triggers a privileged value lookup or exposes its numeric foreign
key as a name. On a cache miss the query builder reads all actual alias targets'
schema facts in one lookup, never per row. Each response copies their column
names (`foreign_display_column`) and type, multilingual and delivery metadata
(`foreign_display_metadata`) without changing the schema cache or caching
request authorization. That cache keeps one entry per database pool, because the
catalogue shows a role only the columns and links it may see: a viewer's column
metadata never depends on who read the dataset before. A visitor therefore gets
`foreign_display_column`, the mark of a link column, but not the linked dataset's
name (`foreign_table`), and the article prints no row for such a link when it is
empty and has no card role. A target must have metadata, be delivered to clients,
not hidden everywhere, have a safe text type or declared multilingual data, and
not have a secret-like name. Missing target metadata fails closed for titles.
The relation field's ordinary display elsewhere keeps its existing behavior.
Listing pages (including text search), vector search, each intelligent-search
stage and the independent article fetch all deliver these facts. An AI-only
stage copies them after its own joins load, even when the earlier text stage
was empty. Incoming and outgoing related rows use their authorized nested join
set and the same batched schema lookup and response-copy builder; they do not
depend on a listing having warmed the join cache. No extra row values are read.
Mounted cards retain this metadata for language refresh, and loaded-row and
search caches preserve it with their rows. Language refresh localizes eligible
aliases using the requested language without rewriting shared metadata; an
unproven alias, including an older cached shape, keeps the safe fallback.
After a column/settings save commits, schema invalidation clears the join cache
globally: target facts are stored under referencing datasets, not their targets.
Generic metadata CRUD and CSV saves use the same reader invalidation through
their mutation-completion hook. A generation check rejects older in-flight cache
stores; rollback and failed commit leave the cache intact.

Multilingual titles use requested locale → base locale → English → first string
translation. An explicitly empty selected translation stays empty and advances
to the next candidate. JSON columns require multilingual metadata and a language
map. `+lang_key` values use the interface dictionary; ordinary keys such as
`registration_enabled` remain data. Headings and avatar initials use the same
resolved string. Article ownership hiding follows only the server-proven owner
mark. Administrator role choices remain editable in Card visibility.

### Inline editing during live refresh

The SSE subscriber holds dataset changes while an `editCell` editor is setting
up, editing, saving, or retaining a retryable draft. Its lifetime guard also
rejects answers and detached builds started before the editor opened. Closing
the last editor runs one fresh listing rebuild, reconnecting endless scrolling;
there is no timeout. Only this live-refresh route restores the selected cell,
by row identity and column captured immediately before replacement, without
taking focus from another control. A selected row beyond the new first page
is left unselected; refresh still starts from offset zero.

`inline_editor_state.js` owns that lifetime through DOM observation, including
early returns and removal. View owners must call `discardInlineEditors` before
hiding or removing an editor's subtree: disposal, full and searched listing
swaps, component redraws and navigation do so before a browser can emit blur.
Removal drops the draft and never confirms it. Session/rights invalidation drops
both editors and pending live refreshes; page hiding and unload events leave
them alone. Explicit sort, filter and delayed chat-plan rebuilds keep their
existing replacement policy.
Without an editor, notifications keep the ordinary 180 ms debounce even while
an older listing is pending. Identical pending searches share their existing
request; a joining live refresh adds its editor guard to the shared commit.
A yielded search clears its pending promise so closing the editor can reload it.
For multilingual edits with a held change, explicit column metadata also covers
initially empty cells. Re-read the row with the editor's opening view projection
before merging the edited language. With no hold, or an initially empty cell
still empty at re-read, its existing save payload is unchanged. A failed read,
including a successful response missing the field, keeps the draft for retry;
Escape cancels it and releases the live refresh. Persistent read failures can
therefore prevent confirmation until the underlying problem clears.

### View Types

All three article presentations (ordinary, Image First and page-sized Image First)
render the primary row title as one `h1`. Content `h1` elements render as `h2`
with `data-demoted-from="h1"`, retaining their visual size; authored `h2`–`h6`
levels stay unchanged. Additional configured title fields keep their existing look.

Only a rich-text content field's first non-empty block, after leading empty
`p`/`div` placeholders, can be omitted, and only when it is `h1`–`h6` and
exactly matches a shown title in the same known language. Related titles use
their label's resolved language, including fallbacks; unknown languages retain
the heading. Saves refresh that language before comparison, and both editors
share the article's title resolver and viewer ownership context. Comparison decodes HTML
entities, strips inner tags, applies Unicode NFC and locale-aware lowercase,
then collapses whitespace and trims. Punctuation and near matches remain
significant; later headings are retained. Removal affects built DOM only.
Stored text, editor values and card previews keep their existing behavior.
Both existing ordinary-article editors show a polite, live, non-blocking hint
when content begins with the title. IFAV and page-sized IFAV remain read-only;
their rows use the ordinary article editor. The hint's Finnish/English copy
uses the local translation fallback catalogue pending a versioned seed batch.

The selector's product-owned names come from `dataset_view_registry.js`.
Startup synchronizes the Finnish, English and Chinese texts for Cards, Article,
Table, List, Compare and More, and for the More options Ticket, Product card,
Calendar, Map, Settings, Cloud management and Tree. These keys deliberately
replace older installation wording such as "View calendar"; other language keys
are untouched. `dataset_view_registry.test.js` checks every startup seed against
the registry to prevent drift. Chart keeps its separate fallback-only `view_chart`
key for the rename reason described below.

In development, the **Locked layout / Free layout (beta)** selector appears in
Cards and Article, including legacy Article addresses. Locked layout selects
the standard card renderer; Free layout selects the experimental renderer for
the result cards, also used by Article's result navigation. The per-dataset choice
lives in this browser's localStorage. The persistent view selector updates it on
view switches and history restoration, and closes/removes its menu on leaving
these views. The existing development-only availability check also disables the
experimental renderer in production. Calendar and the other renderers do not
read this choice and do not show the control.

-   **Card View**: Presents each record as a card. Suitable for rich media. Implemented in `filterest/app/frontend/core_components/table_views/card_view/card_view_printer.js`.
-   **Table View**: Displays results in rows and columns. Good for comparing fields. Implemented in `filterest/app/frontend/core_components/table_views/table_view/table_structure_builder.js`.
-   **Tree View**: Organizes results hierarchically. Helps explore nested relationships. For ordinary datasets it uses row-level `id` + `parent_*` data; for the database catalog datasets (`system_table_folders`, `system_db_tables`) it reuses `/api/tree_data` so folders include their table leaves. Implemented in `filterest/app/frontend/core_components/table_views/tree_view/tree_view_printer.js`.
-   **Chart / Kaavio** (`price_chart`): A general time-series chart, including tracking numeric `id` growth. The selector offers it only when delivered column metadata includes at least one scalar date, time (with or without timezone), or timestamp (with or without timezone), and one scalar integer or numeric column. Text dates, arrays, intervals and unrecognized types do not qualify; row count and group permissions do not decide fit. Chart access is staged per group through the table-independent permission `ui.view.price_chart` at `/ui/view/price_chart`. Startup reconciliation creates the route and the administrator safety net grants it to the administrators group. Other groups, including users and guests, need an explicit grant before Chart appears in the selector or opens through an address. A dataset or site Chart default does not bypass this grant; a denied Chart falls back to an ordinary reading view. Existing non-administrator groups without this grant lose Chart until an administrator enables it. An unsuitable chart address opens a permitted fallback view with a translated explanation and view choices.
    Only readers with the Chart grant see the fit explanation. When the fallback needs its own listing projection, the refresh carries the original Chart request as temporary render context so the second build retains the explanation. The chosen view and settled address describe the fallback; this context is not saved and ends with that refresh.
    Axis pickers sit below the hero, including on fitting empty tables. X choices are usable time columns; Y choices are numeric columns, including `id`. Inference prefers a typed time alias, then the first temporal column; a typed price-like alias, then the first other numeric column, then numeric `id`. `chart_x` and `chart_y` name physical columns in the shareable address; each invalid or unavailable value falls back independently. Address choices override administrator defaults, which override inference. These parameters stay in page memory, alongside the view, and never become row filters or another tab's settings. Back/Forward preserves them.
    Administrators save the dataset default through the existing site field-set save API and its administrator, dataset-read and delivered-field checks. The chart's site assignment in `system_view_field_set_assignments` points to the shared `price_chart_axes` collection in `system_column_field_sets`; saving writes ordered members `[x, y]`, but reading selects the eligible temporal and numeric members by type because the API removes inaccessible fields and compacts the list. If one member is missing, only that axis falls back to inference. Chart reads the site collection explicitly, rather than treating personal/group field visibility as axes. Saving leaves group assignments and other collections intact. The registered `system_table_views` key remains `price_chart`, so old addresses keep working; Chart now has its own permission identity for group staging. No migration is needed: startup reconciles the route and existing ordered field sets already hold this configuration; the new `view_chart` language key supplies Kaavio / Chart / 图表 / 圖表 through local fallbacks without an installation's old price-label translations masking the rename. Rendering and fit live in `price_chart_view/`; `C_card_view/C15_chart_axes.spec.ts` is the card-project browser proof.
-   **Other Views**: Register view keys, labels, container suffixes, selector groups, and UI permission routes in `filterest/app/frontend/core_components/table_views/dataset_view_registry.js`; keep concrete renderer imports and row-commit policies together in `filterest/app/frontend/core_components/table_views/dataset_view_renderer.js`. The dataset view printer assembles the page around that dispatch. Listing reloads and pages use `commitDatasetViewRows` through the scroll loader's `appendDataToView` delegate: replacement clears old rows even when empty; append retains the loaded prefix, and empty append is inert. The boundary guards the chosen view and exact connected host across asynchronous work. Missing or abandoned surfaces cannot advance offsets or retained rows. Table bodies and normal/transposed/ticket components use their existing set/append paths; card/article replacements build off screen and swap once, retaining controls and disposing abandoned resources (WL103). Row trees retain expansion/search/focus across row and language rebuilds: initial opening applies only to new branches, retained descendants keep their own expansion under collapsed parents, and clearing search restores the pre-search expansion plus new branches' opening defaults. Expansion and folder counts finish inside the awaited tree commit, before an accepted reload reconnects scrolling or a final page stops it; only the selection notification is deferred. Calendar retains mode/date and language sources, chart append retains zoom, and settings append retains edited inputs and their save owner. Catalog trees/cloud operations use independent endpoints. Product cards own their committed raw rows: replacement builds once and swaps the cards (including an empty result); append adds only unseen string-normalized row IDs with their pictures while retaining existing card nodes. Language refresh uses that current row list, including later pages, and the same guarded root refuses abandoned commits. Map retains current initial output until WL162 batch 5. Pagination owns string-ID deduplication, raw server-row offsets and remembered projections in `dataset_loaded_rows.js`; retained article navigation keeps its original projection and articles fetch their own permitted content. The outer `.scrollable_content` host owns scrolling (`styles/base.css`); fresh dataset/view surfaces reset both axes synchronously after the populated swap has mounted category controls and restored the scrolling hero in `dataset_view_printer.js`, before paging starts. Its `data-view` marker changes only on commit. Restored control focus uses `preventScroll`. Repeated toolbar visibility updates keep the first dismissal deadline, so its collapsed border cannot disappear later and shift a category popup after a phone page is resized. Same-view refreshes, category replacements and page appends keep the viewport; mounted dataset tabs and classic article/history returns retain their existing snapshots. `Q_scroll/Q2_offset_reset.spec.ts` checks the visible destination, new surfaces and retained article returns on every card project; its article proof dismisses with browser Back on phones at widths ≤700 px and the visible close control on tablet/desktop, then checks Forward/Back for the retained position and the same mounted card node; `G_navigation/G7_dataset_scroll_retention.spec.ts` checks retained tabs and logical anchors.

List and comparison views use the same `TableComponent` selection and copy
menu. Mouse users select a range and right-click a selected cell. Touch users
hold a data cell to select it and open that menu; holding an already selected
cell preserves its range. Movement, touch cancellation and component disposal
cancel pending holds. `table_component_touch_copy_controller.js` owns the
gesture and joins the existing component teardown; menu labels, clipboard
payloads, themes and viewport clamping keep their shared implementations. The
controller records the native Touch identifier separately from the pointer id
and cancels only that completed hold's `touchend` in a non-passive listener.
This stops compatibility mouse presses and clicks at their source, including
clicks that would hit the menu after it moves into the page body. Other releases
remain uncancelled. As a fallback, suppression after release requires the held
touch's pointer identity or an explicit
browser touch-origin marker, matching position and a short release window;
each compatibility event is consumed once. Completion, expiry, a new press or
disposal retires that state, so keyboard requests, mouse right-clicks and later
taps can use the same cell again.

### Phone article layout

At viewport widths of 700 px and below (the shared toolbar's phone boundary),
ordinary articles have no inline frame border or corner radius and no outer
wrapper padding. Their title and image use 10 px spacing and side gutters.
IFAV and Page retain their existing panels, margins and corners.

The shared article details styles place each key above its value in ordinary
articles, IFAV and Page. Labels take their natural height, wrap without ellipsis
and stretch across the detail; values can wrap anywhere. Page's former 480 px
details override is removed; its separate 480 px panel-width rule remains.

Ordinary inline media and IFAV share 44 × 44 px record-switch buttons with
hidden thumbnail slots and zero navigation padding. Existing accessible names,
keyboard order and markup remain in use. Revealed disabled image arrows,
including thumbnail-carousel arrows, use 0.28 opacity at every width through one
shared revealed alpha; enabled arrows remain fully visible. Hidden modal arrows
and the article's shared idle hiding retain zero opacity. The existing touch visibility rule
still reveals IFAV controls, including at idle, and respects the disabled alpha.
The compact layout overrides use viewport media queries; widths above 700 px
retain their existing geometry, including narrow desktop panes and touch tablets.
The shared idle and disabled-arrow contract is described in [Image-first article](Image_First_Article.md).

### Where a Dataset's View State Lives
Each browser tab keeps its own view and open row, so one tab never changes or erases another's (owner decision K143, 3.10.2026):
-   **This tab only** (`sessionStorage`): the view a dataset shows, read and written only through `filterest/app/frontend/core_components/state_stores/dataset_view_choice_saver.js`, and the row the article or card view holds open, the `articleView` and `cardView` parts of `getUnifiedTableState`/`setUnifiedTableState` in `filterest/app/frontend/core_components/state_stores/table_state_store.js`. The view in a dataset's cached address parameters stays in the page's memory (`query_params.js`).
-   **A browser that refuses session storage** keeps that view and open row in the page's memory instead (`filterest/app/frontend/core_components/state_stores/tab_session_storage.js`), so a deep link still opens its article and a chosen view still reaches the redraw. Sign-out forgets this memory together with the cached address parameters (`clearClientAuthArtifacts` in `logout_shell_reset.js`).
-   **Every tab** (`localStorage`): sorting, filters and paging, through the same table state store, until sign-out or the end of the session ([Browser storage](Frontend_Browser_Storage.md), K114).
-   The readable dataset catalogue (`GET /api/datasets`) returns `table_uid`, `dataset_name`, `names` and `preferred_name` alongside existing navigation metadata. `dataset_access_registry.js` owns the page-memory snapshot and private name/uid indexes; `resolveDataset({name})` / `resolveDataset({uid})` distinguish `found`, `unknown` and `not_ready`. Bootstrap primes it for guests and signed-in users before deep links and URL query parameters are interpreted. Alias saves and returning to a live page force a catalogue refresh; empty successful lists replace old names, failed refreshes preserve both accepted names and ordered tabs while remaining retryable, and identity/permission resets reject earlier responses. Back/Forward waits for hydration and restores the entry still current at that point. Request ordering and accepted-snapshot validity are separate. `dataset_aliases.js` retains only compatibility delegates: it performs no independent fetch, prefix inference or built-in name fallback. Its retained refresh helper returns the former immutable `{rawToPublic, publicToRaw}` maps, derived only from the accepted readable catalogue. The global `/api/dataset-aliases` route is retired; the administrator editor uses its separate administrator-only management endpoint. Saved catalogue tab order is filtered through readable identities, preserves supported static tabs explicitly and renumbers positions without gaps. This catalogue never grants backend request authority; raw API target normalization and retained old names are later naming slices. A fresh page shows the view and row its address names, otherwise the dataset's default: page load forgets the earlier visit's views and open rows in its own tab only (`table_loader_handler.js`). Reloading an open article's own address keeps its related tab and scroll position. A duplicated browser tab copies the session storage, so on the same row's address it keeps that position too; this is intended, and afterwards each tab's changes stay its own.
-   The catalogue uses the enabled row-read capability and the same explicitly enabled development administrator recovery mode as row requests. Administrator membership alone grants no normal catalogue access. Runtime consistency registration supplies the same enabled dataset-specific administrator grants as ordinary creation, inside the registration transaction. Every name published in a readable pool, including an active secondary alias, resolves to that same dataset for server document requests.
-   Server name pools and alias ownership use the stable dataset uid and retain the schema, so equal physical table names cannot mix aliases. Ownership is checked across all schemas before the catalogue and document routes select supported public-schema identities. Canonical links and sitemap entries use the accepted pool's preferred name too; a rejected primary alias cannot reappear in a generated address. Failed naming reads keep raw names and do not fall back to the legacy editor registry.
-   Namespace persistence belongs to migration `20261009000078`: every registry/alias write takes one PostgreSQL advisory transaction lock and advances an internal revision witness, so even a stale repeatable-read transaction refuses rather than claiming a name twice. Create and both rename APIs, primary alias save/clear, and dataset deletion acquire it before target reads or row locks. PostgreSQL statement/row triggers guard bypassing writes too. Dataset lookup first preserves exact canonical ownership, including legacy names differing only in case; non-exact lookup uses the same ASCII case fold as enforcement and refuses ambiguous owners. Pools compute `canonical_name_exact_only` across the global registry before permission filtering, so a readable subset cannot reinstate an ambiguous folded name. The browser keeps separate exact-canonical and folded indexes; unreadable exact names never fall through to a different owner. The administrator alias editor reports `disabled_aliases` with stable translated `reason_key` values; ordinary catalogues select only active aliases. Audit rows survive primary replacement and clear. Saving a normalized alias reactivates only an exact stored spelling; an invalid uppercase or space-padded audit row stays untouched while the normalized row is inserted. Text, dropdown/input placeholders and audit reasons use the existing language-renderer refresh without resetting alias or dropdown-search drafts. The editor preloads its stored interface-language dictionary through the shared translation request cache and passes that language to `getTranslationForKey`; a public-menu fallback to English cannot override existing Chinese/Cantonese or other site translations. Missing or blank dictionary values fall back to English, then the editor's authored copy if neither dictionary has text. Namespace refusals use `error_lang_key=dataset_namespace_conflict` (409), `dataset_namespace_invalid` (400), or `dataset_namespace_retry` (409 for a stale snapshot); the editor keeps the unsaved input and accepted preview after refusal. Former-name retention remains slice 5.

## 4. Asset / Media Surfaces

Shared asset-linking is now visible in multiple frontend surfaces, not only the admin capability view.

### Current End-User Surfaces
-   **Article View**: Existing rows can use `row_article_image_gallery.js` and `row_article_attachment_list.js` for image upload/delete/set-primary plus attachment upload/open/download/delete. PDF attachments should preview inline inside the existing article view rather than spawning a second modal on top. The article view's modules use the `row_article_` file prefix; its CSS classes still carry internal `big_card` identifiers.
-   **Add-Row Modal**: `gt_1_1_row_create/row_relation_builder.js` now understands shared `file_upload.profiles` metadata and renders separate profile-aware file inputs for shared `<parent>_assets` relations.

### Current Rules
-   Prefer the canonical shared `_assets` child relation when it is resolved; do not silently fall back to writing into legacy `_images` tables from new UI surfaces.
-   `_assets` uploads must send canonical asset metadata for each child row: `asset_kind`, `original_name`, `mime_type`, and `size_bytes`.
-   Empty shared-asset placeholder rows must not be submitted from the add-row modal. Only sections with an actual selected file should become child inserts.
-   Add-row shared attachment inputs should preserve all selected files until submit, render a visible selected-file tray, and expand one attachment selection into one child insert per file instead of keeping only a single attachment.
-   Article-view media actions should respect dataset permissions explicitly. The image gallery should hide upload/delete affordances when `/api/add-row-multipart` or `/api/delete-rows` is not allowed for the resolved child dataset.
-   Article-view attachment UX should keep upload discoverable even when the row has zero attachments: a visible dropzone/chooser hint is preferred over invisible section-level drag-and-drop alone.
-   PDF preview in the article-view attachment section should stay inline within the same article view. Reusing the global modal builder from inside attachment actions would replace the already-open article view and is therefore the wrong pattern here.
-   Previewable PDF attachments should also show a lightweight first-page thumbnail tile in the attachment row itself. Clicking the tile should reuse the same inline preview panel instead of introducing a separate modal or navigation path.
-   Big-card shared-asset attachment rows may offer inline metadata editing (`title`, `description`) when the resolved child dataset allows `/api/update-row`. Keep the original uploaded filename visible as secondary metadata even after the friendlier title changes.
-   Big-card shared-asset image rows may offer the same inline metadata editing (`title`, `description`) for the currently selected image when the resolved child dataset allows `/api/update-row`. Save those edits through one batched request instead of one field request per keystroke.
-   Attachment refreshes should be sorted deterministically (`sort_order`, then `created`, then `id`, then display name) so edit/delete flows do not become brittle around row-index assumptions.
-   Big-card image delete affordances should stay lightweight in the thumbnail itself: a small top-right `x`, a subtle primary-image toggle, and a right-click context menu for the same actions.
-   Big-card media sections should refresh through one shared `fetchDynamicChildren` -> resolver pass after asset mutations or parent-field saves. This keeps image and attachment surfaces aligned on the same shared relation metadata instead of each surface guessing separately.
-   Attachment detail surfaces should prefer attachment-linking status + `relation_kind` metadata when resolving the shared child dataset. Do not treat `_assets` suffix checks as canonical runtime truth.
-   When attachment linking status is available, prefer both `relation_kind` and `foreign_key_column` from the backend before inventing a shared child stub locally for the attachment list.
-   The article's image gallery is the one the related-rows response names (`gallery_relation`), and its main picture is the response's `card_picture`; the browser never chooses a gallery of its own. A response that names no gallery means the row has none this viewer may see, and the row's own image fields stand in only when no response arrived ([Asset_Linking_Architecture.md §4](Asset_Linking_Architecture.md#4-the-card-picture-rule)).
-   `fetchDynamicChildren` child rows may now expose `relation_kind` such as `shared_asset`, `image_asset`, or `related_rows`. Treat that backend hint as the source of truth for generic related-row/media resolution.
-   Custom-named child datasets with explicit media metadata are valid. Do not assume that real media relations must literally end with `_assets` or `_images`.
-   Generic related-row UI must not surface media relations as ordinary child tabs. Filter `relation_kind=shared_asset|image_asset` out before rendering related tabs or child-tab-config candidate lists.


### Private row AI conversation

The related-tab bar lets a signed-in reader with the existing AI query and
row read grants explicitly open a separate conversation on a supported row.
It is private to that account, not a shared row comment or the filter bar's
dataset conversation. The tab sends only the question and recent private
messages to the configured answerer, not any row fields, row identifiers, or a
dataset query. The UI explains this before sending and holds no transcript in
browser storage. The server keeps the latest twelve question–answer pairs.

The server gives registered ordinary public tables with a single numeric
`id` key a private row-lifetime token on demand. A saved row conversation
requires the same token and revision, so neither a delayed response nor
another tab can write to a replacement row. Row deletion removes the private
conversations for all viewers in the same transaction. An explicit change
to the row's key retires its old token too. A dataset dropped through the
application removes its row anchors by registry identity. Existing dataset
conversations and the separate backup and retention policies are unchanged.
Direct operator TRUNCATE is not a supported row deletion path.

### Page-sized article

A row-specific `/<preferred-name>/<id>?view=image_first_page_view` address, a
Home article button pinned to that view, or an ordinary row opening that resolves
to Page opens the shared `openImageFirstView` with that view key. For ordinary
rows the browser checks the person's choice for the target dataset in this tab,
then the dataset override and the site default.
See [Row presentation choice](Image_First_Article.md#choosing-a-presentation-in-the-view-picker).
The Page permission route is `/ui/view/image_first_page_view`; denial uses IFAV's existing
notice. Cold load, reload and new tabs read the Page projection afresh. Shared
history retains origin and row: Back closes, Forward reopens, and X/Esc returns
to the origin (a standalone bookmark without an origin uses IFAV's card fallback).

Page puts one contained image inside the text column, at most
`min(40dvh, 360px)` high. Missing/failed images leave no box or placeholder. At
700 px and below its shared details put keys above values; theme tokens supply text and background and
shared modal transitions retain reduced-motion handling. Ordinary IFAV still
uses its full-height stage and its original Article projection on restoration.

### Card links

A card's first title, its description and keyword "Show more" links and its
footer "Show more" are real links (`<a href>`) to the row's article at its
readable address, `/{public dataset name}/{id}-{words}`
(`rowArticleLinkAddress` in `default_row_affordance.js`). Search engines follow
them and a person can open the article in a new tab or copy its link; an
ordinary click still opens the article in place, and Ctrl, Cmd, Shift or Alt
is left to the browser (`asksBrowserToOpenElsewhere`).

- **Words.** The words are the article title's visible words, markup removed,
  not the card title's: the two
  can come from different fields, because each surface hides its own. The
  server accepts them without a redirect (`resolveArticleDocument`). Known
  limit: the card builds the words from the fields the card list delivered; when
  the article's title comes from a field the card list does not deliver (for
  example one hidden on small cards), the words are the card title's and the
  server redirects the link once, permanently, to the article's own words.
- **Query.** The address carries no list filters or view. It names a
  presentation (`?view=`) only when the reader chose one in this tab; a
  dataset's or the site's default opens from the plain address
  ([Image_First_Article.md](Image_First_Article.md), "Plain row address").
  A page opened with an explicit language keeps it (`?lang=`).
- **Kept current.** `live_link_address.js` rewrites registered links when the
  dataset catalogue changes (an alias renamed) and when a person is about to
  use one. The menu's dataset links and the dataset tabs above lists use the
  same helper. Without a catalogue a link keeps the address it has, and a new
  link waits without one until the catalogue arrives, so an internal dataset
  name never reaches an address; an ordinary click still opens it in place.
- **Exceptions.** A title whose own text holds a link or another control stays a
  `div` (a link inside a link is invalid); that inner link keeps its own
  destination. A reader who cannot open the row gets no link. Later titles of
  the same card stay clickable blocks, so a card does not repeat one link. The
  card photo stays a button: it opens the image-first article from that photo.
- **Look.** `a.card_header` has no underline; the footer link takes the global
  button rule through `.button-like-link` (`styles/form.css`), so the footer
  looks as it did as a button.
- **Proof.** C35 reads a signed-out visitor's card list: link addresses, the
  server's 200 without redirect, Ctrl+click in a new tab, an in-place click in
  the same document and `?lang=`.

### Card details

A click, or Enter, on a card's details (the fields with the details role, such
as Sources, Created and an AI note; `.card_details_kv`, every card style) opens
the row in the Page-sized image-first article (cifav) at every width, with its
Details block open and brought into view (`bindCardDetailsActivation` in
`card_element_builder.js`), so a value the card cuts short can be read whole.
The title, description and Show more keep the row's ordinary opening.

- **Rights.** Page needs its own right, and a reader who has it opens Page from
  the details even where the title cannot open the row. A reader without it
  gets what the title opens; Details start open there too when that is an
  image-first view, while the classic Article keeps its stored defaults. A
  reader who may open neither gets the usual explanation. A link inside a detail keeps its own
  destination, and a drag that selects text opens nothing.
- **One opening only.** Details are held open for that opening
  (`openBlocks`, `holdDisclosureOpen`): nothing is saved, neither the dataset's
  defaults nor the tab's remembered choice, and the reader's own toggle ends the
  hold. A language redraw keeps it; Back, Forward and reload reopen the article
  with the ordinary defaults. The view's own sheet scrolls just far enough to
  show the whole block once the view and any picture above it have appeared
  (at most 2 s). A reader who scrolls at any point from the opening on (wheel,
  touch, keys or the scroll position) is left where they are, and a redraw
  meanwhile is followed to its new Details.

### Card list edges and Show more

Both result-card image sizes use square detail lists with no inline borders and
1px block edges in `--border_color` only when stacked: viewport ≤ 1550px or
`card-list` container ≤ 1060px. Wide cards retain their original frame. In modern
cards, the description and details share the outer `card_modern_info_panel`;
nested details keep their existing separators without duplicating the outer edges.
Expanded-card details use these edges only at the tablet/phone boundary (≤ 1200px),
retain their 2px row separators, and keep their original outer appearance above it.
These layout rules live beside the photo-frame boundaries in `mobile_friendliness.css`.
Card Show more controls stay unconditional in `card_field_label_placement.css` and
use `--search_tools_radius`, the category heading radius,
in both themes and at every width. C28 proves both image sizes, both card styles
and expanded detail lists (including 1200/1201px and wide 1600/1920px) using
disposable datasets; it never saves site settings.
