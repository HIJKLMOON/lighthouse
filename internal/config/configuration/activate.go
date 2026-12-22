package configuration

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/HIJKLMOON/lighthouse/internal/config/router"
	"github.com/gin-gonic/gin"
)

func Activate() {
	var db, dbErr = useConnect()
	if dbErr != nil {
		fmt.Printf("数据库连接失败：%v\n", dbErr)
		return
	}
	defer db.Close()

	fmt.Println("数据库连接成功")
	useWeb(db)
}

func useWeb(db *sql.DB) {
	var r *gin.Engine = gin.Default()
	router.UseRouter(r, db)
}

func useConnect() (*sql.DB, error) {
	var ctx context.Context = context.Background()

	var databaseCtx, databaseCancel = context.WithCancel(ctx)

	defer databaseCancel()

	var db, dbErr = connect(databaseCtx)
	if dbErr != nil {
		return nil, dbErr
	}
	return db, nil
}
