# CHANGELOG: cammap-share

Real SemVer, newest first. An entry is added when something ships.

## 0.1.0, 2026-11-30

- First release. `POST /shares` stores one map JSON object (256 KB
  cap) under a fresh random token (random length, 15 to 37 base64url
  characters) and answers the token plus its public URL; `GET /shares/{token}` returns the exact
  stored bytes; `GET /health` reports service, version, and count.
- Shares are immutable files, one per share, written by temp file
  plus rename into `SHARE_DIR`. No listing, search, update, or
  delete endpoints. No accounts, no logins, no photo hosting.
- Creation rate limited to 30 per minute per IP. `SHARES_OPEN=false`
  freezes creation while reads keep working.
- Deployed on alphaflux.net under the /cammap-share path prefix,
  with the share directory on a persistent volume.
