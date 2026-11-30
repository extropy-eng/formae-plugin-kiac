#!/bin/sh

#MISE hide=true

set -o errexit
set -o nounset

tag="v$(pkl eval -x version formae-plugin.pkl || echo '0.0.0')"

changelog="$(git cliff --tag "$tag" --strip all --unreleased)"
changelog="$(echo "$changelog" | tail -n +3)"

if git ls-remote --exit-code --tags origin "$tag" 1>/dev/null 2>&1; then
  echo "Tag $tag already exists, skipping tag creation"
else
  if ! git rev-parse --quiet --verify "refs/tags/$tag" 1>/dev/null; then
    git tag "$tag" --sign --message "$changelog"
  fi
  git push origin "refs/tags/$tag"
fi
