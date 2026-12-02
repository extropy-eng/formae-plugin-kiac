#!/bin/sh

#MISE hide=true

set -o errexit
set -o nounset

repo_root=$(git rev-parse --show-toplevel)
cd "$repo_root"

move_mode=0
tag=
if [ "$#" -gt 0 ]; then
  if [ "$1" = "--move" ] && [ "$#" -eq 2 ]; then
    move_mode=1
    tag=$2
  else
    echo "usage: release.sh [--move <tag>]" >&2
    exit 2
  fi
fi

version=$(pkl eval -x version formae-plugin.pkl)
if ! printf '%s' "$version" | grep -Eq '^[0-9]+\.[0-9]+\.[0-9]+([-+][0-9A-Za-z.-]+)?$'; then
  echo "Invalid version in formae-plugin.pkl: $version" >&2
  exit 1
fi

wanted="v$version"
if [ "$move_mode" -eq 0 ]; then
  tag=$wanted
fi
if [ "$tag" != "$wanted" ]; then
  echo "Tag $tag does not match formae-plugin.pkl version $version" >&2
  exit 1
fi

tag_type=
if [ "$move_mode" -eq 0 ]; then
  if git rev-parse --quiet --verify "refs/tags/$tag" >/dev/null \
    || git ls-remote --exit-code --tags origin "refs/tags/$tag" >/dev/null 2>&1; then
    echo "Tag $tag already exists; run: mise run tag:release --move $tag" >&2
    exit 1
  fi
else
  if ! git rev-parse --quiet --verify "refs/tags/$tag" >/dev/null; then
    echo "Tag $tag does not exist locally." >&2
    exit 1
  fi
  tag_type=$(git for-each-ref "refs/tags/$tag" --format='%(objecttype)')
fi

if ! git diff --quiet || ! git diff --cached --quiet; then
  echo "Working tree has tracked changes; commit or stash them first." >&2
  exit 1
fi

message=$(awk -v version="$version" '
  index($0, "## [" version "]") == 1 { found=1; print; next }
  found && /^## / { exit }
  found { print }
' CHANGELOG.md | sed -E \
  -e 's/^#{1,6}[[:space:]]+//' \
  -e 's/!\[([^]]*)\]\([^)]*\)/\1/g' \
  -e 's/\[([^]]*)\]\([^)]*\)/\1/g' \
  -e 's/`([^`]*)`/\1/g' \
  -e 's/\*\*([^*]+)\*\*/\1/g' \
  -e 's/\*([^*]+)\*/\1/g')
if [ -z "$message" ]; then
  echo "CHANGELOG.md has no section for version $version; run: mise run update:changelog" >&2
  exit 1
fi

if [ "$move_mode" -eq 1 ] && [ -t 0 ]; then
  printf 'Move tag %s to a new release commit? [y/N] ' "$tag"
  read -r reply
  case "$reply" in
    y|Y) ;;
    *) echo "Aborted." >&2; exit 1 ;;
  esac
fi

rm -rf target
mise run emit

if [ ! -f target/main.go ] || [ ! -f target/go.mod ]; then
  echo "mise run emit did not produce target/main.go and target/go.mod" >&2
  exit 1
fi

worktree=$(mktemp -d "${TMPDIR:-/tmp}/kiac-release.XXXXXX")
rmdir "$worktree"
cleanup() {
  if [ -n "${worktree:-}" ]; then
    git worktree remove --force "$worktree" >/dev/null 2>&1 || rm -rf "$worktree"
  fi
}
trap cleanup EXIT

git worktree add --detach "$worktree" HEAD >/dev/null

for entry in target/*; do
  [ -e "$entry" ] || continue
  name=${entry##*/}
  [ "$name" = "formae-plugin.pkl" ] && continue
  cp -R "$entry" "$worktree/"
done

pkl_project="$worktree/schema/pkl/PklProject"
pkl_project_tmp="$pkl_project.tmp"
awk '
  /^\/\// { next }
  /^  baseUri = / {
    print "  baseUri = \"package://hub.platform.engineering/plugins/kiac/schema/pkl/\\(name)/\\(name)\""
    next
  }
  /^  packageZipUrl = / {
    print "  packageZipUrl = \"https://hub.platform.engineering/plugins/kiac/schema/pkl/\\(name)/\\(name)@\\(version).zip\""
    next
  }
  { print }
' "$pkl_project" > "$pkl_project_tmp"
mv "$pkl_project_tmp" "$pkl_project"

cat > "$worktree/Makefile" <<'EOF'
PLUGIN_NAME := $(shell pkl eval -x 'name' formae-plugin.pkl)
PLUGIN_VERSION := $(shell pkl eval -x 'version' formae-plugin.pkl)

.PHONY: all build

all: build

build:
	@mkdir -p schema/pkl && echo "$(PLUGIN_VERSION)" > schema/pkl/VERSION
	go build -trimpath -o bin/$(PLUGIN_NAME) .
EOF

git -C "$worktree" add -A
git -C "$worktree" commit --message "chore(release): $tag"

if [ "$move_mode" -eq 1 ] && [ "$tag_type" != "tag" ]; then
  git -C "$worktree" tag --force "$tag"
elif [ "$move_mode" -eq 1 ]; then
  git -C "$worktree" tag --force --sign --cleanup=whitespace --message "$message" "$tag"
else
  git -C "$worktree" tag --sign --cleanup=whitespace --message "$message" "$tag"
fi

git worktree remove --force "$worktree"
trap - EXIT
worktree=

if [ "$move_mode" -eq 1 ]; then
  git push --force origin "refs/tags/$tag"
else
  git push origin "refs/tags/$tag"
fi

echo "Tagged $tag at $(git rev-parse "refs/tags/$tag")"
