package routes

import (
	"chainhome/controllers"
	"net/http"
)

// CORS中间件
func corsMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")

		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}

		next(w, r)
	}
}

// RegisterRoutes 注册所有路由
func RegisterRoutes() {
	// 设置CORS中间件
	http.HandleFunc("/", corsMiddleware(controllers.HandleIndex))
	http.HandleFunc("/api/register", corsMiddleware(controllers.HandleRegister))
	http.HandleFunc("/api/login", corsMiddleware(controllers.HandleLogin))
	http.HandleFunc("/api/forgot-password", corsMiddleware(controllers.HandleForgotPassword))
	// 房源相关路由
	http.HandleFunc("/api/properties", corsMiddleware(controllers.HandleGetProperties))
	http.HandleFunc("/api/properties/add", corsMiddleware(controllers.HandleAddProperty))
	http.HandleFunc("/api/properties/update", corsMiddleware(controllers.HandleUpdateProperty))
	http.HandleFunc("/api/properties/delete/", corsMiddleware(controllers.HandleDeleteProperty))
	http.HandleFunc("/api/properties/update-transaction", corsMiddleware(controllers.HandleUpdateTransactionHash))
	// 审核相关路由
	http.HandleFunc("/api/properties/approve", corsMiddleware(controllers.HandleApproveProperty))
	http.HandleFunc("/api/properties/reject", corsMiddleware(controllers.HandleRejectProperty))
	http.HandleFunc("/api/properties/update-status", corsMiddleware(controllers.HandleUpdatePropertyStatus))
	// 租赁申请相关路由
	http.HandleFunc("/api/rental-applications", corsMiddleware(controllers.HandleGetRentalApplications))
	http.HandleFunc("/api/rental-applications/add", corsMiddleware(controllers.HandleCreateRentalApplication))
	http.HandleFunc("/api/rental-applications/get", corsMiddleware(controllers.HandleGetRentalApplicationByID))
	http.HandleFunc("/api/rental-applications/update-status", corsMiddleware(controllers.HandleUpdateRentalApplicationStatus))
	// 租赁合约相关路由
	http.HandleFunc("/api/leases", corsMiddleware(controllers.HandleGetLeases()))
	http.HandleFunc("/api/leases/add", corsMiddleware(controllers.HandleAddLease()))
	http.HandleFunc("/api/leases/get", corsMiddleware(controllers.HandleGetLease()))
	http.HandleFunc("/api/leases/update-status", corsMiddleware(controllers.HandleUpdateLeaseStatus()))
	// 用户管理相关路由
	http.HandleFunc("/api/users", corsMiddleware(controllers.HandleGetUsers))
	http.HandleFunc("/api/users/update", corsMiddleware(controllers.HandleUpdateUser))
	http.HandleFunc("/api/users/delete", corsMiddleware(controllers.HandleDeleteUser))
	http.HandleFunc("/api/users/change-password", corsMiddleware(controllers.HandleChangePassword))
}
