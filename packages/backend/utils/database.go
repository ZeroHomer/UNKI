package utils

import (
	"log"
	"github.com/unki/backend/config"
	"github.com/unki/backend/migrations"
	"github.com/jinzhu/gorm"
)

// InitDatabase 初始化数据库表结构
func InitDatabase() {
	db, err := config.GetDB()
	if err != nil {
		log.Fatal("数据库连接失败:", err)
	}
	defer db.Close()

	// 执行数据库迁移
	if err := migrations.Migrate(db); err != nil {
		log.Fatal("数据库迁移失败:", err)
	}

	log.Println("数据库初始化完成")
}

// GetDB 获取数据库连接
func GetDB() *gorm.DB {
	db, err := config.GetDB()
	if err != nil {
		log.Fatal("获取数据库连接失败:", err)
	}
	return db
}