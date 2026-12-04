# Filterest 9.6.22

- Sign-in limits second-step PIN and authenticator code attempts per account. The second step expires after ten minutes, and sign-in waits include a Retry-After time.
- The page-sized image-first article has its own toolbar, opens from card details and browses the row's pictures with the same controls as the other article views.
- Shared article links prioritize the article and explain when the article is missing. Keyboard readers can skip directly to the main content or scroll long dialogs.
- Standard dataset results and searches exclude row creator and owner fields for signed-out visitors.
- There is no new database migration. The required database schema remains 9.13.12.
