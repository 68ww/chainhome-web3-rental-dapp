package controllers

import (
	"chainhome/models"
	"database/sql"
	"encoding/json"
	"net/http"
)

// 全局变量
var database *sql.DB

// SetDatabase 设置数据库连接
func SetDatabase(db *sql.DB) {
	database = db
}

// HandleIndex 处理首页请求
func HandleIndex(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("服务器运行在8080端口，数据库连接成功！"))
}

// HandleRegister 处理注册请求
func HandleRegister(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		sendResponse(w, http.StatusMethodNotAllowed, "请求方法错误", nil)
		return
	}

	var user models.User
	err := json.NewDecoder(r.Body).Decode(&user)
	if err != nil {
		sendResponse(w, http.StatusBadRequest, "请求参数错误", nil)
		return
	}

	// 检查用户名是否已存在
	var count int
	err = database.QueryRow("SELECT COUNT(*) FROM users WHERE username = ?", user.Username).Scan(&count)
	if err != nil {
		sendResponse(w, http.StatusInternalServerError, "数据库查询失败", nil)
		return
	}
	if count > 0 {
		sendResponse(w, http.StatusBadRequest, "用户名已存在", nil)
		return
	}

	// 检查手机号是否已存在
	err = database.QueryRow("SELECT COUNT(*) FROM users WHERE phone = ?", user.Phone).Scan(&count)
	if err != nil {
		sendResponse(w, http.StatusInternalServerError, "数据库查询失败", nil)
		return
	}
	if count > 0 {
		sendResponse(w, http.StatusBadRequest, "手机号已存在", nil)
		return
	}

	// 插入新用户
	_, err = database.Exec(
		"INSERT INTO users (username, phone, password, role, security_question, security_answer) VALUES (?, ?, ?, ?, ?, ?)",
		user.Username, user.Phone, user.Password, user.Role, user.SecurityQuestion, user.SecurityAnswer,
	)
	if err != nil {
		sendResponse(w, http.StatusInternalServerError, "注册失败", nil)
		return
	}

	sendResponse(w, http.StatusOK, "注册成功", nil)
}

// HandleLogin 处理登录请求
func HandleLogin(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		sendResponse(w, http.StatusMethodNotAllowed, "请求方法错误", nil)
		return
	}

	var loginData struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}

	err := json.NewDecoder(r.Body).Decode(&loginData)
	if err != nil {
		sendResponse(w, http.StatusBadRequest, "请求参数错误", nil)
		return
	}

	var user models.User
	err = database.QueryRow(
		"SELECT id, username, phone, role FROM users WHERE (username = ? OR phone = ?) AND password = ?",
		loginData.Username, loginData.Username, loginData.Password,
	).Scan(&user.ID, &user.Username, &user.Phone, &user.Role)

	if err != nil {
		sendResponse(w, http.StatusUnauthorized, "用户名或密码错误", nil)
		return
	}

	sendResponse(w, http.StatusOK, "登录成功", user)
}

// HandleForgotPassword 处理找回密码请求
func HandleForgotPassword(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		sendResponse(w, http.StatusMethodNotAllowed, "请求方法错误", nil)
		return
	}

	var forgotData struct {
		Username         string `json:"username"`
		SecurityQuestion string `json:"security_question"`
		SecurityAnswer   string `json:"security_answer"`
		NewPassword      string `json:"new_password"`
	}

	err := json.NewDecoder(r.Body).Decode(&forgotData)
	if err != nil {
		sendResponse(w, http.StatusBadRequest, "请求参数错误", nil)
		return
	}

	// 查找用户
	var userID int
	var dbSecurityAnswer string
	err = database.QueryRow(
		"SELECT id, security_answer FROM users WHERE username = ? OR phone = ?",
		forgotData.Username, forgotData.Username,
	).Scan(&userID, &dbSecurityAnswer)

	if err != nil {
		sendResponse(w, http.StatusBadRequest, "用户不存在", nil)
		return
	}

	// 验证安全问题答案
	if dbSecurityAnswer != forgotData.SecurityAnswer {
		sendResponse(w, http.StatusBadRequest, "安全问题答案错误", nil)
		return
	}

	// 更新密码
	_, err = database.Exec(
		"UPDATE users SET password = ? WHERE id = ?",
		forgotData.NewPassword, userID,
	)

	if err != nil {
		sendResponse(w, http.StatusInternalServerError, "密码重置失败", nil)
		return
	}

	sendResponse(w, http.StatusOK, "密码重置成功", nil)
}

// HandleGetUsers 处理获取用户列表请求
func HandleGetUsers(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" {
		sendResponse(w, http.StatusMethodNotAllowed, "请求方法错误", nil)
		return
	}

	// 查询所有用户，排除管理员角色
	rows, err := database.Query("SELECT id, username, phone, role, created_at FROM users WHERE role != 'admin'")
	if err != nil {
		sendResponse(w, http.StatusInternalServerError, "获取用户列表失败", nil)
		return
	}
	defer rows.Close()

	var users []models.User
	for rows.Next() {
		var user models.User
		err := rows.Scan(&user.ID, &user.Username, &user.Phone, &user.Role, &user.CreatedAt)
		if err != nil {
			sendResponse(w, http.StatusInternalServerError, "解析用户数据失败", nil)
			return
		}
		users = append(users, user)
	}

	sendResponse(w, http.StatusOK, "获取用户列表成功", users)
}

// HandleUpdateUser 处理更新用户请求
func HandleUpdateUser(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		sendResponse(w, http.StatusMethodNotAllowed, "请求方法错误", nil)
		return
	}

	var user models.User
	err := json.NewDecoder(r.Body).Decode(&user)
	if err != nil {
		sendResponse(w, http.StatusBadRequest, "请求参数错误", nil)
		return
	}

	// 验证必填字段
	if user.ID <= 0 || user.Username == "" || user.Phone == "" || user.Role == "" {
		sendResponse(w, http.StatusBadRequest, "必填字段不能为空", nil)
		return
	}

	// 检查用户名是否已被其他用户注册
	var count int
	err = database.QueryRow("SELECT COUNT(*) FROM users WHERE username = ? AND id != ?", user.Username, user.ID).Scan(&count)
	if err != nil {
		sendResponse(w, http.StatusInternalServerError, "数据库查询失败", nil)
		return
	}
	if count > 0 {
		sendResponse(w, http.StatusBadRequest, "用户名已被注册", nil)
		return
	}

	// 检查手机号是否已被其他用户注册
	err = database.QueryRow("SELECT COUNT(*) FROM users WHERE phone = ? AND id != ?", user.Phone, user.ID).Scan(&count)
	if err != nil {
		sendResponse(w, http.StatusInternalServerError, "数据库查询失败", nil)
		return
	}
	if count > 0 {
		sendResponse(w, http.StatusBadRequest, "手机号已被注册", nil)
		return
	}

	// 更新用户信息（不更新角色）
	_, err = database.Exec(
		"UPDATE users SET username = ?, phone = ? WHERE id = ?",
		user.Username, user.Phone, user.ID,
	)
	if err != nil {
		sendResponse(w, http.StatusInternalServerError, "更新用户失败", nil)
		return
	}

	sendResponse(w, http.StatusOK, "更新用户成功", nil)
}

// HandleDeleteUser 处理删除用户请求
func HandleDeleteUser(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		sendResponse(w, http.StatusMethodNotAllowed, "请求方法错误", nil)
		return
	}

	var request struct {
		ID       int    `json:"id"`
		Password string `json:"password"`
	}
	err := json.NewDecoder(r.Body).Decode(&request)
	if err != nil {
		sendResponse(w, http.StatusBadRequest, "请求参数错误", nil)
		return
	}

	// 验证ID
	if request.ID <= 0 {
		sendResponse(w, http.StatusBadRequest, "用户ID不能为空", nil)
		return
	}

	// 检查数据库连接
	if database == nil {
		sendResponse(w, http.StatusInternalServerError, "数据库连接失败", nil)
		return
	}

	// 获取用户信息
	var user models.User
	var password string
	err = database.QueryRow("SELECT id, role, password FROM users WHERE id = ?", request.ID).Scan(&user.ID, &user.Role, &password)
	if err != nil {
		if err == sql.ErrNoRows {
			sendResponse(w, http.StatusBadRequest, "用户不存在", nil)
			return
		}
		sendResponse(w, http.StatusInternalServerError, "获取用户信息失败: "+err.Error(), nil)
		return
	}

	// 验证密码（只有当提供了密码时才验证，用于注销账号）
	if request.Password != "" && password != request.Password {
		sendResponse(w, http.StatusBadRequest, "密码错误", nil)
		return
	}

	// 检查用户是否有相关数据
	if user.Role == "landlord" {
		// 检查房东是否有待审核、已发布或已出租状态的房源
		var propertyCount int
		err = database.QueryRow(
			"SELECT COUNT(*) FROM properties WHERE landlord_id = ? AND status IN ('pending', 'published', 'rented')",
			request.ID,
		).Scan(&propertyCount)
		// 如果查询失败，将计数设为0，继续执行
		if err != nil {
			propertyCount = 0
		}
		if propertyCount > 0 {
			sendResponse(w, http.StatusBadRequest, "该用户有未处理的房源，无法删除", nil)
			return
		}

		// 检查房东是否有待审核的租赁申请
		var applicationCount int
		err = database.QueryRow(
			"SELECT COUNT(*) FROM rental_applications WHERE landlord_id = ? AND status = 'pending'",
			request.ID,
		).Scan(&applicationCount)
		// 如果查询失败，将计数设为0，继续执行
		if err != nil {
			applicationCount = 0
		}
		if applicationCount > 0 {
			sendResponse(w, http.StatusBadRequest, "该用户有待审核的租赁申请，无法删除", nil)
			return
		}

		// 检查房东是否有租赁合同
		var contractCount int
		err = database.QueryRow(
			"SELECT COUNT(*) FROM leases l JOIN properties p ON l.property_id = p.id WHERE p.landlord_id = ? AND l.status IN ('pending', 'active')",
			request.ID,
		).Scan(&contractCount)
		// 如果查询失败，将计数设为0，继续执行
		if err != nil {
			contractCount = 0
		}
		if contractCount > 0 {
			sendResponse(w, http.StatusBadRequest, "该用户有租赁合同，无法删除", nil)
			return
		}
	} else if user.Role == "tenant" {
		// 检查租客是否有待审核的租赁申请
		var applicationCount int
		err = database.QueryRow(
			"SELECT COUNT(*) FROM rental_applications WHERE tenant_id = ? AND status = 'pending'",
			request.ID,
		).Scan(&applicationCount)
		// 如果查询失败，将计数设为0，继续执行
		if err != nil {
			applicationCount = 0
		}
		if applicationCount > 0 {
			sendResponse(w, http.StatusBadRequest, "该用户有待审核的租赁申请，无法删除", nil)
			return
		}

		// 检查租客是否有租赁合同
		var contractCount int
		err = database.QueryRow(
			"SELECT COUNT(*) FROM leases WHERE tenant_id = ? AND status IN ('pending', 'active')",
			request.ID,
		).Scan(&contractCount)
		// 如果查询失败，将计数设为0，继续执行
		if err != nil {
			contractCount = 0
		}
		if contractCount > 0 {
			sendResponse(w, http.StatusBadRequest, "该用户有租赁合同，无法删除", nil)
			return
		}
	}

	// 执行删除操作
	_, err = database.Exec("DELETE FROM users WHERE id = ?", request.ID)
	if err != nil {
		sendResponse(w, http.StatusInternalServerError, "删除用户失败: "+err.Error(), nil)
		return
	}

	sendResponse(w, http.StatusOK, "删除用户成功", nil)
}

// HandleChangePassword 处理修改密码请求
func HandleChangePassword(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		sendResponse(w, http.StatusMethodNotAllowed, "请求方法错误", nil)
		return
	}

	var request struct {
		ID          int    `json:"id"`
		OldPassword string `json:"oldPassword"`
		NewPassword string `json:"newPassword"`
	}
	err := json.NewDecoder(r.Body).Decode(&request)
	if err != nil {
		sendResponse(w, http.StatusBadRequest, "请求参数错误", nil)
		return
	}

	// 验证参数
	if request.ID <= 0 {
		sendResponse(w, http.StatusBadRequest, "用户ID不能为空", nil)
		return
	}
	if request.OldPassword == "" {
		sendResponse(w, http.StatusBadRequest, "旧密码不能为空", nil)
		return
	}
	if request.NewPassword == "" {
		sendResponse(w, http.StatusBadRequest, "新密码不能为空", nil)
		return
	}

	// 检查数据库连接
	if database == nil {
		sendResponse(w, http.StatusInternalServerError, "数据库连接失败", nil)
		return
	}

	// 获取用户信息
	var password string
	err = database.QueryRow("SELECT password FROM users WHERE id = ?", request.ID).Scan(&password)
	if err != nil {
		if err == sql.ErrNoRows {
			sendResponse(w, http.StatusBadRequest, "用户不存在", nil)
			return
		}
		sendResponse(w, http.StatusInternalServerError, "获取用户信息失败: "+err.Error(), nil)
		return
	}

	// 验证旧密码
	if password != request.OldPassword {
		sendResponse(w, http.StatusBadRequest, "旧密码错误", nil)
		return
	}

	// 更新密码
	_, err = database.Exec("UPDATE users SET password = ? WHERE id = ?", request.NewPassword, request.ID)
	if err != nil {
		sendResponse(w, http.StatusInternalServerError, "修改密码失败: "+err.Error(), nil)
		return
	}

	sendResponse(w, http.StatusOK, "修改密码成功", nil)
}

// sendResponse 发送响应
func sendResponse(w http.ResponseWriter, code int, message string, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(models.Response{
		Code:    code,
		Message: message,
		Data:    data,
	})
}
