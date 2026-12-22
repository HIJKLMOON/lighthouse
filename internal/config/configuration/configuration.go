package configuration

import "os"

// 默认值与本地开发保持一致；容器/部署时用环境变量覆盖。
var (
	dbUser     = envOrDefault("DB_USER", "mysql")
	dbPassword = envOrDefault("DB_PASSWORD", "database")
	dbAddr     = envOrDefault("DB_ADDR", "127.0.0.1:3306")
	dbName     = envOrDefault("DB_NAME", "lighthouse")
)

func envOrDefault(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
