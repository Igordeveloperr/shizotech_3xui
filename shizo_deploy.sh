#!/usr/bin/env bash
set -euo pipefail

echo "-------------START DEPLOY-------------"

if [[ -n "$(git status --porcelain)" ]]; then
  echo "Deployment aborted: commit or stash all changes before building." >&2
  exit 1
fi

vcs_ref="$(git rev-parse HEAD)"
source_archive="./shizotech-3xui-3.2.0-source-${vcs_ref}.tar.gz"

docker build \
  --platform linux/amd64 \
  --build-arg VCS_REF="${vcs_ref}" \
  -t shizotech-3xui:3.2.0 \
  .

echo "-------------BUILD OK-------------"

docker save shizotech-3xui:3.2.0 \
  | gzip -1 \
  > ./shizotech-3xui-3.2.0.tar.gz

echo "-------------GZIP OK-------------"

git archive \
  --format=tar.gz \
  --prefix="shizotech_3xui_3.2.0-${vcs_ref}/" \
  --output="${source_archive}" \
  HEAD

echo "-------------SOURCE ARCHIVE OK-------------"

scp -P 3333 \
  ./shizotech-3xui-3.2.0.tar.gz \
  "${source_archive}" \
  jmpuser@92.42.99.63:/home/jmpuser/tmp_deploy

echo "-------------END DEPLOY-------------"
