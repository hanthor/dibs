# Hub contract fixtures

`dibs-repos.json` and `whoami.json` are the recorded responses of the hub's
`GET /api/saas/dibs/repos` and `GET /api/saas/whoami` (producer:
hivecommons/hive, `src/pkg/hub/saas.go`). fakehub serves the repos fixture, and
`contract_test.go` decodes both through Dibs' real hub clients, failing on
unknown or missing fields and on `owner` != whoami `username`.

Re-record against a hub build with `hack/record-hub-fixtures.sh` whenever the
hub contract changes, and commit the diff. Until a recording has been run the
files are hand-written to the shape the clients decode, with identifiers
anonymised.
