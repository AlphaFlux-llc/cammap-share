# cammap-share

The share link keeper for CamMap (alphaflux.net/cammap). A CamMap
tab posts one map as JSON and gets back a long random token; anyone
who opens the share link gets the exact map bytes back. That is the
whole product.

**No accounts, no logins, no photo hosting.** That is the deal this
service was approved on (David Patton, 2026-11-30): server storage of
map data is fine, account and login overhead is not, and photos never
enter a share. The 256 KB size cap keeps it that way in practice.
docs/RULES.md carries the law.

## The contract

Base path in production: `https://alphaflux.net/cammap-share`
(the prefix is stripped before requests reach the service, so the
service itself serves the clean paths below).

- `POST /shares` — body is one map as a JSON object. Answers `201`
  with `{"id": "<token>", "url": "/cammap-share/shares/<token>"}`.
  The token's length is itself random: 15 to 37 base64url
  characters (about 90 to 222 bits), drawn fresh per share, never
  sequential, never derived from the map.
  Bodies over 256 KB get `413`; anything that is not a JSON object
  gets `400`; creation is rate limited to 30 per minute per IP
  (`429` over).
- `GET /shares/{token}` — `200` with the exact stored JSON bytes and
  `Content-Type: application/json`. Unknown token: `404`.
- `GET /health` — `{"service": "cammap-share", "version": "0.1.0",
  "shares": <count>}`.

There is no listing, no search, no update, and no delete. Shares are
immutable: a changed map is a new share with a new token.

## Storage

One file per share in the directory named by `SHARE_DIR` (default
`/data`): `<token>.json` holding the exact posted bytes. Writes land
in a temp file and rename into place, so a crash never leaves a torn
share. In deployment the directory is a persistent Dokploy volume,
so shares survive redeploys. Foreign files in the directory are
ignored. Logs carry counts and byte totals only, never tokens and
never map content.

## Configuration (environment only)

| Variable | Default | Meaning |
| :--- | :--- | :--- |
| `PORT` | `8080` | Listen port |
| `SHARE_DIR` | `/data` | Where share files live |
| `SHARES_OPEN` | `true` | Set to `false` to freeze creation (reads keep working) without a redeploy of anything else |

## Running

```sh
go build -o cammap-share .
PORT=8080 SHARE_DIR=/data ./cammap-share
```

## Gates

Before any push: `gofmt` clean, `go vet` clean, `go build` clean,
and `go test -race ./...` green. The deployment smoke test transcript
lives at docs/share-smoke-test.txt.
