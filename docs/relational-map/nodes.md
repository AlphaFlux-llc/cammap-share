# Nodes: cammap-share

Every module, door, and store in the system, marked LIVE, PLANNED,
or ABSENT with its source file. Built from the code, 2026-11-30,
version 0.1.0.

## Modules

| Node | State | Source | Owns |
| :--- | :--- | :--- | :--- |
| main | LIVE | main.go | Process wiring: config, store open, HTTP server, graceful shutdown |
| config | LIVE | config.go | The environment surface: PORT, SHARE_DIR, SHARES_OPEN |
| store | LIVE | store.go | Share files, token minting and validation, startup count |
| handlers | LIVE | handlers.go | The HTTP contract: create, read, health, size and shape checks |
| ratelimit | LIVE | ratelimit.go | Sliding window limiter and caller IP naming |
| diag | LIVE | diag.go | The one structured log channel (counts and bytes only) |
| version | LIVE | version.go | Service name and SemVer constants |

## Doors

| Node | State | Source | Contract |
| :--- | :--- | :--- | :--- |
| POST /shares | LIVE | handlers.go | One JSON object in, 201 with token and URL out; 400, 403, 413, 429 refusals |
| GET /shares/{token} | LIVE | handlers.go | Exact stored bytes out; 404 for anything unknown |
| GET /health | LIVE | handlers.go | Service, version, share count |
| Listing, search, update, delete doors | ABSENT | none | Deliberately not built; shares are immutable and unlisted |

## Stores and externals

| Node | State | Source | Notes |
| :--- | :--- | :--- | :--- |
| Share directory (SHARE_DIR) | LIVE | store.go | One `<token>.json` file per share |
| Dokploy persistent volume | LIVE | deployment | Mounted at SHARE_DIR so shares survive redeploys |
| Traefik route /cammap-share | LIVE | deployment | Path prefix on alphaflux.net, priority 2000, prefix stripped |
| CamMap page wiring | PLANNED | alphaflux-web | The page side of sharing is a separate job |
