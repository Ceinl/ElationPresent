#!/bin/sh
# Render with the locally installed SDK. Leave both source trees unchanged.
set -eu
: "${ELATION_DIR:?Point ELATION_DIR at the root of your Elation checkout}"
sdk=$(cd "$ELATION_DIR" && pwd -P)
test -f "$sdk/go.mod"
root=$(CDPATH='' cd "$(dirname "$0")" && pwd -P)
if [ "$#" -lt 3 ]; then
  echo 'Usage: ./render.sh OUTPUT WIDTH all | FRAME ...' >&2
  exit 2
fi
temp=$(mktemp -d)
trap 'rm -rf "$temp"' EXIT
cp "$root"/*.go "$temp/"
(
  cd "$temp"
  export GOFLAGS='' GOWORK=off GOPROXY=off GOTOOLCHAIN=local
  go mod init example.invalid/intermezzo
  go mod edit -require=github.com/Ceinl/elation@v0.0.0
  go mod edit "-replace=github.com/Ceinl/elation=$sdk"
  go build -buildvcs=false -o render .
)
"$temp/render" "$@"
