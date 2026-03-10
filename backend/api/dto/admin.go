package dto

type UserListResponse struct {
	ID       uint   `json:"id"`
	Username string `json:"username"`
	Email    string `json:"email"`
	Role     string `json:"role"`
	Phone    string `json:"phone"`
	CreatedAt string `json:"created_at"`
}

type OrderListAdminQuery struct {
	Page     int    `form:"page"`
	Status   string `form:"status"`
	Keyword  string `form:"keyword"`
}

type AuditLogResponse struct {
	ID         uint   `json:"id"`
	UserID     uint   `json:"user_id"`
	Username   string `json:"username"`
	Action     string `json:"action"`
	Resource   string `json:"resource"`
	ResourceID uint   `json:"resource_id"`
	Details    string `json:"details"`
	IPAddress  string `json:"ip_address"`
	CreatedAt  string `json:"created_at"`
}

type AuditLogQuery struct {
	Page    int    `form:"page"`
	Action  string `form:"action"`
	UserID  uint   `form:"user_id"`
}

type ShipOrderRequest struct {
	Remark string `json:"remark"`
}
