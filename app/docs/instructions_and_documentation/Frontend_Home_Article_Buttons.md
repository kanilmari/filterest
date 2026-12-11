<!-- Frontend_Home_Article_Buttons.md: explains the article buttons Home can show below its text or in its top row, and on every page. -->
<!-- Connects the article-button setting, its administrator API, Home rendering and the Home settings section. -->
<!-- Exists to keep Home page guidance aligned with the product. -->
<!-- Part of the Frontend Guide; Frontend_Guide.md lists every focused frontend guide. -->

# Frontend Guide: Home Article Buttons

Part of the [Frontend Guide](Frontend_Guide.md); the Home page itself is described in [Home page](Frontend_Home_Page.md).

## Article buttons

Home's server response also supplies `article_buttons: [{href,label}]` and
`article_buttons_placement` (`below_text`, `top_row` or `top_row_all_pages`), independently of boxes.
The optional `system_config.front_page_article_buttons` JSON setting (value type 5)
stores `{schema_version:1,placement,items:[{table_uid,row_id,enabled,view?}]}`. No row
means an empty list with `below_text` and version `none`; its first POST creates the key. At most ten unique targets are accepted.
An absent `view` means **Use default**. An explicit `article_view` or `image_first_page_view` pins the button to Article or Page. Other stored values are rejected. The editor and picker resolve an inherited presentation from the managed dataset and site settings, using the administrator's permitted data projection. Selecting **Use default** removes the stored `view` key.
Each request needs that presentation's view grant and the dataset's get-results read grant. A view grant follows its catalogue scope: Page's entry is
tableless, so a global grant counts, and the get-results grant keeps the dataset boundary. Title delegates request the chosen
`view_key` with the viewer's session, row policies and SELECT projection.
The first usable header supplies the localized label; permission recovery never
supplies a missing Home view/read grant. Denied, deleted and unlabelled targets
leave no element. Explicit links use `/<preferred-name>/<id>?view=<chosen-view>`.
For an inherited button the server returns the row path alone. The browser checks the target's permitted presentations and applies the visitor's per-tab choice or the managed defaults. A restricted visitor sees the button only when the resulting presentation is permitted. Article links keep
their native behavior. An ordinary Page-button click borrows IFAV's opener/history
so X/Esc and Back return Home, and Forward reopens the same row. Modified clicks open the native link in a new tab.
Boxes finish under their existing three-second elapsed budget before article
configuration or resolution starts. Articles get a separate three-second elapsed
budget and a child deadline for setting and registry reads. Canonical delegates
retain the caller's transaction context; late results and remaining targets are omitted.
Slow denied or unlabelled targets cannot change box contents or `partial`.

## Administrator API and placement

The independent administrator API at `/api/admin/front-page/article-buttons`
uses Home settings’ administrator security profile. GET returns configuration,
its opaque `version`, `unavailable_items` (index, table_uid, row_id, reason) and
`configuration_error`. POST accepts `{article_buttons,version}`, checks every
target through the saving administrator’s chosen presentation (including
disabled items); Page needs the Page grant in its catalogue scope (global), `/api/get-results` and the Page delegate. Stale writes return 409;
invalid or unreadable targets return 400. An unavailable saved target stays in
private configuration for explicit repair/removal. Generic settings writers
refuse this key, including deletion (clear the list with a versioned save).
The final generic DELETE also excludes this key and rolls back a partial delete;
this protects a first save even when deletion's preflight saw an absent setting.
Route startup supplies and reconciles its tableless permission,
and the existing administrator permission seed grants it. Home renders only these viewer-filtered links, in payload order, using the
payload label as the accessible name. Empty lists have no wrapper. The stored
placement selects either links immediately below the description inside the
text block, or links after the dataset tabs, before administrator actions when present.
Above 700 px the latter sit at the far right as pills with transparent backgrounds,
2 px theme-text borders, rounded ends, bold labels and generous horizontal padding.
On wider screens, Home centres tabs, pills and actions vertically through its
page-scoped row rule, which outranks the shared dataset hero's top alignment.
Opposing theme-background halos around text and both border edges preserve their
contrast over images, video and either Home wash without adding a top strip.
Below-text links retain their shared primary-button appearance. At
700 px and below, below-text links use 27 px inline padding and a 54 px minimum
height. Their group follows the hero's phone alignment, inheriting desktop
start/centre/end (justify maps to start). Top-row links use the phone dataset
navigation’s wrapping layout and button surface, with a decorative article icon.
A language change cancels an obsolete Home read and
refetches the complete payload; session changes use the existing visit guards.
Labels never trigger another public title request.

## Every page: `top_row_all_pages`

The third placement shows the same buttons on every page, also on a site without
a separate Home page (`separate_front_page` off). Home itself uses its own top row
for it, exactly like `top_row`.

- **Read.** `GET /api/site-article-buttons?lang=<language>` returns only
  `{article_buttons:[{href,label}]}` (`site_article_buttons_read.go`). It uses Home's
  `LoginOnlyProfile`, so guests read it where the site may be browsed without signing in,
  and the same resolver with the same grants, row policies, title language and three-second
  budget. The placement is decided from the same single setting read before any target work:
  for `below_text`, `top_row` or an invalid setting the list is empty and nothing is resolved.
- **Browser state.** `navigation/site_article_buttons/site_article_buttons_store.js` holds one
  list per language and session. Each menu rebuild (sign-in, sign-out) reads again when the
  viewer may browse; a visitor who must sign in reads nothing. A session change other than a
  focus change clears the buttons at once; a resumed or restored page verifies the viewer
  first and reads again. A `<html lang>` change reads the new language. An administrator's
  successful save refreshes the list beside Home.
- **Dataset top bar.** `site_article_buttons_top_row.js` mounts Home's link builder
  (`createFrontPageArticleButtons`) between the dataset tabs and the administrator actions of
  the hero row, so the buttons appear where the tabs do: in the shared bar's hero mode above
  700 px. The tabs keep priority: `hero_dataset_tabs.js` publishes their full width as
  `--hero-dataset-tabs-natural`, the bar caps the tabs' column at it, and the buttons take only
  what remains. They use Home's top-row pill on one line, and the shared fitting rule hides whole
  trailing pills that do not fit. Centred tabs stop short of the first visible pill.
- **Side menu.** `navbar_site_article_links.js` lists the same links in `#navbarSiteArticles`,
  between the dataset tabs and the article index link, at every width. It is their route on
  phones, in the bar's content and article modes, and for pills the bar could not fit.
- **Rollback.** An application older than this placement refuses the saved setting as
  invalid: its Home shows no article buttons until an administrator saves a list it knows.

## Article buttons settings section

Home settings has an independent Article buttons section: placement (below the text, in the top row, or in the top row on every page), presentation, readable
grouped dataset catalogue (including authorised `system_about`), searchable
single-row picker, current-label preview, Add, enable/disable, keyboard reorder
and Remove. A site without a separate Home page reaches the same section through Admin → Site settings → Home settings. The picker reuses the shared single-selection dropdown and
`get-results` chosen Article/Page projection, with the returned `resultsPerLoad` page size
and `row_count`; it never uses a cell editor's write callback. Preview reads
honour article header order, multilingual values, language-key roles and owner
visibility. Changing datasets clears the search field and calls the shared
dropdown's opt-in `cancelPendingSearch()` to cancel queued searches and invalidate
option installation from searches already running. The picker's request guards
also ignore obsolete responses, aborts and failures, keeping the current dataset's
options and status even when old and new requests settle without a promise drain
between them. Empty searches still load the current dataset.
Language refresh updates the popup heading, its dialog name and action labels
together with the search labels. Only identities, enabled flags and optional `view` enter the versioned save.
Unavailable administrator targets remain visible as warnings with Remove;
they must be removed before saving. A stale save keeps the draft, shows the
existing Home conflict message and requires explicit Reload. The section
participates in the settings view's dirty/cleanup lifecycle and supplies keyed
Finnish, English, Chinese and Cantonese fallback copy without a migration.

## Article buttons browser spec

`T17_home_article_buttons.spec.ts` creates its own dataset row and restores the
article configuration through the dedicated API before removing that dataset.
It refuses invalid configuration and unavailable targets before mutations:
the protected API cannot resave an unreadable target. If the setting was absent,
the spec establishes and restores a behaviourally equivalent empty-list baseline,
records that exception and verifies both viewers' omission of buttons. The API
cannot restore absence; a target with an existing valid setting is required
when verification must preserve the setting's existence exactly.
It pins and exactly restores the account theme, including an absent preference,
and restores the Home switches. At 1280 px it checks that top-row pills follow
the last visible tab and reach the row's content edge, allowing only the
administrator actions and their gap after them. It also checks transparent pill
styling and text/border contrast against the protective theme halos in both
account themes, over the opposite OS preference. The native coordinator runs it serially.
