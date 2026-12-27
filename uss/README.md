# uss branch

The Anubis build that ubuntu-setup-script compiles on each server.  Upstream:
TecharoHQ/anubis at the commit this branch starts from.

* **Go-only build.**  `CGO_ENABLED=0 go build ./cmd/anubis`; the generated
  templ components, the challenge JavaScript and the JS locales are
  committed (regenerate with `uss/build-assets.sh`, Go alone: esbuild runs
  from the checksum-verified module proxy).
* **Subrequest mode by default.**  Unix socket `/run/anubis/anubis.sock`,
  no reverse-proxy target, no metrics listener, log level WARN, signing key
  `/etc/anubis/ed25519.key`.  nginx asks `…/api/check` with `auth_request`.
* **Built-in policy** (`data/botPolicies.yaml`): everything that reaches the
  check is challenged (proof of work `fast`, difficulty 4); nginx decides
  which requests get there.
* **Removed:** the WebAssembly and preact challenges (Rust/npm toolchains),
  the mascot images and the footer branding, the npm SHA-256 dependency
  (`web/js/lib/sha256.ts`).
* **Cookies:** `uss_pass-auth` (7 days, HttpOnly, Secure, SameSite=Lax, bound
  to the client address), no dynamic suffix.
  An IPv6 client gets `uss_pass-auth6` instead when nginx sends
  `X-Pass-Family: 6`, so a dual-stack browser keeps a pass for each of its
  two addresses.
* **Totals that last:** with `METRICS_STATE_FILE` the `anubis_` counters and
  histograms are written to that file (Prometheus text) every minute and at
  a normal stop, and added to what `/metrics` shows after a restart.  A
  damaged file is moved to `.bad` and the totals start at zero.
* **Uptimes:** `METRICS_UNITS` (e.g. `nginx.service php*-fpm.service`) adds
  the start time of those systemd units and of the host to `/metrics`.
* **Redirects:** with no `REDIRECT_DOMAINS` an absolute target must name the
  requested host.
