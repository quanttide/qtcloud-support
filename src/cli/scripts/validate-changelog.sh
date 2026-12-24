#!/usr/bin/env bash
set -euo pipefail

# validate-changelog.sh <version>
#   version: e.g. "0.1.0-alpha.1"
#   Validates CHANGELOG.md exists and contains an entry for the version.
#   Looks for "## [version]" header.
#
#   对齐量潮仓族 src/cli/scripts/validate-changelog.sh（qtcloud-support scope）

if [ $# -ne 1 ]; then
  echo "usage: validate-changelog.sh <version>" >&2
  exit 1
fi

VERSION="$1"
CHANGELOG="CHANGELOG.md"

if [ ! -f "$CHANGELOG" ]; then
  echo "CHANGELOG.md not found" >&2
  exit 1
fi

MARKER="## [$VERSION]"
if ! grep -Fq "$MARKER" "$CHANGELOG"; then
  echo "CHANGELOG.md missing entry for version $VERSION" >&2
  exit 1
fi
