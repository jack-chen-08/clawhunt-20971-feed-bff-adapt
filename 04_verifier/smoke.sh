#!/usr/bin/env bash
# 独立启动真实二进制（不经过 harness），确认端口可用、两端字段集不同、导出可用。
set -u
KIT="$(cd "$(dirname "$0")/.." && pwd)"
OUT="$KIT/evidence/smoke_run.txt"
{
  echo "# go: $(go version)"
  echo "# at: $(date -Iseconds)"
  echo "# 说明：本地 127.0.0.1 hatch 只做 GET，无任何对外 POST"
  for t in 03_reference 02_starter; do
    echo "## $t"
    (cd "$KIT/$t" && go build -o "/tmp/bff_$t" ./cmd/api) || { echo "build failed"; continue; }
    PORT=18099 "/tmp/bff_$t" >"/tmp/bff_$t.log" 2>&1 &
    pid=$!
    for i in 1 2 3 4 5 6 7 8 9 10; do
      code=$(curl -s -o /dev/null -w '%{http_code}' http://127.0.0.1:18099/healthz || true)
      [ "$code" = "200" ] && break
      sleep 0.3
    done
    echo "-- healthz: $code $(curl -s http://127.0.0.1:18099/healthz)"
    mb=$(curl -s -H 'X-Client-Tier: mobile' 'http://127.0.0.1:18099/api/v1/feed?size=50' -o /tmp/m20971.json -w '%{size_download}')
    db=$(curl -s 'http://127.0.0.1:18099/api/v1/feed?size=50' -o /tmp/d20971.json -w '%{size_download}')
    echo "-- mobile bytes: $mb | desktop bytes: $db"
    echo "-- mobile summary: $(python3 -c 'import json;d=json.load(open("/tmp/m20971.json"));print("keys="+str(sorted(d["items"][0].keys())),"item_count=",d["item_count"],"truncated=",d["truncated"],"next_offset=",d["next_offset"])' 2>/dev/null)"
    echo "-- desktop keys: $(python3 -c 'import json;d=json.load(open("/tmp/d20971.json"));print(sorted(d["items"][0].keys()))' 2>/dev/null)"
    echo "-- export txt: $(curl -s -o /dev/null -w '%{http_code} %{content_type} %{size_download}' 'http://127.0.0.1:18099/api/v1/feed/export?format=txt')"
    echo "-- gzip json: $(curl -s --compressed -H 'X-Client-Tier: mobile' -H 'Accept-Encoding: gzip' 'http://127.0.0.1:18099/api/v1/feed?size=50' -o /dev/null -w 'ce=%header{content-encoding} size=%{size_download}')"
    kill "$pid" 2>/dev/null
    wait "$pid" 2>/dev/null
    sleep 0.2
  done
} > "$OUT" 2>&1
cat "$OUT"
