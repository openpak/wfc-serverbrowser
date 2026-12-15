# Changelog

## v0.3.2 - 2026-12-15

- Enforce `linkedCaller` and packet length bounds on `SendMessageRequest` (and pass the raw caller address rather than integer-encoded IP to `linkedCaller` on `ServerListRequest`).
- Filter out NAT-incompatible rooms (`strict x strict` and `strict x moderate`, with same-LAN exception and fail-open on unknown) in `filter.go` when NAT classification is available.
- Vendors wfc-common v0.9.3.

## v0.3.0 - 2026-11-05

- WFC_PROXY_LISTEN: a second, loopback-only listener for connections relayed by wfc-front with a PROXY v2 header (real player addresses, prds#149). The direct port is unchanged. Vendors wfc-common v0.9.0.

## v0.2.1 - 2026-11-05

- Fix: behind rootless port publishing the browser and GPCM see different private addresses for the same console, so v0.2.0 refused list requests from linked consoles. A private caller address is now allowed (not comparable); the check applies only where real addresses are visible.

## v0.2.0 - 2026-11-05

- Link-first (prds#139), behind `WFC_LINK_FIRST=1`: a server list goes only to an address with a live, linked GPCM login (from wfc-gpcm's session feed, refreshed every 10 s; an outage keeps the last set, and none yet allows). Refusals are summarised once a minute. Vendors wfc-common v0.8.0.

## v0.1.2 - 2026-11-03

- Internal `/internal/` polls are counted and summarised once a minute instead of logged per call (wfc-common v0.3.1).

## v0.1.1 - 2026-11-03

- Every serverbrowser message now logs one line to stderr, `serverbrowser cmd <name> -> <result> <ms>ms` (verb and result only, never payload values). Internal HTTP logs as above through wfc-common v0.3.0 `httplog`.

