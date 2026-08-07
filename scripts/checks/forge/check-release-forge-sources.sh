#!/bin/sh
set -eu

root=$(CDPATH= cd -- "$(dirname -- "$0")/../../.." && pwd)
AIGW_GITLAB_RELEASE_ORIGIN=https://gitlab.example \
  AIGW_GITLAB_RELEASE_REPOSITORY=98ce67a65a9edc609b946009500cc5e5.ef5bf2e13374932985cc9481a50fc4de.private-peer.invalid \
  AIGW_GITHUB_RELEASE_ORIGIN=https://github.example \
  AIGW_GITHUB_RELEASE_REPOSITORY=organization/aigw-cli \
  go run "$root/tools/releasekit" validate-release-sources

echo "release forge-source contract: OK"
