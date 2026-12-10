package storage

import (
	"context"
	"database/sql"
	"errors"
	"path/filepath"
	"testing"

	sqlite3 "modernc.org/sqlite/lib"
)

func TestIsBusyCode(t *testing.T) {
	busy := []int{
		sqlite3.SQLITE_BUSY,
		sqlite3.SQLITE_BUSY_RECOVERY,
		sqlite3.SQLITE_BUSY_SNAPSHOT,
		sqlite3.SQLITE_BUSY_TIMEOUT,
		sqlite3.SQLITE_LOCKED,
		sqlite3.SQLITE_LOCKED_SHAREDCACHE,
		sqlite3.SQLITE_LOCKED_VTAB,
	}
	for _, code := range busy {
		if !isBusyCode(code) {
			t.Errorf("isBusyCode(%d) = false, want true", code)
		}
	}
	notBusy := []int{sqlite3.SQLITE_OK, sqlite3.SQLITE_ERROR, sqlite3.SQLITE_IOERR, sqlite3.SQLITE_CONSTRAINT, 0}
	for _, code := range notBusy {
		if isBusyCode(code) {
			t.Errorf("isBusyCode(%d) = true, want false", code)
		}
	}
}

func TestIsBusy_NonDriverErrors(t *testing.T) {
	if IsBusy(nil) {
		t.Error("IsBusy(nil) = true, want false")
	}
	// The old substring check treated this as busy. Matching the typed code
	// instead means only the driver's own error counts.
	if IsBusy(errors.New("database is locked (5) (SQLITE_BUSY)")) {
		t.Error("IsBusy(plain message) = true, want false")
	}
}

// TestIsBusy_RealLockedDatabase holds a write lock on one connection and
// checks that a second connection's write is recognised, so the typed path is
// exercised against the driver rather than a hand-built error.
func TestIsBusy_RealLockedDatabase(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "busy.db")

	first, err := sql.Open(driverName, path+"?_pragma=busy_timeout(0)")
	if err != nil {
		t.Fatalf("open first: %v", err)
	}
	defer first.Close()
	if _, err := first.ExecContext(ctx, "CREATE TABLE t (x INTEGER)"); err != nil {
		t.Fatalf("create table: %v", err)
	}

	tx, err := first.BeginTx(ctx, nil)
	if err != nil {
		t.Fatalf("begin: %v", err)
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.ExecContext(ctx, "INSERT INTO t VALUES (1)"); err != nil {
		t.Fatalf("insert in held tx: %v", err)
	}

	second, err := sql.Open(driverName, path+"?_pragma=busy_timeout(0)")
	if err != nil {
		t.Fatalf("open second: %v", err)
	}
	defer second.Close()

	if _, err := second.ExecContext(ctx, "INSERT INTO t VALUES (2)"); err == nil {
		t.Skip("driver did not report a busy error; nothing to assert")
	} else if !IsBusy(err) {
		t.Fatalf("IsBusy(%v) = false, want true", err)
	}
}
