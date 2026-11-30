#!/bin/sh

#MISE hide=true

set -o errexit
set -o nounset

tag="v${usage_tag:?usage_tag must be set}"

old="$(git rev-parse --quiet --verify "refs/tags/$tag^{commit}")" || {
  echo "Tag $tag does not exist locally." >&2
  exit 1
}
new="$(git rev-parse HEAD)"
if [ "$old" = "$new" ]; then
  echo "Tag $tag already points to HEAD ($new)."
  exit 0
fi

tag_type="$(git for-each-ref "refs/tags/$tag" --format='%(objecttype)')"

if [ "$tag_type" = "tag" ]; then
  message="$(git for-each-ref "refs/tags/$tag" --format='%(contents)')"
  signed="$(git for-each-ref "refs/tags/$tag" --format='%(signature)' 2>/dev/null)"

  if [ -n "$signed" ]; then
    git tag --force --sign "$tag" --message "$message" HEAD
  else
    git tag --force --annotate "$tag" --message "$message" HEAD
  fi
else
  git tag --force "$tag" HEAD
fi

git push --force origin "refs/tags/$tag"
echo "Moved $tag: $old -> $new"
