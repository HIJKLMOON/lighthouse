package configuration

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	_ "github.com/go-sql-driver/mysql"
)

// dsn 拼出驱动需要的「数据源名称」
//
//	用户名:密码@tcp(主机:端口)/库名?参数
func dsn() string {
	return fmt.Sprintf(
		"%s:%s@tcp(%s)/%s?charset=utf8mb4&parseTime=true&loc=Local&timeout=5s",
		dbUser, dbPassword, dbAddr, dbName,
	)
}

func connect(ctx context.Context) (*sql.DB, error) {
	db, err := sql.Open("mysql", dsn())
	if err != nil {
		return nil, fmt.Errorf("初始化 mysql 连接池: %w", err)
	}

	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(25)
	db.SetConnMaxLifetime(5 * time.Minute)
	db.SetConnMaxIdleTime(time.Minute)

	if err := db.PingContext(ctx); err != nil {
		db.Close()
		return nil, fmt.Errorf("连接 mysql 失败: %w", err)
	}

	return db, nil
}
