package initialize

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/ethermeta-org/ultimateAdmin/server/config"
	"github.com/ethermeta-org/ultimateAdmin/server/global"
	"github.com/ethermeta-org/ultimateAdmin/server/initialize/internal"
	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

const (
	sqliteDirPerm       os.FileMode = 0o700
	sqliteFilePerm      os.FileMode = 0o600
	sqliteMaxIdleConns              = 1
	sqliteMaxOpenConns              = 1
	sqliteBusyTimeoutMs             = 5000
)

func GormSqlite() (*gorm.DB, error) {
	return initSqliteDatabase(global.GVA_CONFIG.Sqlite)
}

func initSqliteDatabase(s config.Sqlite) (*gorm.DB, error) {
	if s.Dbname == "" {
		return nil, fmt.Errorf("sqlite dbname is empty")
	}
	dbPath := s.Dsn()
	if err := os.MkdirAll(filepath.Dir(dbPath), sqliteDirPerm); err != nil {
		return nil, fmt.Errorf("create sqlite dir: %w", err)
	}
	if err := os.Chmod(filepath.Dir(dbPath), sqliteDirPerm); err != nil {
		return nil, fmt.Errorf("chmod sqlite dir: %w", err)
	}
	// Pass per-connection pragmas in the DSN so any reconnected handle keeps WAL + busy_timeout + FK enforcement.
	dsn := fmt.Sprintf(
		"%s?_pragma=journal_mode(WAL)&_pragma=busy_timeout(%d)&_pragma=foreign_keys(1)&_pragma=synchronous(NORMAL)",
		dbPath, sqliteBusyTimeoutMs,
	)
	db, err := gorm.Open(sqlite.Open(dsn), internal.Gorm.Config(s.GeneralDB))
	if err != nil {
		return nil, fmt.Errorf("open sqlite %s: %w", dbPath, err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		return nil, fmt.Errorf("get sql.DB: %w", err)
	}
	// Single writer connection prevents SQLITE_BUSY under concurrent HTTP requests.
	sqlDB.SetMaxIdleConns(sqliteMaxIdleConns)
	sqlDB.SetMaxOpenConns(sqliteMaxOpenConns)
	if s.ConnMaxLifetime > 0 {
		sqlDB.SetConnMaxLifetime(time.Duration(s.ConnMaxLifetime) * time.Second)
	}
	if _, err := os.Stat(dbPath); err == nil {
		if err := os.Chmod(dbPath, sqliteFilePerm); err != nil {
			_ = sqlDB.Close()
			return nil, fmt.Errorf("chmod sqlite file: %w", err)
		}
	}
	return db, nil
}
