#!/usr/bin/env bash
set -euo pipefail

root=$(mktemp -d)
export XDG_CONFIG_HOME="$root/config" XDG_DATA_HOME="$root/data"
unset KVR_DB
export KVR_ADMIN_PASSWORD="lunar blossom quartz velvet"
pid=""
stop() {
  if [[ -n "$pid" ]]; then
    kill "$pid" 2>/dev/null || true
    wait "$pid" || true
    pid=""
  fi
}
cleanup() {
  stop
  rm -rf "$root"
}
trap cleanup EXIT
start() {
  "${KVR_BIN:-./kvr}" -addr 127.0.0.1:0 2>"$root/log" &
  pid=$!
  for _ in {1..100}; do
    url=$(awk '/KVR at/ {print $NF}' "$root/log")
    if [[ -n "$url" ]] && curl -fs "$url/" > "$root/page"; then
      grep -q 'Key-Value Repeater' "$root/page"
      api login -c "$root/cookies" -d "$(jq -nc '{username:"admin",password:env.KVR_ADMIN_PASSWORD}')" | jq -e .admin >/dev/null
      return
    fi
    sleep .05
  done
  cat "$root/log" >&2
  exit 1
}
api() {
  curl -fsS -b "$root/cookies" -H 'Content-Type: application/json' "$url/api/$1" "${@:2}"
}

start
api cards | jq -e 'length == 8' >/dev/null
api stats | jq -e 'length==0' >/dev/null
id=$(api cards -d '{"term":"moon","translation":"księżyc"}' | jq -er .id)
api "cards/$id" -X PUT -d '{"term":"Moon","translation":"Księżyc"}' | jq -e '.term=="Moon"' >/dev/null
api "cards/$id/review" -d '{"rating":3}' | jq -e '.interval==3 and .reviews==1' >/dev/null
api stats | jq -e --argjson id "$id" '
  length == 1
  and (.[0] | keys == ["at", "cardId", "deckId", "rating"])
  and .[0].cardId == $id
  and .[0].rating == 3
  and (.[0].at | type == "number")
  and (.[0].at | floor) == .[0].at
' >/dev/null
api "cards/$id/review" -d '{"rating":1}' | jq -e '.interval==0 and .reviews==2' >/dev/null
api stats | jq -e --argjson id "$id" '
  length == 2
  and all(.[]; .cardId == $id)
  and [.[].rating] == [3, 1]
  and .[0].at <= .[1].at
' >/dev/null
api cards | jq -e --argjson id "$id" '
  length == 9
  and all(.[]; .id == $id or .reviews == 0)
' >/dev/null
original=$(api settings | jq -er .dbPath)
api settings/registration -X PUT -d '{"requireToken":true,"appToken":"smoke-invitation"}' |
  jq -e '.registration == {requireToken:true,tokenSet:true}' >/dev/null
next="$root/My Drive/review.db"
select_db() {
  api settings -X PUT -d "$(jq -nc --arg dbPath "$1" '{dbPath:$dbPath}')" | jq -e --arg p "$1" '.nextPath==$p' >/dev/null
  stop
  start
  api settings | jq -e --arg p "$1" '.dbPath==$p' >/dev/null
}
select_db "$next"
api cards | jq -e 'length==8' >/dev/null
api stats | jq -e 'length==0' >/dev/null
select_db "$original"
api registration | jq -e '. == {requireToken:true}' >/dev/null
api register -c "$root/guest" -d '{"username":"guest","password":"ocean marble orchid silver","appToken":"smoke-invitation"}' |
  jq -e '.username=="guest"' >/dev/null
curl -fsS -b "$root/guest" -H 'Content-Type: application/json' -X PUT "$url/api/password" \
  -d '{"currentPassword":"ocean marble orchid silver","newPassword":"copper lantern wild saffron"}'
api login -d '{"username":"guest","password":"copper lantern wild saffron"}' | jq -e '.username=="guest"' >/dev/null
api settings/registration -X PUT -d '{"requireToken":false}' |
  jq -e '.registration == {requireToken:false,tokenSet:true}' >/dev/null
api cards | jq -e 'any(.[]; .term=="Moon" and .reviews==2)' >/dev/null
api stats | jq -e --argjson id "$id" '
  length == 2
  and all(.[]; .cardId == $id)
' >/dev/null
api "cards/$id" -X DELETE
api cards | jq -e 'length==8' >/dev/null
api stats | jq -e --argjson id "$id" '
  length == 2
  and all(.[]; .cardId == $id and (keys == ["at", "cardId", "deckId", "rating"]))
' >/dev/null
if [[ ${KVR_BROWSER:-0} == 1 ]]; then
  node tests/study.cjs "$url" "$id"
fi
star=$(api cards -d '{"term":"Star","translation":"Gwiazda"}' | jq -er .id)
card_before=$(api cards | jq -cS --argjson id "$star" '.[] | select(.id == $id)')
code=$(curl -b "$root/cookies" -sS -o "$root/practice.json" -w '%{http_code}' \
  -H 'Content-Type: application/json' \
  "$url/api/cards/$star/practice" -d '{"rating":2,"practice":"weak"}')
[[ $code == 200 ]]
jq -e --argjson id "$star" '
  keys == ["at", "cardId", "deckId", "practice", "rating"]
  and .cardId == $id
  and .rating == 2
  and .practice == "weak"
  and (.at | type == "number")
  and (.at | floor) == .at
' "$root/practice.json" >/dev/null
api "cards/$star/practice" -d '{"rating":4,"practice":"all"}' | jq -e --argjson id "$star" '
  .cardId == $id and .rating == 4 and .practice == "all"
' >/dev/null
card_after=$(api cards | jq -cS --argjson id "$star" '.[] | select(.id == $id)')
[[ $card_before == "$card_after" ]]
api stats | jq -e --argjson id "$star" --argjson moon "$id" '
  [.[] | select(.cardId == $id)] as $bonus
  | ($bonus | length) == 2
  and [$bonus[].practice] == ["weak", "all"]
  and all($bonus[]; keys == ["at", "cardId", "deckId", "practice", "rating"])
  and ([.[] | select(.cardId == $moon)] | length) == 2
  and all(.[] | select(.cardId == $moon); has("practice") | not)
' >/dev/null
api "cards/$star" -X DELETE
api cards | jq -e 'length == 8' >/dev/null
api stats | jq -e --argjson id "$star" '
  [.[] | select(.cardId == $id)] | length == 2
' >/dev/null
echo 'KVR smoke test passed'
