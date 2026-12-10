package storage

import (
	"errors"

	"modernc.org/sqlite"
	sqlite3 "modernc.org/sqlite/lib"
)

// IsBusy reports whether err is SQLite's busy or locked condition: the
// transient state where another connection holds a lock the caller needs and
// retrying can succeed.
//
// It matches the driver's typed result code rather than the message text. The
// message is driver-internal and its wording has changed between modernc
// releases, so substring matching silently turns every retry loop into a hard
// failure once it does.
func IsBusy(err error) bool {
	var serr *sqlite.Error
	if !errors.As(err, &serr) {
		return false
	}
	return isBusyCode(serr.Code())
}

// isBusyCode reports whether a SQLite result code is a busy or locked
// condition, including the extended codes the driver returns for them.
func isBusyCode(code int) bool {
	switch code {
	case sqlite3.SQLITE_BUSY,
		sqlite3.SQLITE_BUSY_RECOVERY,
		sqlite3.SQLITE_BUSY_SNAPSHOT,
		sqlite3.SQLITE_BUSY_TIMEOUT,
		sqlite3.SQLITE_LOCKED,
		sqlite3.SQLITE_LOCKED_SHAREDCACHE,
		sqlite3.SQLITE_LOCKED_VTAB:
		return true
	}
	return false
}
