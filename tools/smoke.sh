#!/bin/sh
# Builds and starts ps5-auth/profile/friends/trophy/messaging on ports 18081-18085 with in-memory cores and
# drives one account through sign-in, profile, friends, presence, trophies and messaging.
# Usage: tools/smoke.sh   (binaries and logs go to internal protocol notes, or $SMOKE_DIR)
# ponytail: local end-to-end smoke across the five ps5 services with in-memory cores; no router, direct ports.
set -u
export PS5_DEV_MEMORY=1 PS5_TOKEN_KEY=0123456789abcdef0123456789abcdef PS5_LOG_LEVEL=warn PS5_TROPHY_INTERNAL_KEY=internal
INFRA=$(cd "$(dirname "$0")/../.." && pwd); D=${SMOKE_DIR:-$INFRA/../../../internal protocol notes}; mkdir -p "$D/bin" "$D/sets"; cp "$INFRA/ps5-trophy/sets/example.json" "$D/sets/"
for s in ps5-auth ps5-profile ps5-friends ps5-trophy ps5-messaging; do (cd "$INFRA/$s" && GOWORK=off go build -o "$D/bin/$s" ./cmd/$s) || exit 1; done
PS5_ADDR=:18081 PS5_DEV_ACCOUNT=dev@openpak.org:secret:1234567890123456:devplayer "$D/bin/ps5-auth" >"$D/auth.log" 2>&1 & 
PS5_ADDR=:18082 "$D/bin/ps5-profile" >"$D/profile.log" 2>&1 &
PS5_ADDR=:18083 "$D/bin/ps5-friends" >"$D/friends.log" 2>&1 &
PS5_ADDR=:18084 PS5_TROPHY_SETS_DIR="$D/sets" "$D/bin/ps5-trophy" >"$D/trophy.log" 2>&1 &
PS5_ADDR=:18085 "$D/bin/ps5-messaging" >"$D/messaging.log" 2>&1 &
trap 'kill $(jobs -p) 2>/dev/null' EXIT
sleep 1
A=http://127.0.0.1:18081
NPSSO=$(curl -s -u dev@openpak.org:secret $A/api/v1/ssocookie | python3 -c 'import sys,json;print(json.load(sys.stdin)["npsso"])')
LOC=$(curl -s -o /dev/null -w '%{redirect_url}' -b "npsso=$NPSSO" "$A/api/authz/v3/oauth/authorize?response_type=code&client_id=x&redirect_uri=com.playstation.PlayStationApp://redirect&scope=psn:mobile.v2.core%20psn:clientapp&access_type=offline")
CODE=$(printf '%s' "$LOC" | sed -n 's/.*[?&]code=\([^&]*\).*/\1/p')
TOK=$(curl -s -X POST $A/api/authz/v3/oauth/token -d "grant_type=authorization_code&code=$CODE&redirect_uri=com.playstation.PlayStationApp://redirect")
AT=$(printf '%s' "$TOK" | python3 -c 'import sys,json;print(json.load(sys.stdin)["access_token"])')
H="Authorization: Bearer $AT"
step() { printf '%-40s ' "$1"; shift; out=$(curl -s -w ' [%{http_code}]' -H "$H" "$@"); echo "$out" | tail -c 300; echo; }
echo "npsso ok, code ok, token: $(printf '%s' "$TOK" | head -c 120)"
step "auth token info" $A/api/authz/v3/oauth/token
step "profile me" http://127.0.0.1:18082/api/userProfile/v1/internal/users/me/profiles
step "profile by id" http://127.0.0.1:18082/api/userProfile/v1/internal/users/1234567890123456/profiles
step "friends list" http://127.0.0.1:18083/api/userProfile/v1/internal/users/me/friends
step "friend request" -X PUT http://127.0.0.1:18083/api/userProfile/v1/internal/users/me/friends/9999999999999999
step "presence" http://127.0.0.1:18083/api/userProfile/v1/internal/users/me/basicPresences
step "trophy titles" http://127.0.0.1:18084/api/trophy/v1/users/me/trophyTitles
step "trophy unlock" -X POST -H "X-OpenPak-Internal-Key: internal" -H 'Content-Type: application/json' -d '{"accountId":"1234567890123456","npCommunicationId":"NPWR00000_00","trophyId":1}' http://127.0.0.1:18084/internal/unlock
step "trophy summary" http://127.0.0.1:18084/api/trophy/v1/users/me/trophySummary
G=$(curl -s -H "$H" -X POST -H 'Content-Type: application/json' -d '{"invitees":[{"accountId":"9999999999999999"}]}' http://127.0.0.1:18085/api/gamingLoungeGroups/v1/groups); echo "group create: $G"
GID=$(printf '%s' "$G" | python3 -c 'import sys,json;d=json.load(sys.stdin);print(d["groupId"],d["mainThread"]["threadId"])')
set -- $GID
step "post message" -X POST -H 'Content-Type: application/json' -d '{"messageType":1,"body":"hi"}' http://127.0.0.1:18085/api/gamingLoungeGroups/v1/groups/$1/threads/$2/messages
step "list messages" http://127.0.0.1:18085/api/gamingLoungeGroups/v1/groups/$1/threads/$2/messages
