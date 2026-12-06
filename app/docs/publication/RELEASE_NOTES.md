# Filterest 9.6.23

- Removing a person from the administrator group ends their administrator access on the next request, including in an open session. Administrator-only tools refuse access when membership cannot be confirmed.
- Session-reset requests without origin information are refused, except for local development tools and explicitly enabled development proxies.
- Development sessions encrypt their contents even when no separate encryption key is configured.
- When no public site URL is configured, `TRUSTED_FORWARDED_HOSTS` selects which forwarded hosts may appear in search-engine and link-preview addresses. It is optional and empty by default; forwarded URL schemes must be HTTP or HTTPS.
- The development-only experimental free-layout card view shows detail values with URL schemes other than HTTP or HTTPS as text instead of links.
- Article opening checks that the requested row exists through a permitted article projection selected from the shared presentation contract.
- There is no new database migration. The required database schema remains 9.13.12.
