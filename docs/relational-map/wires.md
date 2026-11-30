# Wires: cammap-share

Every connection between nodes, traced both ways. Built from the
code, 2026-11-30, version 0.1.0.

| From | To | Kind | Backlink |
| :--- | :--- | :--- | :--- |
| main | config | reads | config is read by main at startup, once |
| main | store | opens | store is opened by main before serving |
| main | handlers | wires | handlers are constructed and served by main |
| POST /shares | ratelimit | checks | ratelimit gates creation at 30 per minute per IP |
| POST /shares | store | writes | store accepts one new share file per accepted create |
| GET /shares/{token} | store | reads | store serves the exact bytes for one token |
| GET /health | store | reads | store reports its live count |
| all modules | diag | emits | diag receives every refusal, verdict, and lifecycle line |
| store | share directory | writes and reads | the directory holds one file per share |
| share directory | Dokploy volume | mounted as | the volume is the directory's backing store |
| Traefik /cammap-share route | handlers | forwards | handlers receive every public request, prefix stripped |
| CamMap page (planned) | POST /shares | calls | the create door answers the page's share action |
| CamMap page (planned) | GET /shares/{token} | calls | the read door answers the page opening a share link |
