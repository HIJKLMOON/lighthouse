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

// Connect 打开 MySQL 连接池，并 Ping 一次确认可用。
//
// sql.Open 只构造连接池对象，不会真的建立连接；
// 真正的「TCP 握手 → 鉴权 → 选择 database」发生在 Ping 或第一次查询时，
// 所以必须 Ping，否则错误的密码 / 不存在的库要等到第一条 SQL 才暴露。
func connect(ctx context.Context) (*sql.DB, error) {
	db, err := sql.Open("mysql", dsn())
	if err != nil {
		return nil, fmt.Errorf("初始化 mysql 连接池: %w", err)
	}

	// 连接池参数：不设置的话 max open 是无上限，容易把数据库打满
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

func UseConnect() {
	var ctx context.Context = context.Background()

	var databaseCtx, cancel = context.WithCancel(ctx)
	defer cancel()

	var db, _ = connect(databaseCtx)
	fmt.Println("数据库已连接", db)
	db.Close()
	fmt.Println("数据库已关闭", db)
}
