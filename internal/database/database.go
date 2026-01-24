package database

import (
	"FengHuoLun/internal/config"
	"database/sql"
	"fmt"
)

func InitiateDatabase(cfg config.DatabaseConfig) (*sql.DB, error) {
	var dataSourceName string
	var driverName string

	switch cfg.Driver {
	case "mysql":
		driverName = "mysql"
		dataSourceName = fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?parseTime=true",
			cfg.Username, cfg.Password, cfg.Host, cfg.Port, cfg.DBName)
	case "sqlite", "sqlite3":
		driverName = "sqlite"
		dataSourceName = cfg.Path
	default:
		return nil, fmt.Errorf("不支持的数据库驱动: %s", cfg.Driver)
	}

	database, err := sql.Open(driverName, dataSourceName)

	if err != nil {
		return nil, err
	}

	return database, nil
}
