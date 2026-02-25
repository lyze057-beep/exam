package db

import (
	domain "6/work/exam/internal/basic/domain"
	"6/work/exam/internal/framwork/config"
	"fmt"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

var DB *gorm.DB

func InitMysql(cfg *config.Mysql) {
	var err error
	// refer https://github.com/go-sql-driver/mysql#dsn-data-source-name for details
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%d)/exam?charset=utf8mb4&parseTime=True&loc=Local",
		cfg.User, cfg.Password, cfg.Host, cfg.Port)
	DB, err = gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		panic(err)
	}
	fmt.Println("mysql init success")

	// 自动迁移 domain 模型到数据库（会创建缺失的表/字段）
	if err := DB.AutoMigrate(&domain.Order{}); err != nil {
		panic(fmt.Errorf("auto migrate failed: %w", err))
	}
}
