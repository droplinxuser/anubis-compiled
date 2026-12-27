# This fork

The Anubis build that ubuntu-setup-script compiles on each server.  Everything
is on `main`: upstream (TecharoHQ/anubis) plus our changes.

* **Upstream commits come in by themselves.**  `.github/workflows/upstream-sync.yml`
  merges them once a day (03:17 UTC, or "Run workflow" by hand).  It pushes
  only when the merge is clean, the build and tests pass and the binary
  answers; otherwise the run fails and `main` stays as it is.  Servers keep
  the commit pinned in ubuntu-setup-script (`anubis-build.conf`) until that
  is changed.  Upstream's own workflows (Docker images, docs) are removed.
  A failed run is solved on a computer: `uss/upstream-sync.sh merge` (solve
  what it names), `commit`, `test`, then `git push`.  Never use "Discard
  commits" of GitHub's Sync fork button: it throws our changes away.
  Should GitHub refuse the push because upstream touched a workflow file
  ("workflows permission"), add a deploy key with write access and store its
  private half as the Actions secret `SYNC_DEPLOY_KEY`.
  GitHub switches the schedule off after 60 days without a commit here; the
  Actions tab switches it on again.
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
