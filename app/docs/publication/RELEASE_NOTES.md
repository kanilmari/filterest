# Filterest 9.6.18

- A public site has an RSS feed at `/rss.xml`: the 40 newest articles of the datasets a signed-out visitor sees in the menu, with title, link, date and a short summary. `?dataset=` narrows it to one dataset and `?lang=` chooses a published language. Pages announce it, and the plain article list links to it. It carries only what a signed-out visitor may read, and does not exist on a site that requires signing in or keeps search engines out.
- Start-up and permission changes again remove database write privileges that the current permissions no longer require, and the read-only privilege audit works again. Since 9.6.9 an unrenewed review fingerprint had kept such privileges in place.
- A complete backup can again be restored into an empty database with the instance restore command. It was refused because the backup does not carry function privileges.
- Ordinary users can again save their own choice of the fields an article shows. Their database role may now update the order and the visibility of field-set members, and no other column.
- Resizing the window across 1850 px with the menu open no longer makes the content's right edge jump and slide back.
- Deleting a dataset now preserves other datasets' language-key sources when their names differ at an underscore. Renaming a column updates only that column's usage descriptions.
- The side menu's controls row and the rest of the menu now share the screen height. The menu's sections scroll below the controls, keeping menu text out of the frosted row. A mouse wheel over the controls still scrolls the menu. On Home, a one-line top-row article button now fits the same 70 px row height as the menu controls.
- Updates keep the maintenance page up for a shorter time. The update backup is now
  captured and checked once during sealing instead of three times. The published packet
  is then confirmed against the sealed digests, and the media archives use the fastest
  gzip level. The updater prints each downtime step's duration and the packet's artifact
  sizes. The gain starts with the update after the one that installs this change, because
  the installed version takes the backup.
- Docker application images exclude browser unit tests from their public frontend files. Native installations return HTTP 404 for those files. The tests remain available in the developer source (#1007).
- Public status checks show less technical detail. Administrators can still see the full version and build information.
- Payment status is limited to the account that started the payment or an explicitly issued guest receipt that expires after 24 hours.
- Docker installs PostgreSQL, PostGIS and pgvector from the same package repository and catches incompatible extensions when building the database image.
- Visitors see translated search prompts for linked fields they can read, including “Search for creator name” and “Search for owner name.”

This release upgrades database schema 9.13.9 to 9.13.10. The update adds payment receipt access tracking and records the database version.
