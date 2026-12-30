#!/usr/bin/env bash
# Re-record the hub contract fixtures from a running hub.
#   HUB_URL=https://hub.example SESSION=<hive_hub_user cookie> hack/record-hub-fixtures.sh
# Only contract_test.go depends on the fixture content.
# Output is pretty-printed JSON written to hack/fakehub/testdata/.
# Review the diff for private data before committing; the contract test
# (go test ./hack/fakehub) then pins Dibs' clients to the new shape.
set -euo pipefail
: "${HUB_URL:?set HUB_URL}" "${SESSION:?set SESSION to a valid hive_hub_user cookie}"
out="$(cd "$(dirname "$0")" && pwd)/fakehub/testdata"
curl -fsS "$HUB_URL/api/saas/dibs/repos" | jq . > "$out/dibs-repos.json"
curl -fsS -H "Cookie: hive_hub_user=$SESSION" "$HUB_URL/api/saas/whoami" | jq . > "$out/whoami.json"
echo "recorded fixtures in $out"
