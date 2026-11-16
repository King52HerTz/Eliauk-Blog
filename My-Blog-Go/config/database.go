// Package config 数据库配置
package config

import (
	"fmt"
	"log"
	"my-blog-go/models"
	"time"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// DB 全局数据库连接
var DB *gorm.DB

// InitDB 初始化数据库连接
func InitDB() {
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		AppConfig.DBUser,
		AppConfig.DBPassword,
		AppConfig.DBHost,
		AppConfig.DBPort,
		AppConfig.DBName,
	)

	// 配置日志级别
	// DB_LOG_SQL=true 时显示所有SQL日志，否则只显示错误
	logLevel := logger.Silent
	if AppConfig.DBLogSQL {
		logLevel = logger.Info
	} else if AppConfig.Environment != "production" {
		logLevel = logger.Error // 开发环境默认只显示错误
	}

	var err error
	DB, err = gorm.Open(mysql.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logLevel),
		// 禁用默认事务（提升性能）
		SkipDefaultTransaction: true,
		// 预编译语句
		PrepareStmt: true,
	})
	if err != nil {
		log.Fatal("数据库连接失败:", err)
	}

	// 获取底层sql.DB对象进行连接池配置
	sqlDB, err := DB.DB()
	if err != nil {
		log.Fatal("获取数据库连接失败:", err)
	}

	// 设置连接池参数
	sqlDB.SetMaxIdleConns(10)           // 最大空闲连接数
	sqlDB.SetMaxOpenConns(100)          // 最大打开连接数
	sqlDB.SetConnMaxLifetime(time.Hour) // 连接最大存活时间

	log.Println("数据库连接成功")
	runSafeMigrations()
}

// runSafeMigrations 只创建新表或新增字段，不删除、重命名或重建历史业务表。
func runSafeMigrations() {
	if err := DB.AutoMigrate(
		&models.Moment{},
		&models.MomentLike{},
		&models.MomentComment{},
		&models.GardenStatus{},
		&models.GardenVisibility{},
	); err != nil {
		log.Fatal("业务数据表迁移失败:", err)
	}

	migrator := DB.Migrator()
	for _, field := range []string{"UserID", "ReviewStatus", "ReviewReason"} {
		if !migrator.HasColumn(&models.ResourcePath{}, field) {
			if err := migrator.AddColumn(&models.ResourcePath{}, field); err != nil {
				log.Fatal("友链审核字段迁移失败:", err)
			}
		}
	}

	// 现有友链属于站长已经发布的历史数据，迁移后保持可见。
	DB.Model(&models.ResourcePath{}).
		Where("review_status IS NULL OR review_status = ''").
		Update("review_status", "approved")

	// 仅撤回“四季庭院”这一版站名，不覆盖站长其他自定义名称。
	DB.Model(&models.WebInfo{}).
		Where("web_name = ?", "Eliauk 的四季庭院").
		Update("web_name", "Eliauk")
}
