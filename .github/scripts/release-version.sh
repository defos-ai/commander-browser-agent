#!/usr/bin/env bash
# Release version checks shared by every Defos agent repository. The release
# workflow's version input is the only source of an agent's version; these
# checks fail a release when anything disagrees with it. Keep this file
# identical in every agent repository.
#
#   release-version.sh source VERSION [TAG...]
#       The version is vMAJOR.MINOR.PATCH, its release note exists, no tracked
#       file outside docs/releases names it, and each tag (default: VERSION) is
#       unused or already points at GITHUB_SHA. Tag checks need GH_REPO.
#   release-version.sh assets VERSION DIR
#       agent.yaml in DIR declares VERSION, every executable embeds it, and the
#       linux/amd64 executable prints exactly VERSION for --version.
#   release-version.sh image VERSION IMAGE_REFERENCE
#       Every platform of the image carries the org.opencontainers.image.version
#       label VERSION.
set -euo pipefail

fail() {
    echo "release-version: $*" >&2
    exit 1
}

usage() {
    echo 'usage: release-version.sh source VERSION [TAG...] | assets VERSION DIR | image VERSION IMAGE_REFERENCE' >&2
    exit 2
}

[[ $# -ge 2 ]] || usage
command=$1
version=$2
shift 2

[[ "$version" =~ ^v(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)$ && "$version" != v0.0.0 ]] ||
    fail "version must be vMAJOR.MINOR.PATCH and not v0.0.0: $version"

check_source() {
    local note="docs/releases/note-$version.md"
    test -s "$note" || fail "missing $note"

    # Dependency pins and Commander's own versions may coincide with the agent's.
    local pattern="(^|[^0-9A-Za-z.])${version//./\\.}([^0-9A-Za-z]|$)"
    local found
    found=$(git grep -n -I -E "$pattern" -- . ':!docs/releases/' ':!go.mod' ':!go.sum' ':!**/go.mod' ':!**/go.sum' ':!third_party/' |
        grep -v -i -E 'defos-ai/commander/|commander_version|commander[ -]v[0-9]' || true)
    if [[ -n "$found" ]]; then
        echo "$found" >&2
        fail "$version is written outside docs/releases; the release tag is its only source"
    fi

    [[ $# -gt 0 ]] || set -- "$version"
    [[ -n "${GH_REPO:-}" ]] || {
        echo "release-version: GH_REPO is not set; skipping tag checks" >&2
        return
    }
    : "${GITHUB_SHA:?}"
    local tag ref sha
    for tag in "$@"; do
        if ! ref=$(gh api "repos/$GH_REPO/git/ref/tags/$tag" 2>/dev/null); then
            continue
        fi
        sha=$(jq -er '.object.sha' <<< "$ref")
        if [[ $(jq -er '.object.type' <<< "$ref") == tag ]]; then
            sha=$(gh api "repos/$GH_REPO/git/tags/$sha" --jq '.object.sha')
        fi
        [[ "$sha" == "$GITHUB_SHA" ]] || fail "tag $tag already points at $sha, not $GITHUB_SHA"
    done
}

check_assets() {
    [[ $# -eq 1 ]] || usage
    local dir=$1
    test -d "$dir" || fail "missing asset directory $dir"
    grep -Eq "^version: \"?${version//./\\.}\"?$" "$dir/agent.yaml" ||
        fail "$dir/agent.yaml does not declare version $version"

    local file native='' count=0
    for file in "$dir"/*; do
        [[ -f "$file" ]] && go version "$file" 2> /dev/null | grep -q ': go[0-9]' || continue
        count=$((count + 1))
        grep -aqF "$version" "$file" || fail "$file does not embed $version"
        case $(basename "$file") in
        *linux_amd64 | *linux-amd64) native=$file ;;
        esac
    done
    [[ $count -gt 0 ]] || fail "no executables in $dir"
    [[ -n "$native" ]] || fail "no linux/amd64 executable in $dir"
    local reported
    reported=$("$native" --version)
    [[ "$reported" == "$version" ]] || fail "$native reports '$reported', not $version"
}

check_image() {
    [[ $# -eq 1 ]] || usage
    local reference=$1 labels
    labels=$(docker buildx imagetools inspect "$reference" --format '{{json .Image}}' |
        jq -c '[.. | objects | select(has("config")) | .config.Labels["org.opencontainers.image.version"]] | unique')
    [[ "$labels" == "[\"$version\"]" ]] || fail "$reference has version labels $labels, not $version"
}

case $command in
source) check_source "$@" ;;
assets) check_assets "$@" ;;
image) check_image "$@" ;;
*) usage ;;
esac
