package models

// User 用户结构体
type User struct {
	ID               int    `json:"id"`
	Username         string `json:"username"`
	Phone            string `json:"phone"`
	Password         string `json:"password"`
	Role             string `json:"role"`
	SecurityQuestion string `json:"security_question"`
	SecurityAnswer   string `json:"security_answer"`
	CreatedAt        string `json:"created_at"`
}

// Response 响应结构体
type Response struct {
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data"`
}
