package main

import (
	"gov-asset-pool/config"
	"gov-asset-pool/database"
	"gov-asset-pool/internal/demoseed"
	"gov-asset-pool/middleware"
	"gov-asset-pool/router"
	"log"

	"github.com/gin-gonic/gin"
)

func main() {
	// 设置Gin运行模式
	gin.SetMode(config.GlobalConfig.Server.Mode)

	// 初始化数据库
	database.Init()

	// 写入示例数据（开关 GOV_ASSET_POOL_DEMO_SEED，仅空库整批写入；必须在 database.Init 之后）
	demoseed.Seed()

	// 示例数据在 Init 之后写入，需再迁移一次；函数幂等，重复调用零成本（见 design D3）
	database.BackfillAssetPlaceRefs()

	// 创建Gin引擎
	r := gin.New()

	// 注册全局中间件
	r.Use(gin.Logger())
	r.Use(gin.Recovery())
	r.Use(middleware.CORS())

	// 注册路由
	router.SetupRouter(r)

	// 启动服务
	addr := ":" + config.GlobalConfig.Server.Port
	log.Printf("Base Backend 启动成功，监听端口: %s", addr)
	log.Printf("默认管理员账号: admin / admin123")

	if err := r.Run(addr); err != nil {
		log.Fatalf("服务启动失败: %v", err)
	}
}
