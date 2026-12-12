package main

import (
	"chainhome/controllers"
	"chainhome/db"
	"chainhome/routes"
	"fmt"
	"log"
	"net/http"
)

func main() {
	// 初始化数据库连接
	initDatabase()

	// 注册路由
	routes.RegisterRoutes()

	// 启动服务器
	startServer()
}

// 初始化数据库连接
func initDatabase() {
	fmt.Println("正在连接数据库...")
	database, err := db.Connect()
	if err != nil {
		log.Fatalf("数据库连接失败: %v", err)
	}
	// 设置数据库连接到控制器
	controllers.SetDatabase(database)
	fmt.Println("数据库连接成功！")
}

// 启动服务器
func startServer() {
	port := "8080"
	fmt.Printf("服务器正在运行，监听端口 %s...\n", port)
	if err := http.ListenAndServe(":"+port, nil); err != nil {
		log.Fatalf("服务器启动失败: %v", err)
	}
}
