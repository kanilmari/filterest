# Filterest 9.6.28

## Database and upgrading

This version requires database 9.13.21. An upgrade from Filterest 9.6.27 runs the migrations for 9.13.19, 9.13.20 and 9.13.21 in order. Back up the installation before updating. Fresh installations start on the same target database version.

## What changed

- Signed-in readers with AI access can open their own conversation on a supported row. Deleting a row removes its row-specific conversations and comments linked to that exact row. Dataset-wide conversations keep their existing lifecycle.
- The All articles navigation opens the index inside the application. Configured article buttons are available across pages, subject to the viewer's access. Opening articles with many related datasets reads less data up front, and the article controls fit the visible phone viewport.
- Normal startup fills missing sort-default labels while preserving each site's existing wording. Administrator group creation also works on databases whose group table previously had no ID allocator.
- A stop request drains work already admitted and gives active saves a bounded time to complete. Supported native compositions can use the identity-checked stop path.
- The release tools and standalone runtime can validate a separately signed coexistence contract. Ordinary single-instance upgrading remains the supported serving path. Rolling admission continues to refuse serving until writer handover is implemented.

- The Home button shows its label on a dataset top row when it fits. The compact toolbar and tight rows retain the icon and the full accessible name.
