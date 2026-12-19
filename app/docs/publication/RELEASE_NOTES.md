# Filterest 9.7.0

## Cards and articles

- Result cards can display up to five title lines beside the image on wide cards or above it on narrow cards. The default remains one line.
- Article details show complete lists of HTTP sources as named links with domains. Result cards keep a compact two-line preview. Editing preserves the original text.
- When you add a picture to an existing article, each language starts with the original filename. You can edit the titles independently.

## Search and settings

- A resumed tab clears its search controls while it checks the account. Search history, unfinished text and location are restored only for the account that saved them.
- Long category lists leave room for the Any and All controls.
- Home settings explain why a background file was rejected and how to select a replacement. A rejected file can no longer cause an earlier draft to be saved by mistake.

## Installation and upgrades

Back up your installation before updating. Filterest 9.7.0 requires database 9.13.22. Upgrading from 9.6.28 applies the card heading layout migration from database 9.13.21. Fresh installations start on 9.13.22.

Fresh public installations register optional datasets only when their tables exist. This prevents a missing table from blocking the administrator's first catalogue refresh.
