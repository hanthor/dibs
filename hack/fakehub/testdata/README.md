# Hub contract fixtures

`dibs-repos.json` and `whoami.json` are the recorded responses of the hub's
`GET /api/saas/dibs/repos` and `GET /api/saas/whoami` (producer:
hivecommons/hive, `src/pkg/hub/saas.go`). fakehub serves the repos fixture, and
`contract_test.go` decodes both through Dibs' real hub clients, failing on
unknown keys and on a missing `repoID`, `hiveID` or `owner`. `description` and
`contributeURL` are optional because the hub omits them when empty.

**Status: not yet recorded.** Today both files are hand-written to the shape
the clients decode, so the gate checks Dibs against itself; recording from a
real hub is pending (tracked by #835). Re-record with
`hack/record-hub-fixtures.sh` against a hub build, and commit the diff only
after anonymising it: no real user, email, avatar or hive names.
