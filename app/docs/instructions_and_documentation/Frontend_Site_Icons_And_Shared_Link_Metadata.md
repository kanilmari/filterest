<!-- Frontend_Site_Icons_And_Shared_Link_Metadata.md: explains the site icons and the metadata that link previews and search engines read. -->
<!-- Connects the favicon resolver, document heads, robots.txt, the sitemap and the plain article pages with Home's texts. -->
<!-- Exists to keep Home page guidance aligned with the product. -->
<!-- Part of the Frontend Guide; Frontend_Guide.md lists every focused frontend guide. -->

# Frontend Guide: Site Icons and Shared-Link Metadata

Part of the [Frontend Guide](Frontend_Guide.md); the Home page itself is described in [Home page](Frontend_Home_Page.md).

## Site icons

Every maintained 16 px icon has exact 8× normal and two-colour dark variants.
Run `go run app/server_tools/site_favicon_variants/main.go` offline from the root;
refresh `server_tools/licenses/asset_provenance.json`. The pure helper ignores
zero-alpha RGB and preserves alpha. Two opaque bases must each outnumber any
mixture and cover ≥75% of opaque pixels; bases within two 8-bit steps are ambiguous.
Visible mixtures fit `(1−t)A+tB` within one 8-bit step/channel (257 at 16-bit); dark is `tA+(1−t)B`.
Mixtures touch both opaque bases in their eight-neighbourhood; wider ramps fall back.
Unclear gradients, third/single colours and ambiguous art are rejected; stale dark
files are removed. Pixel tests cover generated and shipped files.
Safe regular siblings supply `data-home-dark-href` on the shell's 128 px icon link
(Vite too); missing/unsafe dark files fall back to the normal 128/16 px icon.
Home alone observes body theme classes and swaps its img live even inside the phone bar;
it falls back once on error and disconnects on teardown. No invert, filter, inline
handler or OS media selection. Light pixels, dataset identities, 16 px names and social previews stay unchanged.
Only `*-128-dark-v1.png` static siblings use `image/png`, `public, no-cache` and
content ETags for GET/HEAD/304; same-date byte replacements return fresh content.

The browser fallback `/favicon.ico` serves the **exact resolved PNG bytes** with
`image/png`, using the same selection as the shell's 16 px head link. Resolution
chooses an existing safe configured PNG basename first, then available site-name
initials (multiple initials before the first letter), then the generated Filterest
F. Unknown, removed, unsafe and non-regular configured files use that same fallback.
GET/HEAD stay public during maintenance and required sign-in. Both icon addresses
share the public frontend rate-limit exemption for repeated loads from one IP.
`Cache-Control: public, no-cache` and content ETags return 304 for unchanged bytes
and fresh content for changed selections/replacements even with matching dates.
The compatibility address `/favicon4S.png` serves the same current site icon.
Shell, login/OTP and first-run documents keep their existing 16/128 px icon links
and add the optional home-screen links described below.
Maintenance links `/favicon.ico`; standalone registration, recovery and rate-limit
HTML without icon links use that fallback, as do non-HTML responses (Markdown API
catalogs, JSON, text, XML, images, PDFs and errors) and custom roots without links.
Browser tab/cache behavior still needs native browser verification. Social previews
use the site's share image when one is set, otherwise its normal resolved 128 px
icon, as described below.

### Home-screen icons

A maintained icon may also have hand-drawn siblings of its 16 px source:
`-32.png` and `-48.png` for sharp tabs on dense screens, `-180.png` for the iPhone
home screen (`apple-touch-icon`), and `-192.png`, `-512.png`, `-192-maskable.png`
and `-512-maskable.png` for the Android home screen through the web app manifest.
`frontend_assets/site_favicon.go` offers each one only when a safe regular sibling
exists, and the shell, login/OTP and first-run heads then add its link. An icon
without siblings keeps exactly its earlier head, and no page links a manifest. The
Vite dev preview leaves these optional links out.

`/manifest.webmanifest` (`router/site_manifest_handler.go`) holds the site name,
`scope` `/`, `display: browser` and the existing manifest icons, resolved like
`/favicon.ico` on every request. It names no `start_url`, so the added icon opens
the page it was added from, as it did without a manifest. `display: browser` keeps
an Android home-screen shortcut opening in the browser; installing the site as an
app stays a separate choice in Chrome. Safari on iOS 26 ignores it and opens every home-screen site as a web app unless the person
switches "Open as Web App" off when adding it. The manifest is public, because a
browser fetches it without the visitor's cookies, carries no `Set-Cookie` even when
debug request logging clears an invalid session cookie, revalidates by content ETag,
stays available during backup browsing standby, and answers 404 with `no-store` for
an icon without manifest sizes. Maintenance mode does not exempt it; the maintenance
page links only `/favicon.ico`.

The siblings are drawn offline, never enlarged at request time: exact 2×, 3×, 12× and
32× enlargements, a 180 px grid of 11–12 px cells, and maskable plates whose letter
stays inside the launcher's safe zone (a circle of 40 % of the size).
`site_favicon_home_screen_test.go` checks the committed files against their source;
record each in `server_tools/licenses/asset_provenance.json`. Kotirobotti's K is the
first icon with them.

## Shared-link metadata

The generic application document (Home, administrator pages and sign-in entry shells without an authorized dataset) describes the site using the public Home keys
in [Home texts](Frontend_Home_Page.md#home-texts): in Default, slogan first, then description, then the site name. Serif story and No text below title (`none`) use the cleaned description, then the site name,
never the accent. Whole-line emphasis markers are stripped from description metadata in all styles. Both slogans and description fallbacks collapse whitespace to
one line and limit the excerpt to 200 Unicode characters, including an ellipsis when shortened. It ends at a word boundary when one is available; a single overlong
word is cut at a safe character boundary. Generic metadata uses the shell's enabled request language negotiation, including its configured default.

`router/seo_meta_builder.go` shares the translation map already read for shell
recovery. The existing presentation reader adds one settings read on generic
shells to select the preset; a missing row means Default without an error.
No Home dataset or row authorization is bypassed. The Open Graph and Twitter image is chosen as
described in [Share image](#share-image). Open Graph includes the site name as image
alternative text in every language. All copy remains plain strings escaped by Go's
`html/template`.

### Share image

The share image (K68, owner 2026-12-07) is the picture a shared link previews.
Each page head takes the first of:

1. a row address's own first picture ([Row addresses](#row-addresses));
2. on a dataset's pages, that dataset's share image;
3. the site's share image, the same in every language;
4. the absolute URL of the same resolved `Favicon128Path` as the document's
   128 px icon link, with the same configured-file, initials and default
   fallback, exactly as before the share image existed.

An administrator sets the share image in Home settings (`/api/admin/front-page/share-image`,
`system_table_tools/site_share_image.go`); the section stays usable with Home off,
because every page head uses it. The upload takes one PNG or JPEG under 10 MiB of
at least 600×315 px; WebP is refused because several preview services ignore it.
The server crops it around its centre to exactly 1200×630 px
(`dtt_1_row_create.CreateImageCoverVariant`), the 1.91:1 frame preview services
recommend, so the editor's preview shows exactly what is shared. The original is
stored under `site_media/share/original/` and the crop under
`site_media/share/1200x630/`, both through the shared presentation media saver; the
settings row `site_share_image` is written only by that API, and replaced files are
removed after commit. `/storage/` serves the configured crop to anyone, also on a
site that requires signing in, because preview services fetch without a session,
with `Cache-Control: public, no-cache`; the original and every other file there
answer 404.

A dataset's own share image is set in the dataset header settings (`share_image` and
`remove_share_image` of `/api/dataset-header-config/save`) with the same file rules and
crop, stored in `system_dataset_media` with the role `share` (database 9.13.13,
migration `20261207006800_allow_dataset_share_image.sql`). Only its crop is served, to a
reader of the dataset, so a dataset visitors cannot read shares nothing outside.

With a share image the head states `og:image:width` 1200, `og:image:height` 630
and `twitter:card` `summary_large_image`. The icon keeps `summary` and states 128×128
only for its 128 px variant; a missing variant keeps the resolver's original icon
without invented dimensions. An article's own picture keeps `summary` and states no
dimensions, as before. A share image setting that is missing, unreadable or points
outside its folder leaves the icon in place, and Home settings reports a malformed
one (`share_image_error`).

Authorized dataset documents retain their own language resolver and description
order: `search_slogan_<dataset>`, the accepted dataset UID's description, then
its title (or site name if no title exists). Every document's language comes
from the site's language registry (`lang.ResolvePageLanguage`: an explicit
enabled `?lang=`, then the browser's weighted preferences, then the site
default).

### Row addresses

A row address (`/{dataset}/{id}-{words}`) on a site that allows public browsing
carries the article's own head (WL175): its title first in the browser tab, a
plain-text excerpt of its first description field, its first picture as
`og:image` (without one, the [share image](#share-image) or icon), `og:type` `article` and a canonical address
([Language addresses](#language-addresses)). All of it is read only
as the signed-out visitor, through the canonical row reader
(`system_table_tools.ReadPublicArticle`), never with the requester's own rights
(the WL140 lesson). The words an address is expected to carry are the title's in
the address language (`?lang=`, otherwise the site default); missing or unknown
words answer a permanent redirect to them, whatever the browser's language, while
the words of the title in any other enabled
language are accepted as they are, because the application writes the reader's
own language into the address. A row the visitor may not read answers 404 to a
visitor and the ordinary page with `noindex` to a signed-in person. So does any
other address under a public dataset that is not its list (`/{dataset}`, with or
without a trailing slash) or a row address, such as `/{dataset}/abc` or
`/{dataset}/12-words/more`: it reads no row and never becomes a self-canonical
copy of the list for search engines. If the read
fails or runs out of time, the page keeps the dataset head. Sign-in-only sites
never read a row for a page.

### Robots and sitemap

`/robots.txt` is generated by `router.robotsHandler`: on an indexable site it
allows everything except `/admin/` and `/api/`, re-allows exactly the data
requests a visitor's page needs to draw itself (`robotsRenderingReads`, kept in
step by `G22_robots_rendering_reads.spec.ts`) and names the sitemap by its
absolute address. Every `/api/` response carries `X-Robots-Tag: noindex`, and the
sign-in, registration, first-run and administration pages `noindex, nofollow`
(`middlewares/search_indexing_header.go`). `/sitemap.xml` lists Home, the
datasets of the visitor's main menu (picture stores excluded) and every article
the visitor may read there (`router/public_sitemap.go`), at the addresses their
pages declare canonical ([Language addresses](#language-addresses)); it is not cached and
answers 503 when the settings or the catalogue cannot be read. When the indexing
settings themselves cannot be read, robots.txt, the sitemap and every page keep
search engines out. Standalone `/login` has no preview tags; a custom project's
page owns its metadata separately.

### RSS feed

`/rss.xml` (`router/public_feed.go`) is an RSS 2.0 feed of the 40 newest
articles in the visitor's menu, read as the signed-out visitor like the sitemap.
The site's information pages (About: the site, contact, cookies, the privacy
notice) are left out of it (owner decision K73); they keep their pages, their
place in the sitemap and, where their rows are dated, a feed of their own.
`/rss-all.xml` is the same feed with the information pages included (K109),
built by the same code with the same languages, caching and refusals; its
`?dataset=` leads to that dataset's one feed under `/rss.xml`, and page heads
keep naming `/rss.xml`.
`?dataset=` names one dataset and `?lang=` a published language; without it the
feed is in the site's default language, and neither cookies nor the browser's
language change it. An item carries the title, the article's canonical address,
a plain-text summary of at most 500 characters and the publication date. The
date is the row's creation instant: a `created` or `created_at` column of type
`timestamptz` that the visitor sees on the article and that the dataset's
newest-first order uses. A dataset without it has no feed, and no date is
guessed; hiding that field from articles therefore also takes the dataset out of
the feed. Rows without the date, dated in the future or without a title in the
feed's language are left out, and a dataset's 200 newest rows are looked through
at most. An item's identity (`guid`) does not depend on its title or on the
dataset's name, so renaming repeats nothing.

The feed exists exactly where search engines are let in; elsewhere it answers
404, and 503 when the settings, languages, catalogue or any dataset cannot be
read. Nothing is stored: every request reads with today's rights, an unchanged
feed is answered with 304 by its `ETag`, and four feeds are read at a time. A
withdrawn article is gone from the next answer, but a feed reader keeps what it
has already fetched. Page heads name the feed in the page's language
(`rel="alternate"`), and the plain article pages link to it at the bottom, to
the dataset's own feed when its rows are dated.

### Language addresses

Language addresses (D3, K44): every language the site publishes (enabled and
offered in the public language selector) has its own address, `?lang=xx`, and for
an article that language's title words, when the site publishes at least two. A
site with one published language has one address per page, the unqualified one.

A page is canonical at the version it shows. The unqualified address keeps the
visitor's negotiated language and works as before, but its `rel="canonical"` names
the version of the language it just showed; a language without a version falls back
to the site default's, an article without one first to the language its title fell
back to. `x-default` is the default language's version. Heads list the versions as
`hreflang` alternates and `og:locale:alternate`, the sitemap lists each version with
`xhtml:link` alternates, and the RSS feed and the plain article lists link to the
same addresses, so search engines receive one kind of hint. `og:url` stays the
address in the language the opener asked for.

An article's versions are the published languages whose page shows a title really
written in them (`PublicArticle.TitleVersions`), whichever language the row was read
in: the title's language map has a text under that language's key (however the key's
letters and separator are written, as the application reads it), or a language-key
title has copy in it. Address words are no evidence, because
they also exist for a title shown in another language. One version gives one
address without alternates; a title in no published language, such as a plain text,
is canonical at its unqualified address.

`router/public_address_contract_test.go` holds the pages the sitemap covers to this:
every listed address answers 200 and is canonical at itself, every other address of
the page is canonical at a listed one, and head and sitemap name the same versions.
Outside it by design are the plain lists and readable datasets outside the visitor's
menu (same rule, not listed), an article that could not be read just now (the
dataset page's rule on its own address), an article with no title in the default
language and no version (its words follow the reader), and a custom Home document,
which owns its own head.

The application follows an explicit `?lang=` for that tab without storing it as the
visitor's choice (`state_stores/lang_preference_reader.js`), so the head and the
application agree. The links the application writes, the address bar and the stored
choice do not depend on any of this.

### The www name

`router/www_redirect_handler.go` leads a page opened at the `www.` twin of
`BASE_URL`'s host to the same page at `BASE_URL`, before anything else is decided
about it, so it keeps the path and query and adds no language. It is off unless the
site's settings turn it on; [One address with and without www](../../../README.md#one-address-with-and-without-www)
tells when that is safe. Only `rootHandler` and `publicArticlesHandler` ask it; what
else those two answer (unknown data, storage, frontend, system, reserved dot
addresses and file names) is skipped, and every other route never reaches it.

### Readable without the application

Readable without the application (D1): `index.html` prints a plain copy of the
page outside the application shell (`[data-server-article]`, filled by
`router/public_articles_page.go` from the same visitor read): an article's
heading, picture and text, a dataset page's newest articles, and links to the
dataset and to `/articles`. Without JavaScript it is the page, under a slim
notice; with JavaScript it stays hidden unless the application cannot start, in
which case it appears under the slim failure notice
(`frontend_assets/shell_boot_recovery.css/js`). `/articles` lists each menu
dataset's newest articles and `/articles/{dataset}?page=N` all of them, 20 per
page; a site that requires signing in has no such pages. The plain copy and the lists link
in the language they are shown in, when it has addresses of its own, and the lists
answer `Vary: Accept-Language`. The menu links to the index
under the dataset tabs (`navbar_all_articles_link.js`, D4) in the application's
active language, when the site can be browsed without signing in. A custom static Home (`tryServeCustomRoot`) adds the
link through its own document.

### The article index inside the application

The article index is part of the application at its own addresses (owner K66,
4.12.2026). `publicArticlesHandler` still decides the status (200, 301 for a
dataset's other names, 404, 503), the cache headers and every head field, and
`router/public_articles_shell.go` prints them into `index.html`: the title,
description, canonical, robots and RSS link of the former plain page, and no
social card or language links, which that page never had, and the former
page's single icon link. The root element names the site and its large icon
(`data-site-name`, `data-site-icon`, read by `site_identity_reader.js` and
`site_favicon_reader.js`) because the social card field and the second icon
link that otherwise carry them are absent. The list is printed into the
readable fallback block (`[data-public-articles]`), so without JavaScript the
page reads as before; the page's "Skip to content" link leads to that list
(`#server-article`) until the application is on screen, and to the
application's content region after that (`skip_to_content_link.js`).

With JavaScript the startup guard keeps that list in sight
(`data-shell-boot-article="held"`) until the application shows the same list in
its own view (`core_components/public_articles/`), so a slow or blocked request
never leaves the screen empty. The view takes over the printed list without a
request; paging, the dataset lists, a language change and Back/Forward fetch the
server's own page for the address and show its list, so the server remains the
one list builder, with the visitor's rights. The list's links stay real links:
an index address opens in place, an article or a dataset through the
application's history restoration, and anything else (the feed, another site, a
modified click) the browser's way. If the page does not come within ten
seconds, the browser loads the address; an answer that arrives after the reader
has moved to another history entry changes nothing. The site root link loads as
a page, because the root's own page depends on the site's Home settings. A dataset or alias named `articles`
keeps those addresses on the server and in the application.

The view uses the Page article's top bar (`buildPageTopBar` in
`row_article_page_topbar.js`, styles in `row_article_page_topbar.css`): menu,
title and filter button, hidden while reading down. The filter button opens a
choice of the list's datasets in the application's action menu
(`anchored_action_menu.js`) and then the chosen dataset with its filter bar
open, the way Home's Filter results link does (`openDatasetFiltersAfterPage`,
K67); a dataset's own list opens its dataset at once.
