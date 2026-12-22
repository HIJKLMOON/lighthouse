package phone

// CreateRequest 新增手机信息的请求参数
//
// price 用 JSON number 接收，写库前再格式化成两位小数的字符串，
// 避免浮点数直接写 DECIMAL 时出现精度问题。
type CreateRequest struct {
	SerialNo    string  `json:"serial_no" binding:"required,max=64"`
	Brand       string  `json:"brand" binding:"max=32"`
	ModelName   string  `json:"model_name" binding:"required,max=64"`
	PhoneType   string  `json:"phone_type" binding:"required,max=32"`
	OSVersion   string  `json:"os_version" binding:"max=64"`
	Color       string  `json:"color" binding:"max=32"`
	StorageGB   uint16  `json:"storage_gb"`
	RAMGB       uint16  `json:"ram_gb"`
	Price       float64 `json:"price" binding:"gte=0"`
	OwnerID     *int64  `json:"owner_id"`
	OwnerName   string  `json:"owner_name" binding:"max=64"`
	Status      *int8   `json:"status"`
	PurchasedAt string  `json:"purchased_at"` // 2006-01-02，可选
	Remark      string  `json:"remark" binding:"max=255"`
}
