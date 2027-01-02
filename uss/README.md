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
* **One-page challenge.**  The challenge page carries its script, the worker
  source and its texts (`lib/challenge/proofofwork/inline.go`), so a browser
  needs no further file before it can solve it.  The files stay served at
  their own addresses for pages that were open during an update.  What is the
  same in every page (scripts, styles) is compressed once at start and copied
  into each answer (`PrecompressedText`, `internal/gzip.go`).
* **Faster proof of work.**  The worker hashes synchronously and keeps the
  state after the 128 constant characters, so a try costs one SHA-256 block
  (`web/js/lib/sha256.ts`).  Difficulty and answer format are upstream's.
* **Long waiting line.**  The socket takes as many waiting connections as
  `net.core.somaxconn` allows (`internal/backlog_linux.go`).  Under the unit's
  `ProcSubset=pid` Go falls back to 128; in a flood nginx could not connect
  then, took that for an outage and served pages unchecked.
* **Short language lists.**  Only the first 200 bytes of `Accept-Language`
  count: an endless list kept the renderer busy.
* **Signs of automation, counted only.**  `web/js/lib/signals.ts` sends a few
  letters with the solved challenge; `lib/solver_signals.go` adds them to
  `anubis_solver_class_total`, `anubis_solver_signals_total` and
  `anubis_solver_utc_offset_total`.  A Linux PC or server that names
  another system (`hidden_linux`) is kept apart from a phone in desktop mode
  (`phone_as_desktop`), which is no sign of automation.  Nobody is refused for
  them, and no address, user agent or other trace of a visitor is kept.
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
