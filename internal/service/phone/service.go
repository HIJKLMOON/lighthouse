package phone

import (
	"database/sql"
	"errors"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/go-sql-driver/mysql"
)

const insertSQL = `
INSERT INTO phone (
	serial_no, brand, model_name, phone_type, os_version, color,
	storage_gb, ram_gb, price, owner_id, owner_name, status, purchased_at, remark
) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`

// CreateHandler 新增一条手机信息
//
// POST /phone
func CreateHandler(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req CreateRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "参数错误：" + err.Error()})
			return
		}

		if req.Status != nil && (*req.Status < 1 || *req.Status > 4) {
			c.JSON(http.StatusBadRequest, gin.H{"error": "status 只能是 1 在用、2 闲置、3 维修、4 报废"})
			return
		}

		// nil 会作为 NULL 写入 purchased_at
		var purchasedAt any
		if req.PurchasedAt != "" {
			t, err := time.Parse(time.DateOnly, req.PurchasedAt)
			if err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"error": "purchased_at 格式应为 YYYY-MM-DD"})
				return
			}
			purchasedAt = t
		}

		var status int8 = 1 // 不传时默认「在用」
		if req.Status != nil {
			status = *req.Status
		}

		result, err := db.ExecContext(c.Request.Context(), insertSQL,
			req.SerialNo,
			req.Brand,
			req.ModelName,
			req.PhoneType,
			req.OSVersion,
			req.Color,
			req.StorageGB,
			req.RAMGB,
			fmt.Sprintf("%.2f", req.Price),
			req.OwnerID,
			req.OwnerName,
			status,
			purchasedAt,
			req.Remark,
		)
		if err != nil {
			log.Printf("phone: insert failed: %v", err)

			var mysqlErr *mysql.MySQLError
			if errors.As(err, &mysqlErr) {
				switch mysqlErr.Number {
				case 1062: // 唯一键冲突
					c.JSON(http.StatusConflict, gin.H{"error": "序列号已存在"})
					return
				case 1452: // 外键约束失败
					c.JSON(http.StatusBadRequest, gin.H{"error": "owner_id 对应的用户不存在"})
					return
				}
			}

			c.JSON(http.StatusInternalServerError, gin.H{"error": "新增手机信息失败"})
			return
		}

		id, err := result.LastInsertId()
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "获取新增 id 失败"})
			return
		}

		c.JSON(http.StatusCreated, gin.H{
			"message": "新增成功",
			"id":      id,
		})
	}
}
