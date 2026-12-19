<!-- Frontend_Browser_Storage.md -->
<!-- Documents what the browser keeps of a reader, for how long, and what clears it (owner decision K114). -->
<!-- Connects browser_data_policy.js, sign-out, the session-end reset and the startup check. -->
<!-- Keeps the sites' storage notices answerable from one place. -->

# Frontend Guide: Browser Storage

Part of the [Frontend Guide](Frontend_Guide.md).

Owner decision K114 (7.12.2026): search history, an unfinished search, the AI
chat's copy and location are kept only while the tab is open. Search terms,
filters and recently viewed tabs persist, but everything of the reader is
cleared when the session ends, exactly as on sign-out. The development call
counter is removed.

`app/frontend/core_components/state_stores/browser_data_policy.js` states the
rules once and has no imports, so every path below can clear synchronously.

## Three lifetimes

| Lifetime | Where | Keys |
| --- | --- | --- |
| This tab only: gone when the tab closes, or earlier on sign-out or session end | `sessionStorage` through `tab_session_storage.js` | `filterest.dataset-search.v1` contains the verified account's last 50 searches, draft, location choice and coordinates per dataset. `gptChatConversation_<dataset>` holds the chat's copy. The server keeps the conversation. Also the tab's view, open row and disclosure choices ([Where a dataset's view state lives](Frontend_Results_Cards_And_Articles.md#where-a-datasets-view-state-lives)). |
| Until sign-out or the end of the session | `localStorage` | Everything else of the reader: search terms and filters (`dataset_query_params`, `<dataset>_sorting_and_filtering_specs`), `recently_viewed_tabs`, panel and column choices, metadata caches, administrators' drafts, and `filterest_session_used_at` (the last page load, for the check below). |
| Until the browser's own data is cleared | `localStorage` | `DEVICE_PREFERENCE_KEYS`: theme, language, side menu visibility, the public appearance cache, the frosted-bars choice and the side menu's tab shape. They describe the browser, not its reader, and every clear keeps them. |

Startup removes leftovers that earlier versions kept in `localStorage` without
end: tab-only values and the retired `function_counts` (`purgeRetiredBrowserData`).

## One clearing, every way a session ends

`clearUserBrowserData()` empties `localStorage` except the device settings,
empties `sessionStorage` and the Cache Storage, and marks the shell signed out.
Sign-out (`logout_shell_reset.js`, `clearClientAuthArtifacts`) runs it with the
in-memory half (`resetSignedOutPageMemory`). An ended session runs the same
through `auth/session_end_reset.js`: storage at once, so a navigation to the
sign-in page cannot outrun it, then the in-memory half. Every tab that finds an
end tells the others (`session-invalidated` with reason `session-ended`), and
each receiving tab, signed in or a guest, clears its own session storage,
because every tab of the browser shared the session. A tab also keeps its own
record that it was signed in (`filterest_tab_signed_in` in its session
storage), so another tab clearing the shared state cannot hide the end from it.
An auth-modes answer requested before a sign-in, in this tab or another one
(including the mandatory cross-tab sign-in report when optional login sync is
off), is ignored, so it cannot clear the new session.

How an ended session is recognised:

1. **During use.** The API pipeline invalidates the session generation with
   reason `expiry` on a 401, an authentication-failure 403 or a data request
   answered with a page. Only a tab that was signed in reacts: a guest's 401 is
   a refusal, not an ended session.
2. **Every auth-modes answer** (`noteAuthModesAnswer`): at startup
   (`setAuthModes`, storage only, before any dataset state is restored) and in
   a running page (`revalidateSessionIdentity`, including the guest answer on a
   site that requires sign-in, only while the answer's generation still
   stands; the whole reset). A tab that was
   signed in and is answered as a guest lost its sign-in. A guest whose
   previous answer is older than the session lifetime lost the guest session,
   which only an auth-modes answer renews (`get_auth_modes.go` saves it).
   `SESSION_LIFETIME_MS` equals the server's `SignInLifetime` (7 days; a
   contract test holds them equal). Each answer is then recorded
   (`filterest_session_used_at`).
3. **A tab resumed after the session lifetime** asks auth modes once
   (`resume`, `focus` or `restore` with a lapsed record), so a tab left open
   does not keep a lapsed session's data until its next reload.
4. **The live stream's `session_ended`** is also sent when a sign-in could not
   be confirmed for a moment, so it only asks auth modes; their answer decides.
5. **The standalone sign-in page** is shown only to a browser that is not
   signed in. A browser that still remembers a sign-in there has lost it (on
   sites that require sign-in, the server sends it there before the app runs),
   so the page clears it before anyone signs in and tells the other tabs. A
   sign-in another tab completed while this page loaded (the shared state
   signed in, with an answer recorded after the page started) is left alone;
   this tab's own session storage is cleared either way.

A search, location or chat request that was awaiting when the data was cleared
does not write its result back (`browserDataClearCount`; a chat reply to a
question asked before the clear is dropped), and mounted controls drop what
they hold in memory (`BROWSER_DATA_CLEARED_EVENT`: the search field's text and
history recall, chat transcripts). A refusing storage does not stop the other storage
from being cleared or device settings from returning; the clearing still
reports the refusal, as sign-out always has, so sign-out can fall back to the
full-page sign-out. Signing in itself clears
nothing, and returning to the address the reader was on after signing in again
restores that address's search: both are outside K114.

## The chat's copy belongs to one account

A tab that was not running when its session ended (a phone that suspended it,
a browser that discarded it to save memory, a page kept in the back-forward
cache) cannot hear the clearing above; when it wakes up, another account may
already be signed in. The chat's copy therefore records the account the
session service verified (`viewerID`), the same rule the disclosure choices
and the row presentation choice follow. `table_chat_printer.js`:

- reads the copy only after the account is verified, and discards a copy of
  another account or one without an account (written before this rule);
- sends a conversation to the server, which saves it under the session's
  account, only while the verified account is the one it belongs to, and names
  that account (`owner_id`): the server refuses the save with 409 when its
  session belongs to another account, so a save already on its way when the
  account changed is not stored as the new account's
  (`ai_chat_conversation_handler.go`);
- lets a question wait (at most 15 seconds) until the account is verified and
  its earlier conversation has been read, from the tab's copy and from the
  server, so an early question never replaces the saved conversation; a new
  tab has no copy of its own (K114). If the account changed meanwhile, nothing
  is sent;
- hides the conversation of a page restored from the back-forward cache or
  resumed after its tab was hidden, and recalls no earlier question with the
  arrow keys, until the account is confirmed again;
- when another account is confirmed, drops the shown conversation, its pending
  reply, its unsaved changes and the question in the field, and loads the new
  account's own.

## The dataset search belongs to one account

`dataset_search_tab_state.js` reads the tab snapshot only for a server-verified
account. An ownerless older entry or a snapshot of a different account is
discarded. Anonymous sessions use a shared guest principal, so their search
values live in the active page and end on suspension, resume or reset.

A suspended or restored dataset search clears its visible and shared values
while the account is checked. The same account can then recover its draft,
history and location choice. A changed account starts with an empty form and
location disabled. Sign-out and session expiry clear both the snapshot and
the mounted controls. Delayed search and geolocation responses cannot refill
or redraw state from a superseded session. A search explicitly present in
the current dataset address still opens that search.

## Verification

`browser_data_policy.test.js`, `session_end_reset.test.js`, the K114 cases in
`auth_mode_handler.test.js`, `login_page_startup.test.js` and
`dataset_search_component_builder.test.js` cover the rules and triggers. The K114 browser
proof ran a guest in an isolated app at 412 and 1280 px: tab-only values in a
new tab, 6- and 8-day gaps, a sign-in ended while away, a 401 during use, a
second tab cleared by the first one's report, and the standalone sign-in page.
