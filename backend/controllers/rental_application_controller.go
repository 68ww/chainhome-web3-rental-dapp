package controllers

import (
	"chainhome/models"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// HandleCreateRentalApplication 创建租赁申请
func HandleCreateRentalApplication(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		sendResponse(w, http.StatusMethodNotAllowed, "请求方法错误", nil)
		return
	}

	var application models.RentalApplication
	err := json.NewDecoder(r.Body).Decode(&application)
	if err != nil {
		sendResponse(w, http.StatusBadRequest, "请求参数错误", nil)
		return
	}

	// 验证必填字段
	if application.PropertyID <= 0 || application.TenantID <= 0 || application.LeaseTerm <= 0 || application.MoveInDate == "" {
		sendResponse(w, http.StatusBadRequest, "必填字段不能为空", nil)
		return
	}

	// 设置默认值
	application.Status = "pending"
	application.CreatedAt = time.Now()
	application.UpdatedAt = time.Now()

	// 插入数据库
	query := `
		INSERT INTO rental_applications (
			property_id, tenant_id, lease_term, move_in_date, notes, 
			status, data_hash, transaction_hash, created_at, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`

	result, err := database.Exec(
		query,
		application.PropertyID,
		application.TenantID,
		application.LeaseTerm,
		application.MoveInDate,
		application.Notes,
		application.Status,
		application.DataHash,
		application.TransactionHash,
		application.CreatedAt,
		application.UpdatedAt,
	)

	if err != nil {
		sendResponse(w, http.StatusInternalServerError, fmt.Sprintf("创建租赁申请失败: %v", err), nil)
		return
	}

	// 获取插入的ID
	id, err := result.LastInsertId()
	if err != nil {
		sendResponse(w, http.StatusInternalServerError, fmt.Sprintf("获取插入ID失败: %v", err), nil)
		return
	}

	application.ID = int(id)

	// 更新房源状态为"已出租"
	_, err = database.Exec(
		"UPDATE properties SET status = 'rented' WHERE id = ?",
		application.PropertyID,
	)

	if err != nil {
		sendResponse(w, http.StatusInternalServerError, fmt.Sprintf("更新房源状态失败: %v", err), nil)
		return
	}

	// 返回成功响应
	sendResponse(w, http.StatusOK, "创建租赁申请成功", application)
}

// HandleGetRentalApplications 获取所有租赁申请
func HandleGetRentalApplications(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" {
		sendResponse(w, http.StatusMethodNotAllowed, "请求方法错误", nil)
		return
	}

	// 获取状态筛选参数
	status := r.URL.Query().Get("status")

	query := `
		SELECT ra.id, ra.property_id, ra.tenant_id, ra.lease_term, ra.move_in_date, ra.notes, 
			ra.status, ra.data_hash, ra.transaction_hash, ra.created_at, ra.updated_at, 
			p.title as property_title, p.rent as property_rent, p.deposit as property_deposit, CAST(p.landlord_id AS SIGNED) as landlord_id,
			t.username as tenant_username,
			l.username as landlord_username
		FROM rental_applications ra
		LEFT JOIN properties p ON ra.property_id = p.id
		LEFT JOIN users t ON ra.tenant_id = t.id
		LEFT JOIN users l ON CAST(p.landlord_id AS SIGNED) = l.id
	`

	// 添加筛选条件
	var args []interface{}
	var conditions []string

	if status != "" && status != "all" {
		conditions = append(conditions, "ra.status = ?")
		args = append(args, status)
	}

	// 添加房东ID筛选
	landlordIDStr := r.URL.Query().Get("landlord_id")
	if landlordIDStr != "" {
		landlordID, err := strconv.Atoi(landlordIDStr)
		if err == nil && landlordID > 0 {
			conditions = append(conditions, "CAST(p.landlord_id AS SIGNED) = ?")
			args = append(args, landlordID)
		}
	}

	// 构建WHERE子句
	if len(conditions) > 0 {
		query += " WHERE " + strings.Join(conditions, " AND ")
	}

	rows, err := database.Query(query, args...)
	if err != nil {
		sendResponse(w, http.StatusInternalServerError, fmt.Sprintf("查询租赁申请失败: %v", err), nil)
		return
	}
	defer rows.Close()

	type ApplicationWithProperty struct {
		models.RentalApplication
		PropertyTitle    string  `json:"property_title"`
		PropertyRent     float64 `json:"property_rent"`
		PropertyDeposit  float64 `json:"property_deposit"`
		LandlordID       int     `json:"landlord_id"`
		TenantUsername   string  `json:"tenant_username"`
		LandlordUsername string  `json:"landlord_username"`
	}

	var applications []ApplicationWithProperty
	for rows.Next() {
		var application ApplicationWithProperty
		if err := rows.Scan(
			&application.ID,
			&application.PropertyID,
			&application.TenantID,
			&application.LeaseTerm,
			&application.MoveInDate,
			&application.Notes,
			&application.Status,
			&application.DataHash,
			&application.TransactionHash,
			&application.CreatedAt,
			&application.UpdatedAt,
			&application.PropertyTitle,
			&application.PropertyRent,
			&application.PropertyDeposit,
			&application.LandlordID,
			&application.TenantUsername,
			&application.LandlordUsername,
		); err != nil {
			sendResponse(w, http.StatusInternalServerError, fmt.Sprintf("解析租赁申请数据失败: %v", err), nil)
			return
		}
		applications = append(applications, application)
	}

	if err := rows.Err(); err != nil {
		sendResponse(w, http.StatusInternalServerError, fmt.Sprintf("遍历租赁申请数据失败: %v", err), nil)
		return
	}

	sendResponse(w, http.StatusOK, "获取租赁申请列表成功", applications)
}

// HandleGetRentalApplicationByID 根据ID获取租赁申请
func HandleGetRentalApplicationByID(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" {
		sendResponse(w, http.StatusMethodNotAllowed, "请求方法错误", nil)
		return
	}

	// 从URL中获取ID
	id := r.URL.Query().Get("id")
	if id == "" {
		sendResponse(w, http.StatusBadRequest, "缺少申请ID", nil)
		return
	}

	query := `
		SELECT ra.id, ra.property_id, ra.tenant_id, ra.lease_term, ra.move_in_date, ra.notes, 
			ra.status, ra.data_hash, ra.transaction_hash, ra.created_at, ra.updated_at, 
			p.title as property_title, p.rent as property_rent, p.deposit as property_deposit, CAST(p.landlord_id AS SIGNED) as landlord_id,
			t.username as tenant_username,
			l.username as landlord_username
		FROM rental_applications ra
		LEFT JOIN properties p ON ra.property_id = p.id
		LEFT JOIN users t ON ra.tenant_id = t.id
		LEFT JOIN users l ON CAST(p.landlord_id AS SIGNED) = l.id
		WHERE ra.id = ?
	`

	type ApplicationWithProperty struct {
		models.RentalApplication
		PropertyTitle    string  `json:"property_title"`
		PropertyRent     float64 `json:"property_rent"`
		PropertyDeposit  float64 `json:"property_deposit"`
		LandlordID       int     `json:"landlord_id"`
		TenantUsername   string  `json:"tenant_username"`
		LandlordUsername string  `json:"landlord_username"`
	}

	var application ApplicationWithProperty
	err := database.QueryRow(query, id).Scan(
		&application.ID,
		&application.PropertyID,
		&application.TenantID,
		&application.LeaseTerm,
		&application.MoveInDate,
		&application.Notes,
		&application.Status,
		&application.DataHash,
		&application.TransactionHash,
		&application.CreatedAt,
		&application.UpdatedAt,
		&application.PropertyTitle,
		&application.PropertyRent,
		&application.PropertyDeposit,
		&application.LandlordID,
		&application.TenantUsername,
		&application.LandlordUsername,
	)

	if err == sql.ErrNoRows {
		sendResponse(w, http.StatusNotFound, "租赁申请不存在", nil)
		return
	} else if err != nil {
		sendResponse(w, http.StatusInternalServerError, fmt.Sprintf("查询租赁申请失败: %v", err), nil)
		return
	}

	sendResponse(w, http.StatusOK, "获取租赁申请成功", application)
}

// HandleUpdateRentalApplicationStatus 更新租赁申请状态
func HandleUpdateRentalApplicationStatus(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		sendResponse(w, http.StatusMethodNotAllowed, "请求方法错误", nil)
		return
	}

	var request struct {
		ID     int    `json:"id"`
		Status string `json:"status"`
	}

	err := json.NewDecoder(r.Body).Decode(&request)
	if err != nil {
		sendResponse(w, http.StatusBadRequest, "请求参数错误", nil)
		return
	}

	// 验证参数
	if request.ID <= 0 || request.Status == "" {
		sendResponse(w, http.StatusBadRequest, "无效的申请ID或状态", nil)
		return
	}

	// 开始事务
	tx, err := database.Begin()
	if err != nil {
		sendResponse(w, http.StatusInternalServerError, fmt.Sprintf("开始事务失败: %v", err), nil)
		return
	}

	// 获取申请信息
	var application models.RentalApplication
	err = tx.QueryRow(
		"SELECT id, property_id, status FROM rental_applications WHERE id = ?",
		request.ID,
	).Scan(&application.ID, &application.PropertyID, &application.Status)

	if err == sql.ErrNoRows {
		tx.Rollback()
		sendResponse(w, http.StatusNotFound, "租赁申请不存在", nil)
		return
	} else if err != nil {
		tx.Rollback()
		sendResponse(w, http.StatusInternalServerError, fmt.Sprintf("查询租赁申请失败: %v", err), nil)
		return
	}

	// 更新申请状态
	_, err = tx.Exec(
		"UPDATE rental_applications SET status = ?, updated_at = ? WHERE id = ?",
		request.Status,
		time.Now(),
		request.ID,
	)

	if err != nil {
		tx.Rollback()
		sendResponse(w, http.StatusInternalServerError, fmt.Sprintf("更新租赁申请状态失败: %v", err), nil)
		return
	}

	// 根据申请状态更新房源状态
	var propertyStatus string
	switch request.Status {
	case "approved":
		propertyStatus = "rented"
	case "rejected", "cancelled":
		propertyStatus = "published"
	default:
		propertyStatus = "applied"
	}

	_, err = tx.Exec(
		"UPDATE properties SET status = ? WHERE id = ?",
		propertyStatus,
		application.PropertyID,
	)

	if err != nil {
		tx.Rollback()
		sendResponse(w, http.StatusInternalServerError, fmt.Sprintf("更新房源状态失败: %v", err), nil)
		return
	}

	// 提交事务
	if err := tx.Commit(); err != nil {
		sendResponse(w, http.StatusInternalServerError, fmt.Sprintf("提交事务失败: %v", err), nil)
		return
	}

	sendResponse(w, http.StatusOK, "更新租赁申请状态成功", nil)
}
