# RULES: cammap-share

The law for this repo. Any builder who opens this repo reads this
file first. If a change breaks a rule here, the change does not land.

## The sharing law (the reason this service exists)

- Server storage of MAP data is approved. Accounts, logins, and
  photo hosting are not, and none may be added: no users, no
  passwords, no sessions, no per-person anything. A share link is
  the only credential, and it is a long random token (a fresh random
  length of 15 to 37 base64url characters per share, about 90 to 222
  bits), never sequential, never derived from content, so
  changing one character of a link lands nowhere.
- Shares are immutable. There is no update and no delete endpoint,
  and none may be added quietly: a changed map is a new share. Any
  proposal to add removal is a product decision for David, not a
  builder call.
- Shares carry maps, not photos. The 256 KB cap on POST /shares is
  part of that law, not a tuning knob: do not raise it without
  David's word.
- Logs never carry tokens or map content. Log lines may carry:
  startup facts, share counts, byte totals, and refusal reasons.
  Nothing else about a share.

## Build rules

- Go, standard library only. A new dependency needs a reason
  written in the pull request; the default answer is no.
- Modularity: one job per file, files stay small. The grid is:
  main (wiring), config (environment), store (files and tokens),
  handlers (HTTP contract), ratelimit, diag (logging), version.
- Every module ships debugging and linting from birth: structured
  logs through the diag channel, every refusal emitting its reason,
  and the local gate green before any push: build clean, go vet
  clean, gofmt clean, the full test suite passing, and the race
  detector clean on the root package.
- Versioning: real SemVer (major.minor.patch) plus a running build
  number where a build surface exists. 0.x until David declares the
  service public at 1.0.0.
- One feature per commit, pushed one by one. The relational diagram
  under docs/relational-map/ is refreshed in the same commit as any
  change that moves a node or a wire; docs/MAP.md points at it.
- Config comes from the environment only: PORT, SHARE_DIR,
  SHARES_OPEN. Nothing is baked in beyond the documented defaults.
- No secrets exist in this design and none may be introduced.
