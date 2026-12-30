#!/usr/bin/env bash
# The steps of .github/workflows/upstream-sync.yml: bring new upstream commits
# into main.
#
#   merge    merge upstream into the checked-out main, not committed
#   commit   regenerate the committed build outputs, commit, write sync.bundle
#   test     vet, test, build and ask the binary for a page
#   push     check the bundle (BUNDLE, UPSTREAM) and push it to main
#
# What this fork removed stays removed and .github stays ours. Any other
# conflict stops the merge: a person has to look at it.
set -Eeuo pipefail
cd "$(dirname "$0")/.."
UPSTREAM_URL=${UPSTREAM_URL:-https://github.com/TecharoHQ/anubis.git}
OUT=${GITHUB_OUTPUT:-/dev/stdout}
# git wants to know who merges, even before the commit; a runner has no name.
export GIT_AUTHOR_NAME='github-actions[bot]' GIT_COMMITTER_NAME='github-actions[bot]'
export GIT_AUTHOR_EMAIL='41898282+github-actions[bot]@users.noreply.github.com'
export GIT_COMMITTER_EMAIL=$GIT_AUTHOR_EMAIL

die() { printf '::error::%s\n' "$*" >&2; exit 1; }

# Build outputs in the tree; `commit` writes them again.
generated() {
  case $1 in
    *_templ.go | web/static/js/* | web/static/locales/* | lib/challenge/challengepage/static/js/*) return 0 ;;
  esac
  return 1
}

do_merge() {
  local up base dir path left=()
  git fetch -q --no-tags "$UPSTREAM_URL" main
  up=$(git rev-parse FETCH_HEAD)
  if git merge-base --is-ancestor "$up" HEAD; then
    echo "nothing new"
    echo "changed=false" >> "$OUT"
    return 0
  fi
  echo "new upstream commits:"
  git --no-pager log --format='  %h %s' "HEAD..$up"
  base=$(git merge-base HEAD "$up")

  git merge -q --no-ff --no-commit "$up" || true
  git rev-parse -q --verify MERGE_HEAD >/dev/null || die "git could not start the merge"

  # Whole directories we removed do not come back with new files.
  while IFS= read -r -d '' dir; do
    git cat-file -e "HEAD:$dir" 2>/dev/null || git rm -rfq --ignore-unmatch -- "$dir"
  done < <(git ls-tree -rdz --name-only "$base")
  git rm -rfq --ignore-unmatch -- .github
  git checkout -q HEAD -- .github

  while IFS= read -r -d '' path; do
    # Removed here, changed upstream. A file upstream renamed is missing from
    # HEAD too, but git then has our side of it (stage 2): a real conflict.
    if git cat-file -e "$base:$path" 2>/dev/null && ! git cat-file -e "HEAD:$path" 2>/dev/null \
      && [[ -z $(git ls-files -u -- ":(literal)$path" | awk '$3 == 2') ]]; then
      git rm -fq -- "$path"
    elif generated "$path" && git cat-file -e "HEAD:$path" 2>/dev/null; then
      git checkout -q HEAD -- "$path"
    else
      left+=("$path")
    fi
  done < <(git diff -z --name-only --diff-filter=U)
  ((${#left[@]} == 0)) || die "conflicts to solve by hand: ${left[*]}"

  { echo "changed=true"; echo "upstream=$up"; } >> "$OUT"
}

do_commit() {
  local old up n
  old=$(git rev-parse HEAD)
  up=$(git rev-parse MERGE_HEAD)
  n=$(git rev-list --count "$old..$up")
  uss/build-assets.sh
  git add -A -- '*_templ.go' web/static lib/challenge/challengepage/static
  # [skip ci]: a merge must not start other workflows.
  git commit -q -m "Merge upstream ${up:0:7} ($n new, version $(cat VERSION)) [skip ci]"
  [[ -z $(git status --porcelain --untracked-files=no) ]] || die "the tree is not clean after the merge"
  git bundle create -q sync.bundle "$old..main"
}

do_test() {
  local dir pid code=''
  go vet ./cmd/anubis ./lib/... ./internal/...
  # No browser tests (upstream's `npm test` skips them too): on a runner they
  # would start, and they need the WebAssembly challenges and the bot rules
  # that this fork removed.
  SKIP_INTEGRATION=1 go test ./web/... ./lib/... ./cmd/anubis/... ./internal/...
  dir=$(mktemp -d)
  CGO_ENABLED=0 go build -trimpath -buildvcs=false -o "$dir/anubis" ./cmd/anubis

  # The way nginx uses it: no pass yet is a 401, the page itself a 429.
  od -An -tx1 -N32 /dev/urandom | tr -d ' \n' > "$dir/key"
  BIND=$dir/a.sock ED25519_PRIVATE_KEY_HEX_FILE=$dir/key "$dir/anubis" &
  pid=$!
  # --compressed: one in 64 clients that do not accept gzip is turned away.
  ask() {
    curl -s --compressed -o "$dir/page" -w '%{http_code}' --max-time 5 --unix-socket "$dir/a.sock" \
      -H 'X-Real-IP: 192.0.2.1' -A 'Mozilla/5.0' "http://forum.example$1" || true
  }
  for _ in {1..50}; do
    code=$(ask /.within.website/x/cmd/anubis/api/check)
    [[ $code == 401 ]] && break
    sleep 0.1
  done
  [[ $code == 401 ]] || die "the check answered $code, not 401"
  code=$(ask /)
  [[ $code == 429 ]] && grep -q 'id="progress"' "$dir/page" || die "the challenge page answered $code"
  kill "$pid"
  wait "$pid" || die "the binary did not stop cleanly"
}

do_push() {
  local new
  [[ ${UPSTREAM:-} =~ ^[0-9a-f]{40}$ ]] || die "no upstream commit given"
  git fetch -q --no-tags "${BUNDLE:?}" main
  new=$(git rev-parse FETCH_HEAD)
  git merge-base --is-ancestor HEAD "$new" || die "main moved meanwhile; the next run tries again"
  git merge-base --is-ancestor "$UPSTREAM" "$new" || die "the merge does not hold upstream's commit"
  git diff --quiet HEAD "$new" -- .github uss || die "the merge changes this workflow"
  git push -q origin "$new:refs/heads/main" \
    || die "GitHub refused the push. If it names the workflows permission, see uss/README.md"
  git --no-pager log --format='pushed %h %s' -1 "$new"
}

case ${1:-} in
  merge | commit | test | push) "do_$1" ;;
  *) die "usage: $0 merge|commit|test|push" ;;
esac
