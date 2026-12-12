package controllers

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"chainhome/models"
)

// HandleAddLease 处理添加租赁合约的请求
func HandleAddLease() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" {
			sendResponse(w, http.StatusMethodNotAllowed, "请求方法错误", nil)
			return
		}

		var lease models.Lease
		if err := json.NewDecoder(r.Body).Decode(&lease); err != nil {
			sendResponse(w, http.StatusBadRequest, "无效的请求参数: "+err.Error(), nil)
			return
		}

		// 检查申请是否存在
		var applicationExists bool
		err := database.QueryRow("SELECT EXISTS(SELECT 1 FROM rental_applications WHERE id = ?)", lease.ApplicationID).Scan(&applicationExists)
		if err != nil {
			sendResponse(w, http.StatusInternalServerError, "数据库查询失败", nil)
			return
		}
		if !applicationExists {
			sendResponse(w, http.StatusBadRequest, "租赁申请不存在", nil)
			return
		}

		// 检查房源是否存在
		var propertyExists bool
		err = database.QueryRow("SELECT EXISTS(SELECT 1 FROM properties WHERE id = ?)", lease.PropertyID).Scan(&propertyExists)
		if err != nil {
			sendResponse(w, http.StatusInternalServerError, "数据库查询失败", nil)
			return
		}
		if !propertyExists {
			sendResponse(w, http.StatusBadRequest, "房源不存在", nil)
			return
		}

		// 插入租赁合约
		result, err := database.Exec(
			"INSERT INTO leases (application_id, property_id, tenant_id, rent_amount, deposit_amount, lease_term, start_date, end_date, status, transaction_hash, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)",
			lease.ApplicationID, lease.PropertyID, lease.TenantID, lease.RentAmount, lease.DepositAmount, lease.LeaseTerm, lease.StartDate, lease.EndDate, lease.Status, lease.TransactionHash, time.Now(), time.Now(),
		)
		if err != nil {
			sendResponse(w, http.StatusInternalServerError, "创建租赁合约失败", nil)
			return
		}

		// 获取插入的ID
		id, err := result.LastInsertId()
		if err != nil {
			sendResponse(w, http.StatusInternalServerError, "获取租赁合约ID失败", nil)
			return
		}

		// 获取完整的租赁合约信息
		type LeaseWithDetails struct {
			models.Lease
			TenantUsername   string `json:"tenant_username"`
			TenantPhone      string `json:"tenant_phone"`
			PropertyTitle    string `json:"property_title"`
			LandlordWallet   string `json:"landlord_wallet"`
			LandlordUsername string `json:"landlord_username"`
			LeaseTerm        int    `json:"lease_term"`
		}

		var newLease LeaseWithDetails
		err = database.QueryRow(
			`
				SELECT l.id, l.application_id, l.property_id, l.tenant_id, l.rent_amount, l.deposit_amount, 
		       l.lease_term, l.start_date, l.end_date, l.status, l.transaction_hash, l.created_at, l.updated_at,
		       t.username as tenant_username,
		       t.phone as tenant_phone,
		       p.title as property_title,
				       p.blockchain_address as landlord_wallet,
				       pl.username as landlord_username
				FROM leases l
				LEFT JOIN users t ON l.tenant_id = t.id
				LEFT JOIN properties p ON l.property_id = p.id
				LEFT JOIN users pl ON p.landlord_id = pl.id
				WHERE l.id = ?
			`,
			id,
		).Scan(
			&newLease.ID, &newLease.ApplicationID, &newLease.PropertyID, &newLease.TenantID, &newLease.RentAmount, &newLease.DepositAmount, &newLease.LeaseTerm, &newLease.StartDate, &newLease.EndDate, &newLease.Status, &newLease.TransactionHash, &newLease.CreatedAt, &newLease.UpdatedAt,
			&newLease.TenantUsername, &newLease.TenantPhone, &newLease.PropertyTitle, &newLease.LandlordWallet, &newLease.LandlordUsername,
		)
		if err != nil {
			sendResponse(w, http.StatusInternalServerError, "获取租赁合约信息失败", nil)
			return
		}

		sendResponse(w, http.StatusOK, "创建租赁合约成功", newLease)
	}
}

// HandleGetLeases 处理获取租赁合约列表的请求
func HandleGetLeases() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" {
			sendResponse(w, http.StatusMethodNotAllowed, "请求方法错误", nil)
			return
		}

		status := r.URL.Query().Get("status")
		propertyID := r.URL.Query().Get("property_id")
		tenantID := r.URL.Query().Get("tenant_id")

		query := `
		SELECT l.id, l.application_id, l.property_id, l.tenant_id, l.rent_amount, l.deposit_amount, 
		       l.lease_term, l.start_date, l.end_date, l.status, l.transaction_hash, l.created_at, l.updated_at,
		       t.username as tenant_username,
		       t.phone as tenant_phone,
		       p.title as property_title,
		       p.blockchain_address as landlord_wallet,
		       pl.username as landlord_username
		FROM leases l
		LEFT JOIN users t ON l.tenant_id = t.id
		LEFT JOIN properties p ON l.property_id = p.id
		LEFT JOIN users pl ON p.landlord_id = pl.id
		WHERE 1=1
	`
		var args []interface{}

		if status != "" {
			query += " AND status = ?"
			args = append(args, status)
		}

		if propertyID != "" {
			query += " AND property_id = ?"
			args = append(args, propertyID)
		}

		if tenantID != "" {
			query += " AND tenant_id = ?"
			args = append(args, tenantID)
		}

		// 添加房东ID筛选
		landlordIDStr := r.URL.Query().Get("landlord_id")
		if landlordIDStr != "" {
			landlordID, err := strconv.Atoi(landlordIDStr)
			if err == nil && landlordID > 0 {
				query += " AND CAST(p.landlord_id AS SIGNED) = ?"
				args = append(args, landlordID)
			}
		}

		query += " ORDER BY created_at DESC"

		rows, err := database.Query(query, args...)
		if err != nil {
			sendResponse(w, http.StatusInternalServerError, "获取租赁合约列表失败", nil)
			return
		}
		defer rows.Close()

		type LeaseWithDetails struct {
			models.Lease
			TenantUsername   string `json:"tenant_username"`
			TenantPhone      string `json:"tenant_phone"`
			PropertyTitle    string `json:"property_title"`
			LandlordWallet   string `json:"landlord_wallet"`
			LandlordUsername string `json:"landlord_username"`
			LeaseTerm        int    `json:"lease_term"`
		}

		var leases []LeaseWithDetails
		for rows.Next() {
			var lease LeaseWithDetails
			err := rows.Scan(
				&lease.ID, &lease.ApplicationID, &lease.PropertyID, &lease.TenantID, &lease.RentAmount, &lease.DepositAmount,
				&lease.LeaseTerm, &lease.StartDate, &lease.EndDate, &lease.Status, &lease.TransactionHash, &lease.CreatedAt, &lease.UpdatedAt,
				&lease.TenantUsername, &lease.TenantPhone, &lease.PropertyTitle, &lease.LandlordWallet, &lease.LandlordUsername,
			)
			if err != nil {
				sendResponse(w, http.StatusInternalServerError, "解析租赁合约数据失败", nil)
				return
			}
			leases = append(leases, lease)
		}

		if err = rows.Err(); err != nil {
			sendResponse(w, http.StatusInternalServerError, "遍历租赁合约数据失败", nil)
			return
		}

		sendResponse(w, http.StatusOK, "获取租赁合约列表成功", leases)
	}
}

// HandleGetLease 处理获取单个租赁合约的请求
func HandleGetLease() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" {
			sendResponse(w, http.StatusMethodNotAllowed, "请求方法错误", nil)
			return
		}

		id := r.URL.Query().Get("id")
		if id == "" {
			sendResponse(w, http.StatusBadRequest, "缺少合约ID", nil)
			return
		}

		type LeaseWithDetails struct {
			models.Lease
			TenantUsername   string `json:"tenant_username"`
			TenantPhone      string `json:"tenant_phone"`
			PropertyTitle    string `json:"property_title"`
			LandlordWallet   string `json:"landlord_wallet"`
			LandlordUsername string `json:"landlord_username"`
			LeaseTerm        int    `json:"lease_term"`
		}

		var lease LeaseWithDetails
		err := database.QueryRow(
			`
				SELECT l.id, l.application_id, l.property_id, l.tenant_id, l.rent_amount, l.deposit_amount, 
		       l.lease_term, l.start_date, l.end_date, l.status, l.transaction_hash, l.created_at, l.updated_at,
		       t.username as tenant_username,
		       t.phone as tenant_phone,
		       p.title as property_title,
				       p.blockchain_address as landlord_wallet,
				       pl.username as landlord_username
				FROM leases l
				LEFT JOIN users t ON l.tenant_id = t.id
				LEFT JOIN properties p ON l.property_id = p.id
				LEFT JOIN users pl ON p.landlord_id = pl.id
				WHERE l.id = ?
			`,
			id,
		).Scan(
			&lease.ID, &lease.ApplicationID, &lease.PropertyID, &lease.TenantID, &lease.RentAmount, &lease.DepositAmount, &lease.LeaseTerm, &lease.StartDate, &lease.EndDate, &lease.Status, &lease.TransactionHash, &lease.CreatedAt, &lease.UpdatedAt,
			&lease.TenantUsername, &lease.TenantPhone, &lease.PropertyTitle, &lease.LandlordWallet, &lease.LandlordUsername,
		)

		if err == sql.ErrNoRows {
			sendResponse(w, http.StatusNotFound, "租赁合约不存在", nil)
			return
		} else if err != nil {
			sendResponse(w, http.StatusInternalServerError, "获取租赁合约失败", nil)
			return
		}

		sendResponse(w, http.StatusOK, "获取租赁合约成功", lease)
	}
}

// HandleUpdateLeaseStatus 处理更新租赁合约状态的请求
func HandleUpdateLeaseStatus() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" {
			sendResponse(w, http.StatusMethodNotAllowed, "请求方法错误", nil)
			return
		}

		var req struct {
			ID     int    `json:"id"`
			Status string `json:"status"`
		}

		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			sendResponse(w, http.StatusBadRequest, "无效的请求参数", nil)
			return
		}

		// 检查租赁合约是否存在
		var exists bool
		err := database.QueryRow("SELECT EXISTS(SELECT 1 FROM leases WHERE id = ?)", req.ID).Scan(&exists)
		if err != nil {
			sendResponse(w, http.StatusInternalServerError, "数据库查询失败", nil)
			return
		}
		if !exists {
			sendResponse(w, http.StatusBadRequest, "租赁合约不存在", nil)
			return
		}

		// 更新状态
		_, err = database.Exec(
			"UPDATE leases SET status = ?, updated_at = ? WHERE id = ?",
			req.Status, time.Now(), req.ID,
		)
		if err != nil {
			sendResponse(w, http.StatusInternalServerError, "更新租赁合约状态失败", nil)
			return
		}

		// 获取更新后的租赁合约信息
		type LeaseWithDetails struct {
			models.Lease
			TenantUsername   string `json:"tenant_username"`
			TenantPhone      string `json:"tenant_phone"`
			PropertyTitle    string `json:"property_title"`
			LandlordWallet   string `json:"landlord_wallet"`
			LandlordUsername string `json:"landlord_username"`
			LeaseTerm        int    `json:"lease_term"`
		}

		var updatedLease LeaseWithDetails
		err = database.QueryRow(
			`
				SELECT l.id, l.application_id, l.property_id, l.tenant_id, l.rent_amount, l.deposit_amount, 
		       l.lease_term, l.start_date, l.end_date, l.status, l.transaction_hash, l.created_at, l.updated_at,
		       t.username as tenant_username,
		       t.phone as tenant_phone,
		       p.title as property_title,
				       p.blockchain_address as landlord_wallet,
				       pl.username as landlord_username
				FROM leases l
				LEFT JOIN users t ON l.tenant_id = t.id
				LEFT JOIN properties p ON l.property_id = p.id
				LEFT JOIN users pl ON p.landlord_id = pl.id
				WHERE l.id = ?
			`,
			req.ID,
		).Scan(
			&updatedLease.ID, &updatedLease.ApplicationID, &updatedLease.PropertyID, &updatedLease.TenantID, &updatedLease.RentAmount, &updatedLease.DepositAmount, &updatedLease.LeaseTerm, &updatedLease.StartDate, &updatedLease.EndDate, &updatedLease.Status, &updatedLease.TransactionHash, &updatedLease.CreatedAt, &updatedLease.UpdatedAt,
			&updatedLease.TenantUsername, &updatedLease.TenantPhone, &updatedLease.PropertyTitle, &updatedLease.LandlordWallet, &updatedLease.LandlordUsername,
		)
		if err != nil {
			sendResponse(w, http.StatusInternalServerError, "获取更新后的租赁合约信息失败", nil)
			return
		}

		sendResponse(w, http.StatusOK, "更新租赁合约状态成功", updatedLease)
	}
}
