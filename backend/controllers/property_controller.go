package controllers

import (
	"chainhome/models"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
)

// HandleAddProperty 处理添加房源请求
func HandleAddProperty(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		sendResponse(w, http.StatusMethodNotAllowed, "请求方法错误", nil)
		return
	}

	var property models.Property
	err := json.NewDecoder(r.Body).Decode(&property)
	if err != nil {
		sendResponse(w, http.StatusBadRequest, "请求参数错误", nil)
		return
	}

	// 验证必填字段
	if property.Title == "" || property.Area == "" || property.Address == "" || property.Description == "" ||
		property.HouseType == "" || property.AreaSize <= 0 || property.Direction == "" ||
		property.Decoration == "" || property.Rent <= 0 || property.Deposit <= 0 ||
		property.LandlordID <= 0 || property.BlockchainAddress == "" {
		sendResponse(w, http.StatusBadRequest, "必填字段不能为空", nil)
		return
	}

	// 计算数据哈希（核心信息）
	dataToHash := property.Title + property.Area + property.Address + property.HouseType +
		strconv.FormatFloat(property.AreaSize, 'f', 2, 64) + property.Direction +
		property.Decoration + strconv.FormatFloat(property.Rent, 'f', 2, 64) +
		strconv.FormatFloat(property.Deposit, 'f', 2, 64) +
		strconv.Itoa(property.LandlordID) + property.BlockchainAddress
	hash := sha256.Sum256([]byte(dataToHash))
	property.DataHash = hex.EncodeToString(hash[:])

	// 暂时设置交易哈希为null，实际项目中需要调用智能合约获取
	property.TransactionHash = ""
	property.Status = "pending" // 初始状态为待审核

	// 插入房源数据到数据库
	_, err = database.Exec(
		`INSERT INTO properties (
			landlord_id, blockchain_address, title, area, address, description, 
			house_type, area_size, direction, decoration, rent, deposit, 
			air_conditioner, refrigerator, washer, tv, wifi, parking, gas, water_heater, 
			images, data_hash, transaction_hash, status
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		property.LandlordID, property.BlockchainAddress, property.Title, property.Area, property.Address, property.Description,
		property.HouseType, property.AreaSize, property.Direction, property.Decoration, property.Rent, property.Deposit,
		property.AirConditioner, property.Refrigerator, property.Washer, property.TV, property.Wifi, property.Parking, property.Gas, property.WaterHeater,
		property.Images, property.DataHash, property.TransactionHash, property.Status,
	)
	if err != nil {
		sendResponse(w, http.StatusInternalServerError, "添加房源失败", nil)
		return
	}

	// 实际项目中这里需要调用智能合约上链
	// 暂时跳过，后续会实现

	// 返回dataHash给前端，用于智能合约上链
	responseData := struct {
		DataHash string `json:"data_hash"`
	}{
		DataHash: property.DataHash,
	}

	sendResponse(w, http.StatusOK, "添加房源成功", responseData)
}

// HandleGetProperties 处理获取房源列表请求
func HandleGetProperties(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" {
		sendResponse(w, http.StatusMethodNotAllowed, "请求方法错误", nil)
		return
	}

	// 获取查询参数
	landlordIDStr := r.URL.Query().Get("landlord_id")
	status := r.URL.Query().Get("status")

	// 构建查询语句，使用JOIN关联users表获取房东用户名
	query := `
		SELECT p.id, p.landlord_id, p.blockchain_address, p.title, p.area, p.address, p.description, 
		       p.house_type, p.area_size, p.direction, p.decoration, p.rent, p.deposit, 
		       p.air_conditioner, p.refrigerator, p.washer, p.tv, p.wifi, p.parking, p.gas, p.water_heater, 
		       p.images, p.data_hash, p.transaction_hash, p.status, p.created_at, p.updated_at, p.deleted_at, 
		       u.username as landlord_username, u.phone as landlord_phone 
		FROM properties p
		LEFT JOIN users u ON CAST(p.landlord_id AS SIGNED) = u.id
		WHERE p.deleted_at IS NULL
	`
	var args []interface{}
	var conditions []string

	if landlordIDStr != "" {
		landlordID, err := strconv.Atoi(landlordIDStr)
		if err == nil && landlordID > 0 {
			conditions = append(conditions, "p.landlord_id = ?")
			args = append(args, landlordID)
		}
	}

	if status != "" {
		conditions = append(conditions, "p.status = ?")
		args = append(args, status)
	}

	if len(conditions) > 0 {
		query += " AND " + strings.Join(conditions, " AND ")
	}

	query += " ORDER BY p.created_at DESC"

	// 执行查询
	rows, err := database.Query(query, args...)
	if err != nil {
		sendResponse(w, http.StatusInternalServerError, "查询房源失败", nil)
		return
	}
	defer rows.Close()

	// 解析结果
	type PropertyWithLandlord struct {
		models.Property
		LandlordUsername string `json:"landlord_username"`
		LandlordPhone    string `json:"landlord_phone"`
	}

	var properties []PropertyWithLandlord
	for rows.Next() {
		var p PropertyWithLandlord
		var landlordUsername sql.NullString
		var landlordPhone sql.NullString
		var deletedAt sql.NullTime
		err := rows.Scan(
			&p.ID, &p.LandlordID, &p.BlockchainAddress, &p.Title, &p.Area, &p.Address, &p.Description,
			&p.HouseType, &p.AreaSize, &p.Direction, &p.Decoration, &p.Rent, &p.Deposit,
			&p.AirConditioner, &p.Refrigerator, &p.Washer, &p.TV, &p.Wifi, &p.Parking, &p.Gas, &p.WaterHeater,
			&p.Images, &p.DataHash, &p.TransactionHash, &p.Status, &p.CreatedAt, &p.UpdatedAt, &deletedAt,
			&landlordUsername, &landlordPhone,
		)
		if err != nil {
			// 打印错误信息，方便调试
			fmt.Println("解析房源数据失败:", err)
			sendResponse(w, http.StatusInternalServerError, "解析房源数据失败", nil)
			return
		}
		// 处理NULL值
		if landlordUsername.Valid {
			p.LandlordUsername = landlordUsername.String
		} else {
			p.LandlordUsername = ""
		}
		if landlordPhone.Valid {
			p.LandlordPhone = landlordPhone.String
		} else {
			p.LandlordPhone = ""
		}

		properties = append(properties, p)
	}

	sendResponse(w, http.StatusOK, "获取房源列表成功", properties)
}

// HandleUpdateTransactionHash 处理更新交易哈希请求
func HandleUpdateTransactionHash(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		sendResponse(w, http.StatusMethodNotAllowed, "请求方法错误", nil)
		return
	}

	var req struct {
		DataHash        string `json:"data_hash"`
		TransactionHash string `json:"transaction_hash"`
	}

	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		sendResponse(w, http.StatusBadRequest, "请求参数错误", nil)
		return
	}

	// 验证参数
	if req.DataHash == "" || req.TransactionHash == "" {
		sendResponse(w, http.StatusBadRequest, "数据哈希和交易哈希不能为空", nil)
		return
	}

	// 更新交易哈希
	_, err = database.Exec(
		"UPDATE properties SET transaction_hash = ? WHERE data_hash = ?",
		req.TransactionHash, req.DataHash,
	)
	if err != nil {
		sendResponse(w, http.StatusInternalServerError, "更新交易哈希失败", nil)
		return
	}

	sendResponse(w, http.StatusOK, "更新交易哈希成功", nil)
}

// HandleUpdateProperty 处理编辑房源请求
func HandleUpdateProperty(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		sendResponse(w, http.StatusMethodNotAllowed, "请求方法错误", nil)
		return
	}

	var property models.Property
	err := json.NewDecoder(r.Body).Decode(&property)
	if err != nil {
		sendResponse(w, http.StatusBadRequest, "请求参数错误", nil)
		return
	}

	// 验证必填字段
	if property.ID <= 0 || property.Title == "" || property.Area == "" || property.Address == "" || property.Description == "" ||
		property.HouseType == "" || property.AreaSize <= 0 || property.Direction == "" ||
		property.Decoration == "" || property.Rent <= 0 || property.Deposit <= 0 ||
		property.LandlordID <= 0 || property.BlockchainAddress == "" {
		sendResponse(w, http.StatusBadRequest, "必填字段不能为空", nil)
		return
	}

	// 计算新的数据哈希（核心信息）
	dataToHash := property.Title + property.Area + property.Address + property.HouseType +
		strconv.FormatFloat(property.AreaSize, 'f', 2, 64) + property.Direction +
		property.Decoration + strconv.FormatFloat(property.Rent, 'f', 2, 64) +
		strconv.FormatFloat(property.Deposit, 'f', 2, 64) +
		strconv.Itoa(property.LandlordID) + property.BlockchainAddress
	hash := sha256.Sum256([]byte(dataToHash))
	property.DataHash = hex.EncodeToString(hash[:])

	// 暂时设置交易哈希为空，实际项目中需要调用智能合约获取
	property.TransactionHash = ""

	// 更新房源数据到数据库
	_, err = database.Exec(
		`UPDATE properties SET
			blockchain_address = ?, title = ?, area = ?, address = ?, description = ?,
			house_type = ?, area_size = ?, direction = ?, decoration = ?, rent = ?, deposit = ?,
			air_conditioner = ?, refrigerator = ?, washer = ?, tv = ?, wifi = ?, parking = ?, gas = ?, water_heater = ?,
			images = ?, data_hash = ?, transaction_hash = ?
		WHERE id = ?`,
		property.BlockchainAddress, property.Title, property.Area, property.Address, property.Description,
		property.HouseType, property.AreaSize, property.Direction, property.Decoration, property.Rent, property.Deposit,
		property.AirConditioner, property.Refrigerator, property.Washer, property.TV, property.Wifi, property.Parking, property.Gas, property.WaterHeater,
		property.Images, property.DataHash, property.TransactionHash, property.ID,
	)
	if err != nil {
		sendResponse(w, http.StatusInternalServerError, "更新房源失败", nil)
		return
	}

	// 返回dataHash给前端，用于智能合约上链
	responseData := struct {
		DataHash string `json:"data_hash"`
	}{
		DataHash: property.DataHash,
	}

	sendResponse(w, http.StatusOK, "更新房源成功", responseData)
}

// HandleDeleteProperty 处理删除房源请求
func HandleDeleteProperty(w http.ResponseWriter, r *http.Request) {
	if r.Method != "DELETE" {
		sendResponse(w, http.StatusMethodNotAllowed, "请求方法错误", nil)
		return
	}

	// 从URL路径中获取房源ID
	path := r.URL.Path
	idStr := path[len("/api/properties/delete/"):]
	id, err := strconv.Atoi(idStr)
	if err != nil || id <= 0 {
		sendResponse(w, http.StatusBadRequest, "无效的房源ID", nil)
		return
	}

	// 软删除：更新deleted_at字段为当前时间
	_, err = database.Exec("UPDATE properties SET deleted_at = NOW() WHERE id = ?", id)
	if err != nil {
		sendResponse(w, http.StatusInternalServerError, "删除房源失败", nil)
		return
	}

	sendResponse(w, http.StatusOK, "删除房源成功", nil)
}

// HandleApproveProperty 处理批准房源请求
func HandleApproveProperty(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		sendResponse(w, http.StatusMethodNotAllowed, "请求方法错误", nil)
		return
	}

	var req struct {
		ID int `json:"id"`
	}

	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		sendResponse(w, http.StatusBadRequest, "请求参数错误", nil)
		return
	}

	// 验证参数
	if req.ID <= 0 {
		sendResponse(w, http.StatusBadRequest, "无效的房源ID", nil)
		return
	}

	// 更新数据库中的房源状态为已发布（空置）
	_, err = database.Exec(
		"UPDATE properties SET status = ? WHERE id = ?",
		"published", req.ID,
	)
	if err != nil {
		sendResponse(w, http.StatusInternalServerError, "批准房源失败", nil)
		return
	}

	// 实际项目中这里需要调用智能合约更新链上状态
	// 暂时跳过，后续会实现

	sendResponse(w, http.StatusOK, "批准房源成功", nil)
}

// HandleRejectProperty 处理拒绝房源请求
func HandleRejectProperty(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		sendResponse(w, http.StatusMethodNotAllowed, "请求方法错误", nil)
		return
	}

	var req struct {
		ID int `json:"id"`
	}

	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		sendResponse(w, http.StatusBadRequest, "请求参数错误", nil)
		return
	}

	// 验证参数
	if req.ID <= 0 {
		sendResponse(w, http.StatusBadRequest, "无效的房源ID", nil)
		return
	}

	// 更新数据库中的房源状态为未通过
	_, err = database.Exec(
		"UPDATE properties SET status = ? WHERE id = ?",
		"rejected", req.ID,
	)
	if err != nil {
		sendResponse(w, http.StatusInternalServerError, "拒绝房源失败", nil)
		return
	}

	// 实际项目中这里需要调用智能合约更新链上状态
	// 暂时跳过，后续会实现

	sendResponse(w, http.StatusOK, "拒绝房源成功", nil)
}

// HandleUpdatePropertyStatus 处理更新房源状态请求
func HandleUpdatePropertyStatus(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		sendResponse(w, http.StatusMethodNotAllowed, "请求方法错误", nil)
		return
	}

	var req struct {
		ID     int    `json:"id"`
		Status string `json:"status"`
	}

	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		sendResponse(w, http.StatusBadRequest, "请求参数错误", nil)
		return
	}

	// 验证参数
	if req.ID <= 0 || req.Status == "" {
		sendResponse(w, http.StatusBadRequest, "无效的房源ID或状态", nil)
		return
	}

	// 更新数据库中的房源状态
	_, err = database.Exec(
		"UPDATE properties SET status = ? WHERE id = ?",
		req.Status, req.ID,
	)
	if err != nil {
		sendResponse(w, http.StatusInternalServerError, "更新房源状态失败", nil)
		return
	}

	sendResponse(w, http.StatusOK, "更新房源状态成功", nil)
}
