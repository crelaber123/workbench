package database

import (
	"fmt"
	"strings"
	"sync"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"

	applog "workbench/server/util/logger"
)

var (
	db      *gorm.DB
	once    sync.Once
	initErr error
)

func Init(dsn string) error {
	once.Do(func() {
		masked := maskDSN(dsn)
		gdb, err := gorm.Open(mysql.Open(dsn), &gorm.Config{
			Logger: gormlogger.Default.LogMode(gormlogger.Warn),
		})
		if err != nil {
			initErr = fmt.Errorf("mysql open failed (%s): %w", masked, err)
			applog.Error("database init failed", "dsn", masked, "err", err)
			return
		}
		db = gdb
		applog.Info("database connected", "dsn", masked)
	})
	return initErr
}

func DB() *gorm.DB {
	return db
}

// Ready reports whether Init succeeded and a connection is available.
func Ready() bool {
	return db != nil
}

func maskDSN(dsn string) string {
	at := strings.Index(dsn, "@")
	if at < 0 {
		return dsn
	}
	cred := dsn[:at]
	rest := dsn[at:]
	if i := strings.Index(cred, ":"); i >= 0 {
		return cred[:i+1] + "***" + rest
	}
	return dsn
}
