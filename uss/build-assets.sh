#!/usr/bin/env bash
# Regenerate the committed build outputs of the uss branch with Go alone:
# templ components (*_templ.go), the challenge JavaScript (esbuild, run from
# the Go module proxy, checksum-verified) and the JS locale files.  Servers
# then build with `go build ./cmd/anubis` and nothing else.
#
# Usage: uss/build-assets.sh        (go 1.27+ on PATH)
set -Eeuo pipefail
cd "$(dirname "$0")/.."
ESBUILD=github.com/evanw/esbuild/cmd/esbuild@v0.28.2
es() { go run "$ESBUILD" "$@"; }

go tool templ generate

banner=$(sed -n '/^LICENSE=/,/^\*\/'"'"'$/p' web/build.sh | sed '1s/^LICENSE='"'"'//; $s/'"'"'$//')

mkdir -p web/static/locales
cp lib/localization/locales/*.json web/static/locales/
shopt -s nullglob
for file in web/js/*.ts web/js/worker/*.ts; do
  rel=${file#web/}
  out="web/static/${rel%.ts}.mjs"
  mkdir -p "$(dirname "$out")"
  es "$file" --bundle --minify --target=chrome66 --outfile="$out" --banner:js="$banner" --log-level=warning
  gzip -9 -f -k -n "$out"
done
for file in lib/challenge/challengepage/js/*.ts; do
  out="lib/challenge/challengepage/static/js/$(basename "${file%.ts}").mjs"
  mkdir -p "$(dirname "$out")"
  es "$file" --bundle --minify --target=chrome66 --outfile="$out" --banner:js="$banner" --log-level=warning
done
echo "assets regenerated"
