<!-- Frontend_Home_Page.md: explains the optional built-in Home page and its navigation, content and layout. -->
<!-- Connects Home navigation, availability, boxes, phone layout, texts and settings with their modules and APIs. -->
<!-- Exists to keep Home page guidance aligned with the product. -->
<!-- Part of the Frontend Guide; Frontend_Guide.md lists every focused frontend guide. -->

# Frontend Guide: Home Page

Part of the [Frontend Guide](Frontend_Guide.md); see also [phone Home search](Frontend_Home_Search.md).

## Optional Home page

The site-wide `separate_front_page` setting defaults to false, retaining the default-dataset start and root history. When enabled, `/` opens the hidden `front_page` custom view unless the [custom root page](Frontend_Home_Custom_Root_Page.md) is active; `/front_page` is never a view address. The SPA reads this setting and the optional Home-button site name from auth modes before loading datasets. Explicit dataset/article links and login/register entry flows retain their behavior.

## Related Home guides

Four focused guides hold the rest of Home's topics. Every section heading this guide formerly held keeps its anchor in this list, so an older link such as `Frontend_Home_Page.md#serif-story-text-style` still arrives here, next to a link to the section's new place.

- <a name="operator-provided-root-page-owner-decision-k378"></a>[Operator-provided root page (owner decision K378)](Frontend_Home_Custom_Root_Page.md#operator-provided-root-page-owner-decision-k378)
  - <a name="operator-steps-and-persistence"></a>[Operator steps and persistence](Frontend_Home_Custom_Root_Page.md#operator-steps-and-persistence)
  - <a name="static-file-security-and-browser-policy"></a>[Static-file security and browser policy](Frontend_Home_Custom_Root_Page.md#static-file-security-and-browser-policy)
- <a name="built-in-home-presentation"></a>[Built-in Home presentation](Frontend_Home_Presentation.md#built-in-home-presentation)
  - <a name="home-without-introductory-text"></a>[Home without introductory text](Frontend_Home_Presentation.md#home-without-introductory-text)
  - <a name="serif-story-text-style"></a>[Serif story text style](Frontend_Home_Presentation.md#serif-story-text-style)
  - [Home palette and presentation setting](Frontend_Home_Presentation.md#home-palette-and-presentation-setting)
  - [Background uploads](Frontend_Home_Presentation.md#background-uploads)
- [Article buttons](Frontend_Home_Article_Buttons.md#article-buttons)
- [Site icons](Frontend_Site_Icons_And_Shared_Link_Metadata.md#site-icons)
- <a name="shared-link-metadata"></a>[Shared-link metadata](Frontend_Site_Icons_And_Shared_Link_Metadata.md#shared-link-metadata)

## Home navigation and links

`front_page/front_page_navigation.js` opens Home through the navigation
pipeline, clears dataset selection only after navigation succeeds, writes the
root entry, then retitles it. Repeated clicks on current-session Home do nothing;
bootstrap passes `forceReload` to refresh the current session. The static
`navbarFrontPage` region is rendered by `initTabs`, in the reserved `front-page`
grid area, with a translated label or the configured site name.

The menu and top navigation share `front_page/front_page_link.js`: the same root address, house symbol,
language renderer and Home activation handler. `front_page_availability.js` owns the effective feature rule
(built-in Home enabled or a server-confirmed custom root). Login-only guests see neither link. The server
supplies a Home-button site name only when its switch is enabled; otherwise the `front_page` language key does.
Home's content read also loads its navigation dictionaries (at most 3 s): Home and dataset labels use the chosen language
from the first paint. The later page-translation pass shares that cache; unchanged labels keep their text nodes and geometry.

When Home is enabled, each dataset owns one top-navigation Home link. The toolbar controller moves that same
node to the first position in the hero's dataset tab row, with the tab surface and the larger native Home
size, whether the side menu is open or closed. Its house icon and translated/site-name label stay together;
only a tight row hides the visual label to retain room for the first dataset. Once that row scrolls away, Home
moves to the compact toolbar's end slot above 700 CSS pixels; on phones it moves right after the menu (start
slot), so visual and keyboard order is menu → Home → site identity → search → filter-toolbar button (keyboard
focus skips the decorative identity). Focus follows the original node. Home never participates in deciding
whether the toolbar is visible. The pre-WO37 rule remains `active && (phone || shouldShowSharedTopBar(...))`:
at widths up to 700 CSS pixels the active toolbar stays visible independently of the hero; above 700 it is
hidden while the inline hero is visible. This phone rule dates from 11 October 2026, before the Home button
was added. Home's own header puts its current-page link first in the tab row, before every dataset; the
trailing actions keep their order. Keyboard order is menu → Home → first dataset. Both rows share
`--top-nav-home-size` and `--top-nav-home-icon-size` from
[top_nav_home_button.css](../../frontend/core_components/front_page/top_nav_home_button.css). Phone Home keeps its current-page link in the side menu. Its scrolling
navigation contains the permitted dataset buttons and configured top-row article links.
At widths up to and including 1850 CSS pixels, selecting Home, a dataset or a tool in the side menu
closes the overlay. Choosing Home or a dataset on the toolbar also closes it. The visibility owner
remembers this choice separately from the docked menu. Using Back/Forward, changing the theme or
language, expanding a group and opening a link in a new tab all preserve the open menu.

The vertical side menu has one tab shape for all its dataset tabs (owner 2026-11-22). They are rounded only when every dataset with a visible side-menu tab shows no picture, a background or cover image, in the light or the dark theme, and has a current view that is not a table view (`table` Taulu, `normal` Lista, `transposed` Vertailu, and the legacy `list`); one dataset failing either makes every tab box-like. The current view is the view this page last drew the dataset in or the person chose in the view selector, else the view it would open in: its default, else the site's default, with rendering's Article permission fallback (`table_views/dataset_default_view.js` `predictDatasetOpeningView`). A Map, Tree or Chart default the rows cannot show falls back only when drawn, so such a dataset can change the shape once, at its first opening. The shape is the same in every theme and does not change with navigation, Home, the open view or a theme switch; it changes only when a menu dataset's view moves into or out of a table view. Each viewer's own visible tabs decide, so visitors, users and administrators can differ; a dataset without its own tab (for example in a project subfolder) and a catalogue entry the viewer may not open do not count. Home's own picture or video does not count, and the Home link (`front_page/navbar_front_page.js`) is always a rectangle. The overlay menu and narrow screens keep their button rows (`tab_presentation_builder.js`); the open view no longer shapes the tabs there.
`navigation/main_tabs/side_menu_tab_shape.js` alone decides. `GET /api/datasets` gives each dataset the viewer may open its `presentation_picture` settings (`system_table_tools/dataset_presentation_picture_reader.go`): whether the background and the cover are set with their media switch on, and the cover's effective opacity, wash and oval per theme from the appearance resolver get-results uses. It also gives each such dataset its own `default_view` (`{ name }`, null inherits the site's default). `datasetShowsPicture()` applies the shared picture predicate `showsPicture()` (`view_presentation_media_resolver.js`) to both themes. A picture that is set but hidden counts as a uniform background: the media switch, a theme's visibility switch (opacity 0), an oval whose zones all keep nothing, or a full wash. A cover whose strengths could not be read counts as shown. An oval whose kept zone lies outside the cover is not detected. The search hero takes its cover from the results' `dataset_presentation` (`table_views/dataset_view_printer.js`), as the background does, so a visitor without the administrator tree sees the cover the menu counts.
The decision is stored in the browser (`side_menu_tab_shape`) and written on `body[data-side-menu-tab-shape]`. Before a catalogue decides, the last decision stands; a first visit is box-like. A menu that is still rebuilding (`#navmenu[data-side-menu-rendered]`), a cleared or failed catalogue, `presentation_pictures_unavailable` and `default_views_unavailable` keep the decision. Rendering (`dataset_view_printer.js`) reports each view it draws, except an article opened from a row, and the view selector reports the person's choice (`noteDatasetViewShown`); raw writes to the per-tab view-choice store (`dataset_view_choice_saver.js`, sessionStorage, forgotten at page load apart from an address's `?view=`) do not decide, and a sign-in or sign-out forgets the drawn views. `initTabs` decides once its buttons are rendered and gives them the shape at once, without a morph; a tab a permission check reveals later joins the set, and an administrator's media or cover save refreshes the catalogue.
`main_tab_active_state.js` selects the vertical menu shape independently of the horizontal tab buttons.
At every width, the top-bar and hero tab buttons, including Home in the compact phone bar, keep the same rounded corners as a dataset page without media. Opaque surfaces, selected/hover colours and keyboard focus outlines remain.

## Home availability

`front_page_availability.js` keeps server-confirmed availability in tab memory;
a stale local-storage value cannot enable a link or route. Auth bootstrap clears
that authority, then accepts the fresh auth-modes response. The settings editor
saves through the existing API and refreshes auth modes. Confirmed policy emits
`HOME_AVAILABILITY_CHANGED_EVENT` with `detail.confirmed=true`; invalidation
uses false. Menu links, dataset toolbars (including cached views) and Home's own
control reconcile immediately. A confirmed disable also replaces visible Home
with the normal start view through the existing startup dataset resolver.
Cross-tab storage changes for `separate_front_page`, custom-root readiness or
the button label invalidate the receiving tab and re-read auth modes. Persisted
values are refresh hints only. Every availability-producing request reserves a
revision before it starts: authentication bootstrap (including the editor's
post-save refresh), storage refresh and the Home content request's 404 path.
One guard in the availability setter rejects older responses before changing
memory, persisted hints or events. Invalidation goes through that same setter.
Failed reads stay disabled; late enabled and disabled responses cannot override
newer policy. Missing or disabled server fields mean off.

A 404 JSON error with `error: "front page unavailable"` from `/api/front-page`
confirms Home is off. The shared request pipeline preserves its body as
`error.responseBody`, so recovery does not parse localized diagnostic copy. Recovery
removes the controls and opens the normal start view without a load-error box.
Rejecting an obsolete availability write does not abandon the current visit:
it still opens the start view when a newer policy refresh is pending or failed.
Only a newer response confirming Home enabled keeps the visit, which requests
fresh content after releasing the old request; a failed fresh load offers retry.
Other failures, including other 404s and the fifteen-second timeout, retain retry. A request stopped by a leave the browser then cancelled (Back, then Forward at once; `isLeavingNetworkAbort` counts 3 s from `beforeunload`) loads once more silently before that retry surface appears. The boot gives a bare `/` entry its history identity before DOMContentLoaded (`ensureRootEntryIdentity`; other entries, denied bookmarks included, stay as loaded), so Home's `writeHistoryEntry('/', …, { replace })` is a no-op on an unchanged all-primitive entry state (any object-holding state is still written) rather than a same-document navigation racing Back/Forward (G5).
A response from a departed visit cannot change current availability or navigation.

## Home content and boxes

`front_page/front_page_printer.js` keeps one `/api/front-page` request in flight
per visit, with cancellation, a render generation and a fifteen-second timeout/retry.
Deactivation empties the view and aborts its request. Navigation's cleanup hook
also removes the visit's listener and session subscription, so returning to a
retained Home container creates a complete new lifecycle. The shared session
generation also clears visible Home on sign-out,
expiry, sign-in and bootstrap before asynchronous work, independently of optional
login synchronization. Resume without a broadcast revalidates identity before
Home loads or reuses blocks; pending opens and responses require the same session
generation, and the response viewer must match the verified identity. The API
pipeline inspects the final response after CSRF recovery, so expiry on a retried
save invalidates Home even when the caller suppresses the sign-in redirect. Compact groups share
`table_views/compact_dataset_group.js` with cross-dataset search (three rows for
search; the server's row cap for Home). Search retains its existing navigation.
Home row links preselect their exact article without adding a dataset entry,
so one Back returns to Home. Both the box heading and Show all open the
card collection newest first (`__newest`). Boxes follow tab order in one centred
800px column at every width, above the theme-aware image or video background.

Beside Show all, each box has **Filter results** (the filter bar's own
`filterbar_filter_results` text): the same newest-first cards, arriving with the
filter bar and its filters section open. The link's address adds `open-filters=1`,
so a new tab or a copied link opens the filters too.
[`filters_arrival_request.js`](../../frontend/core_components/navigation/nav_engine/filters_arrival_request.js)
owns that request: it takes the marker off the address when the page loads, keeps it
out of dataset parameters and row filters, and lets it live only for the navigation
that carries it (60 s at most). The dataset's filter bar opens it through the
Filters shortcut's temporary reveal (`ensureOpenForArrival` in
`filters_opener_and_closer.js`) after section order, private section state and the
remembered panel state have settled, so the visitor's saved choices stay unchanged.
Show all, the box heading and Home search results are unchanged.

The `front_page_show_blocks` boolean defaults to **true even when absent**, retaining boxes. When false the
public facade resolves no datasets and returns `show_blocks:false, blocks:[]`;
the editor disables and greys its retained box list. The key is registered in
`system_config_checks`, so generic writes also refuse a non-boolean value.
Home has one inner scrolling surface (`.front-page-scroller`); the absolute
background and video remain siblings outside it and cover the viewport. Above
700 px the top row stays before the scroller. Its single-row height matches the menu control row at 70px, including the 2px bottom divider.
It is the other half of the menu row's top strip (#189). In the solid look it paints the menu row's
`var(--bg_color)`, so the picture no longer shows through it. While the bars are frosted it is the same glass as
the menu row, which shows the picture blurred
([bar surfaces](Frontend_Coding_Conventions.md#73-bar-surfaces-and-the-frosted-bars-experiment)).
The phone's own sticky bar stays 48px tall. The menu button and environment badge have flat surfaces. When the overlay menu slides closed,
its right-hand inset edge travels with it while the outer shadow fades.
Row caps stay in the shared compact renderer: 76px images follow [each dataset's card presentation](Card_Style_Presentation.md#card-image-presentation-and-compact-results), or keep search's letter fallback.
Boxes use `--fw-radius-lg` (10px); one-line titles, two-line excerpts, one stretched title link and 44px Show all stay unchanged. Show all and Filter results share one wrapping row, each 44px tall, in the same link ink; the global colour reset would otherwise give the Filter results icon and label the text colour.

## Top row and phone layout

`front_page_top_row_builder.js` owns the live dataset tabs, admin actions and
borrowed shell menu button. It returns that button and destroys the tab
subscription on teardown. Identity uses the resolved 128 px favicon at 32 CSS px
(the 16 px link remains the fallback). Dataset corner controls keep their own
ownership and focus lifecycle, including retained datasets on Back/Forward.

At `(width <= 700px)`, `front_page_phone_layout.js` is mounted by the printer
and owns the reversible projection. The scroller begins with the sticky
`.front-page-phone-topbar`: menu slot | centred icon and site name | empty
44 px `.front-page-phone-topbar__end` balance slot (`aria-hidden="true"`).
Home has no filter-bar control; the end slot contains no control. The name
stays visible at 18 px bold, with ellipsis for names wider than the centre track.
The menu keeps the shell's 12 px corner inset; safe-area top padding adds to it.
The translucent theme surface keeps its 1px bottom edge in all drawer states and blur, with a solid theme surface
when blur is unsupported. Its stacking level stays below drawers and modals.

The scrolling row follows the bar. Visible dataset buttons and configured top-row
article links share the fewest rows that fit their measured widths, preserving
reading and tab order. Row breaks balance unused space and keep the last two
destinations together when they fit. Changes to the controls, labels, fonts or
available width recalculate the breaks.
Each button starts at the width of its icon and name. Buttons on the same row
divide the remaining space equally and centre each icon and single-line label
together, giving longer names wider buttons. A button moves to
the next row when its full name needs more room. A name wider than the whole row
wraps within its full-width button so the entire label remains visible. Rows have equal outer
insets and touch targets at least 48 px high. Administrator actions, the story and dataset blocks follow.
The page uses dynamic viewport
height with the existing viewport-height fallback. A border-box ResizeObserver
publishes `--home-phone-bar-size` on the scroller, including safe-area changes;
the scrolled content's own scroll margin clears the bar (the bar has none, so
focusing its menu never scrolls Home) and the text stage subtracts that size
from its viewport minimum. Long text still grows the stage.

Crossing 700 ↔ 701 px moves the same nodes back to their original parents and
order; listeners, translated copy, tab subscription and accessibility attributes
survive. Every focused descendant is preserved; fitting a destination out of a
desktop row transfers focus to the visible menu. Above 700 px and on destroy,
the bar, measurement and observer disappear. Destroy also removes both listeners.
No Home scroll memory or root-fragment policy is added by this projection.

At every width the shared menu remains a fixed full-height drawer, with its
closer at the top-left. Only the collapsed menu shows Home's borrowed opener;
the inactive control and slot are hidden, inert and removed from the tab order.
On phone Home the centre and end tracks remain balanced while that slot is
hidden. While the phone drawer is open, Home's scroller is locked by
`.front-page-scroller--drawer-open`, retaining and restoring its scroll position
on close, breakpoint exit or teardown. Drawer wheel events are not forwarded to
Home; the drawer's lower region scrolls natively below its fixed controls row,
and its language panel stays portalled. Above 700 px wheel forwarding keeps its existing behavior.
Through 1850 px the drawer overlays content; above it the ordinary sidebar width
is reserved. Dataset layout, menu ownership and phone tab fitting are unchanged.
Logo and site-name clicks preserve the open menu. An ordinary outside click closes
the overlay through 1850 px. G14/E10 cover sole-control ownership, focus and corner parity on
scrolled phone Home; G13 measures 320/375/390/414/700 px and the 701 px boundary.
The non-phone CSS hash and desktop DOM test pin the original desktop contract.

G11's read-only response fixtures pin the catalogue size for destination geometry.
Its 12-dataset cases cover 320×568, 375×667 and 414×896 in both explicit themes
over the opposite OS theme. They check each menu control's viewport bounds and
pointer target after internal scrolling, the fixed close row above the scrolling
region, the portalled language panel, and closing from the drawer. Native Home checks retain menu
ownership and focus coverage without assuming that its destinations fit onscreen.

Home's fitting controller only measures and hides its own hero buttons; it
never moves the navbar's dataset tabs. Draggable navbar tabs navigate on click,
after the drag handler suppresses a drag's trailing click. Their initial mouse
press must not leave Home: deactivation returns the borrowed toggle and removes
Home's navbar offset, moving drag targets before a drop. Tabs without drag
permission retain their immediate mouse-down navigation.

## Home texts

Fixed language keys `site_front_page_title`, `site_front_page_slogan` and
`site_front_page_description` store three independent Finnish/English texts.
The title falls back to the site name (or Home); empty slogan/description are
hidden independently. The slogan appears first under the title at a larger size,
and the description appears last at normal size. Both support multiple lines:
blank lines separate plain-text paragraphs and single line breaks remain. Text
never flows into columns. Home settings uses the shared language-key editor,
with a single-line title and full-width slogan/description textareas, saving both
legacy language columns and served translations. Fixed `front_page_hero` sources
retain intentional empty keys through catalog cleanup. The description key and
three-field guidance are seeded by DB 9.11.0's migration, also used by bootstrap.
Saving settings sections refreshes visible Home without changing navigation/history.

## Home settings editor

Admin → Site settings → Home settings uses the `/api/admin/front-page` permission
through the custom-view registry. The editor searches accounts by display name,
keeps global settings/background drafts across scope changes, and asks before
discarding unsaved blocks. Native inputs and up/down buttons work by keyboard.
Scope writes include the loaded opaque revision; a conflict keeps the draft and
requires an explicit reload before retrying. Reset and Copy common refresh the
chosen user's inheritance and read-access warnings from the API. Settings,
scope lists and staged background files/focal points save separately through the
routed pipeline, with translated live feedback. The shared web-image picker
supplies a local File to the same background upload flow. The share image section
uploads or removes the picture shared links preview and shows its 1200×630 crop
([Share image](Frontend_Site_Icons_And_Shared_Link_Metadata.md#share-image)). Deactivation releases
previews and requests and empties the management form so returning fetches fresh
settings. Both explicit themes use shared tokens; phones use one column and
controls have 44 px targets.

## Home browser specs

Home layout specs G11/G12/G13 use `helpers/home-policy-fixture.ts` for response-only
policy/content and never save server settings. G11 opens the explicit SPA Home
address so an operator's custom root cannot intercept its initial document.
Real-writing Home specs T16/T17/T18 and the deliberate-timeout proof T22 share
`helpers/home-settings.ts` and its cross-process Home writer lock in `os.tmpdir()`.
The lock is exclusive per server origin, derived from the first Home GET's
response URL. That discovery response is discarded; restoration values are read
fresh only after acquisition. The atomic lock directory contains an exclusively
created owner file with PID, start time and test label. A live competing writer
fails immediately before reading a snapshot or sending any write/restore:
`Another real-writing Home spec (pid N, "<label>") is running against <origin>; run real-writing Home specs with one worker (lock: <path>)`.
Nested/repeated snapshots in the same worker share refcounted ownership. The
body's restore retains the hook's reference: T16/T17 release in the shared
afterEach's `finally`, T18 after its complete afterAll cleanup, and T22 after its
independent afterAll verification/recovery and context disposal. Snapshot failure
and unarmed body cleanup also release in `finally`, including restore/readback
failures. Release checks owner PID and identity and never deletes a foreign lock.
The snapshot covers the four switches, presentation (including
absence), article buttons and every hero text part/field (Finnish, English,
usage explanation and language-key identity) before mutation. The Home save trims
hero text, refuses NUL or over 2000 characters and limits its body to 32 KiB, so a
stored hero it could not store back exactly makes the snapshot fail before any
write. Body cleanup stays
in place. T16/T17/T22 also arm one shared `afterEach` timeout backstop immediately
after their snapshot; T18 uses the same runner in its existing worker `afterAll`,
before closing its administrator context. The backstop restores hero texts,
unconditionally re-saves an originally present presentation with the latest
revision, then restores and reads back all six settings plus the hero texts.
Equal presentation updates still advance the revision, so stale presentation
saves conflict. Other writes happen only on a difference; every cleanup step
runs even after another fails, and aggregated failures fail the spec.
The owner's Serif story (schema-3) presentation survives T16's temporary default-style pin unchanged on the pass, body-failure and timeout paths; `helpers/home-settings.test.ts` proves all three and T22 proves the timeout path natively when the development Home has a non-default text style.
Absent presentation is removed through supported application CRUD; absent article
configuration uses the API's equivalent empty list because deletion is protected.
The shared afterEach has a separate 60-second cleanup budget. T22 has a 20-second
body budget, verifies completed button-label switch/hero/presentation changes,
then sets `expectedStatus = 'timedOut'` immediately before hanging with no request
in flight. The expected timeout passes without stopping the worker or skipping
the next serial test. T22's second test is the proof: it checks the actual timeout,
the same worker, no additional cleanup errors and every value against the
independent original snapshot. Earlier failures/timeouts keep the default
expectation and fail; ignoring the assignment also fails. Playwright 1.60 sources
under `node_modules/playwright/` establish this: `types/test.d.ts:2498`,
`lib/worker/workerProcessEntry.js:2554-2556,3073,3085-3086`, and
`lib/runner/index.js:585-594,5293-5297,5430-5449`. T22's `afterAll` only verifies
and recovers differences before disposing its context, with a 60-second budget;
verification, restoration and disposal failures are aggregated and fail the spec.
Real-writing Home specs must run with one worker (and one project for isolated
proofs); the nightly runs them in a separate one-worker pass. With two workers,
some of these specs intentionally fail fast and turn the run red to protect Home.
T21 and G11/G12/G13 stay lock-free because they only replace responses/read Home.
Different server origins are independent. A dead PID's lock is reclaimed with
one atomic retry. SIGKILL leaves a lock until a later run detects its dead PID;
PID reuse by an unrelated live process can retain a stale lock. The diagnostic
names its path for manual removal.

A body request still in flight when the backstop runs may commit afterwards.
Each supervisor job compares the owner's Home switches, layout `json_value`,
article buttons and hero texts before and after its browser run; a difference
stops publication.
An owner editing Home during a run is overwritten by restoration, as before.
Non-Home values (T17's account theme/owned dataset and T18's `login_to_browse`/theme
rows) retain their existing cleanup. A worker crash or killed process runs no hooks.

`G12_top_nav_home_button.spec.ts` intercepts Home, auth-mode and settings responses;
settings saves exercise the real client path without sending writes to the server.
It checks both menu states at 1920, 1440 and 1000 px in both explicit themes over
the opposite OS preference, first-item geometry, focus during scroll handoffs,
menu memory, cached cross-tab disable, root fallback and unavailable/error responses.
Its existing six dataset presentations remain covered at 1440, 1000 and 375 px.
`G13_phone_topbar_measurements.spec.ts` measures 390×844, 412×915 and 430×932 in
portrait and landscape, Home on/off and both menu states, before/after scrolling.
Run both specs serially against a native target serving the intended checkout.
`WO37_PROBE_PHASE=before` on `a9b4520c^` and `after` on the fix selects screenshot
and JSON filenames under the configured test-results directory. Use a separate
Playwright `--output` subdirectory there for each phase to retain both sets. Baseline skips
assertions about the newly added Home control, while checking historical visibility.
Browser contexts discard all intercepted policy and local UI preferences at teardown;
no owner settings or test datasets require restoration.
