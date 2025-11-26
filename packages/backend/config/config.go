package config

import (
	"fmt"
	"log"
	"os"

	"github.com/jinzhu/gorm"
	_ "github.com/jinzhu/gorm/dialects/mysql"
	_ "github.com/jinzhu/gorm/dialects/postgres"
)

// Config 应用配置
type Config struct {
	Server ServerConfig
	Database DatabaseConfig
	JWT JWTConfig
	Redis RedisConfig
}

// ServerConfig 服务器配置
type ServerConfig struct {
	Port string
	Env  string
}

// DatabaseConfig 数据库配置
type DatabaseConfig struct {
	Driver   string
	Host     string
	Port     string
	Username string
	Password string
	Database string
	SSLMode  string
}

// JWTConfig JWT配置
type JWTConfig struct {
	Secret string
	Expire int64
}

// RedisConfig Redis配置
type RedisConfig struct {
	Addr     string
	Password string
	DB       int
}

// C 全局配置实例
var C *Config

// Init 初始化配置
func Init() {
	C = &Config{
		Server: ServerConfig{
			Port: getEnvOrDefault("PORT", "8080"),
			Env:  getEnvOrDefault("ENV", "development"),
		},
		Database: DatabaseConfig{
			Driver:   getEnvOrDefault("DB_DRIVER", "mysql"),
			Host:     getEnvOrDefault("DB_HOST", "localhost"),
			Port:     getEnvOrDefault("DB_PORT", "3306"),
			Username: getEnvOrDefault("DB_USER", "root"),
			Password: getEnvOrDefault("DB_PASSWORD", ""),
			Database: getEnvOrDefault("DB_NAME", "unki"),
			SSLMode:  getEnvOrDefault("DB_SSL_MODE", "disable"),
		},
		JWT: JWTConfig{
			Secret: getEnvOrDefault("JWT_SECRET", "unki_secret_key"),
			Expire: 7 * 24 * 3600, // 7天
		},
		Redis: RedisConfig{
			Addr:     getEnvOrDefault("REDIS_ADDR", "localhost:6379"),
			Password: getEnvOrDefault("REDIS_PASSWORD", ""),
			DB:       0,
		},
	}
}

// getEnvOrDefault 获取环境变量，如果不存在则返回默认值
func getEnvOrDefault(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

// GetDB 获取数据库连接
func GetDB() (*gorm.DB, error) {
	dbConfig := C.Database
	var db *gorm.DB
	var err error

	switch dbConfig.Driver {
	case "mysql":
		dsn := dbConfig.Username + ":" + dbConfig.Password + "@tcp(" + dbConfig.Host + ":" + dbConfig.Port + ")/" + dbConfig.Database + "?charset=utf8mb4&parseTime=True&loc=Local"
		db, err = gorm.Open("mysql", dsn)
	case "postgres":
		dsn := "host=" + dbConfig.Host + " port=" + dbConfig.Port + " user=" + dbConfig.Username + " dbname=" + dbConfig.Database + " password=" + dbConfig.Password + " sslmode=" + dbConfig.SSLMode
		db, err = gorm.Open("postgres", dsn)
	default:
		return nil, logError("Unsupported database driver: " + dbConfig.Driver)
	}

	if err != nil {
		return nil, logError("Failed to connect to database: " + err.Error())
	}

	// 设置连接池
	db.DB().SetMaxIdleConns(10)
	db.DB().SetMaxOpenConns(100)

	return db, nil
}

// logError 记录错误日志并返回错误
func logError(msg string) error {
	log.Printf("Error: %s", msg)
	return fmt.Errorf(msg)
}