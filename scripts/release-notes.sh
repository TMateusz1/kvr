#!/usr/bin/env bash
set -euo pipefail

tag=${1:?usage: bash scripts/release-notes.sh TAG REPO_URL}
repo=${2:?usage: bash scripts/release-notes.sh TAG REPO_URL}

head=$(git rev-parse --verify --quiet "refs/tags/$tag^{commit}") ||
  { echo "unknown tag $tag" >&2; exit 1; }

releases=$(gh api --paginate 'repos/{owner}/{repo}/releases?per_page=100' |
  jq -rs 'add // [] | sort_by(.published_at) | reverse[] | [.tag_name, .draft, .prerelease] | @tsv')

base=""
while IFS=$'\t' read -r name draft prerelease; do
  [[ "$draft" == false && "$prerelease" == false ]] || continue
  [[ "$name" != "$tag" ]] || continue
  [[ "$name" =~ ^v[0-9]+\.[0-9]+\.[0-9]+$ ]] || continue
  commit=$(git rev-parse --verify --quiet "refs/tags/$name^{commit}") || continue
  git merge-base --is-ancestor "$commit" "$head" || continue
  base=$commit
  break
done <<< "$releases"

range=$head
[[ -z "$base" ]] || range="$base..$head"

# NUL separators keep control characters in commit metadata inside their field.
# Escape Markdown and HTML before inserting the text into a list item.
clean() {
  LC_ALL=C tr -d '\000-\037\177' | sed -e 's/[][\\`*_~|]/\\&/g' \
    -e 's/\&/\&amp;/g' -e 's/</\&lt;/g' -e 's/>/\&gt;/g'
}

printf '## Changes\n\n'
git log -z --format='%H%x00%s%x00%an' "$range" |
  while IFS= read -r -d '' sha && IFS= read -r -d '' subject && IFS= read -r -d '' author; do
    login=$(gh api "repos/{owner}/{repo}/commits/$sha" --jq '.author.login // empty' </dev/null 2>/dev/null || true)
    credit=$author
    [[ -z "$login" ]] || credit="@$login"
    printf -- '- [%s](%s/commit/%s) %s (%s)\n' \
      "${sha:0:7}" "$repo" "$sha" "$(printf '%s' "$subject" | clean)" "$(printf '%s' "$credit" | clean)"
  done
