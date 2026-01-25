package database

import (
	"FengHuoLun/internal/config"
	"FengHuoLun/internal/model"
	"fmt"

	"gorm.io/driver/mysql"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"gorm.io/gorm/logger"
)

func InitiateDatabase(cfg config.DatabaseConfig) (*gorm.DB, error) {
	var dialector gorm.Dialector

	switch cfg.Driver {
	case "mysql":
		dsn := fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?charset=utf8mb4&parseTime=True&loc=Local",
			cfg.Username, cfg.Password, cfg.Host, cfg.Port, cfg.DBName)
		dialector = mysql.Open(dsn)
	case "sqlite", "sqlite3":
		dialector = sqlite.Open(cfg.Path)
	default:
		return nil, fmt.Errorf("不支持的数据库驱动: %s", cfg.Driver)
	}

	db, err := gorm.Open(dialector, &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	})

	if err != nil {
		return nil, fmt.Errorf("无法连接数据库: %w", err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		return nil, fmt.Errorf("获取 sql.DB 失败: %w", err)
	}

	sqlDB.SetMaxOpenConns(cfg.MaxOpenConns)
	sqlDB.SetMaxIdleConns(cfg.MaxIdleConns)

	return db, nil
}

func AutoMigrateTables(db *gorm.DB) error {
	if db == nil {
		return fmt.Errorf("数据库连接实例不能为空")
	}

	err := db.AutoMigrate(&model.Response{})
	if err != nil {
		return fmt.Errorf("自动迁移 wanted_responses 表失败: %w", err)
	}

	if !db.Migrator().HasIndex(&model.Response{}, "idx_identity_number") {
		if err := db.Migrator().CreateIndex(&model.Response{}, "IdentityNumber"); err != nil {
			fmt.Printf("警告: 尝试为 IdentityNumber 创建唯一索引失败: %v\n", err)
		}
	}

	return nil
}

func UpsertResponse(db *gorm.DB, resp *model.Response) error {
	if db == nil {
		return fmt.Errorf("数据库连接实例不能为空")
	}

	return db.Clauses(clause.OnConflict{
		Columns: []clause.Column{{Name: "identity_number"}},
		DoUpdates: clause.AssignmentColumns([]string{
			"identity_region",
			"name",
			"level",
			"gender",
			"updated_at",
		}),
	}).Create(resp).Error
}
