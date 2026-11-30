# Relational map inventory: cammap-share

Snapshot: 2026-11-30, version 0.1.0, built from the code in this
repo. Every node and wire in one document; nodes.md and wires.md
hold the same facts split by kind.

## Nodes

| Node | Kind | State | Source |
| :--- | :--- | :--- | :--- |
| main | module | LIVE | main.go |
| config | module | LIVE | config.go |
| store | module | LIVE | store.go |
| handlers | module | LIVE | handlers.go |
| ratelimit | module | LIVE | ratelimit.go |
| diag | module | LIVE | diag.go |
| version | module | LIVE | version.go |
| POST /shares door | door | LIVE | handlers.go |
| GET /shares/{token} door | door | LIVE | handlers.go |
| GET /health door | door | LIVE | handlers.go |
| Share directory (SHARE_DIR) | store | LIVE | store.go |
| Dokploy persistent volume | external | LIVE | deployment (Dokploy app cammap-share) |
| Traefik route /cammap-share | external | LIVE | deployment (dynamic file cammap-share.yml) |
| CamMap page wiring | module | PLANNED | separate job, alphaflux-web repo |

## Wires

| From | To | Kind | Backlink |
| :--- | :--- | :--- | :--- |
| main | config | reads (environment at startup) | config is read by main only |
| main | store | opens (share directory) | store is opened by main |
| main | handlers (Server) | wires and serves | handlers are served by main |
| POST /shares door | ratelimit | checks (30 per minute per IP) | ratelimit gates the create door |
| POST /shares door | store | writes (one new share file) | store accepts creates from the door |
| GET /shares/{token} door | store | reads (exact bytes) | store serves reads to the door |
| GET /health door | store | reads (count) | store reports its count to health |
| handlers | diag | emits (refusals, creates, errors) | diag is written by every module |
| store | Share directory | writes and reads files | the directory holds the store's files |
| Share directory | Dokploy persistent volume | mounted as | the volume backs the directory |
| Traefik route /cammap-share | handlers | forwards (prefix stripped) | handlers receive Traefik's requests |
| CamMap page wiring | POST /shares door | calls (planned) | the door answers the page |
| CamMap page wiring | GET /shares/{token} door | calls (planned) | the door answers the page |
