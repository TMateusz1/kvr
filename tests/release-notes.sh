#!/usr/bin/env bash
# The gh stub and the commit fixture deliberately contain literal shell syntax.
# shellcheck disable=SC2016
set -euo pipefail

root=$(cd "$(dirname "$0")/.." && pwd)
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT

mkdir -p "$tmp/bin"
printf '#!/usr/bin/env bash\ncat "$RELEASE_LIST"\n' > "$tmp/bin/gh"
chmod +x "$tmp/bin/gh"
export PATH="$tmp/bin:$PATH"
export RELEASE_LIST="$tmp/releases.json"

export GIT_CONFIG_GLOBAL=/dev/null
git init -q -b main "$tmp/repo"
cd "$tmp/repo"
git config user.name Tester
git config user.email tester@example.com

commit() {
  GIT_AUTHOR_NAME="$1" git commit -q --allow-empty -m "$2"
}

commit Alice 'first commit'
git tag v1.0.0
commit Bob 'add feature'
git tag -a v1.1.0 -m v1.1.0
commit Carol 'fix bug'
git tag v1.2.0-rc.1
git tag v1.9.0
commit 'Eve & Co' 'fix <script> & `tick` [link](https://example.com)'
git tag v2.0.0
head=$(git rev-parse HEAD)

git checkout -q -b side v1.1.0
commit Frank 'side work'
git tag v1.5.0
git checkout -q main

cat > "$RELEASE_LIST" <<'JSON'
[{"tag_name":"v1.0.0","draft":false,"prerelease":false,"published_at":"2025-01-01"},
 {"tag_name":"v1.1.0","draft":false,"prerelease":false,"published_at":"2025-01-02"}]
[{"tag_name":"v1.2.0-rc.1","draft":false,"prerelease":true,"published_at":"2025-01-03"},
 {"tag_name":"v1.5.0","draft":false,"prerelease":false,"published_at":"2025-01-04"},
 {"tag_name":"v1.9.0","draft":true,"prerelease":false,"published_at":"2025-01-05"},
 {"tag_name":"v2.0.0","draft":true,"prerelease":false},
 {"tag_name":"nightly","draft":false,"prerelease":false,"published_at":"2025-01-06"}]
JSON

notes=$(bash "$root/scripts/release-notes.sh" v2.0.0 https://example.com/o/r)
grep -qF 'fix bug (Carol)' <<< "$notes"
grep -qF 'fix &lt;script&gt; &amp; \`tick\` \[link\](https://example.com) (Eve &amp; Co)' <<< "$notes"
grep -qF "](https://example.com/o/r/commit/$head)" <<< "$notes"
[[ $(grep -c '^- \[' <<< "$notes") == 2 ]]
for absent in 'first commit' 'add feature' 'side work' '<script>'; do
  if grep -qF "$absent" <<< "$notes"; then
    echo "unexpected $absent in notes" >&2
    exit 1
  fi
done

echo '[]' > "$RELEASE_LIST"
notes=$(bash "$root/scripts/release-notes.sh" v2.0.0 https://example.com/o/r)
for present in 'first commit (Alice)' 'add feature (Bob)' 'fix bug (Carol)'; do
  grep -qF "$present" <<< "$notes"
done
[[ $(grep -c '^- \[' <<< "$notes") == 4 ]]

if bash "$root/scripts/release-notes.sh" v9.9.9 https://example.com/o/r >/dev/null 2>&1; then
  echo 'expected failure for unknown tag' >&2
  exit 1
fi

echo 'KVR release notes test passed'
