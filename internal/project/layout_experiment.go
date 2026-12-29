//go:build vt_history17

package project

// Disposable native benchmark only. Never claim a production database.
const (
	automatedIDColumn = "id,"
	automatedIDValue  = "?,"
	automatedIDWidth  = 1
	applicationID     = 0x56545031
	schemaVersion     = 17
	shortHistoryKey   = true
	automatedID       = "INTEGER NOT NULL UNIQUE CHECK(typeof(id)='integer' AND id>0)"
	automatedKey      = ", PRIMARY KEY(criterion_id,id)) WITHOUT ROWID"
)
