package internal

import (
	"go-learning/internal/auth"
	"go-learning/internal/database"
	"go-learning/internal/middleware"
	"go-learning/internal/user"
	"go-learning/utils"

	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog/log"
)

func SetupRouter() *gin.Engine {
	r := gin.Default()

	// 1. Middleware toàn cục (CORS, Recovery, v.v.)
	r.Use(gin.Recovery())

	// 1. Khởi tạo GORM (ví dụ với MySQL)
	// db := database.InitDB(Env)
	db := database.InitPostgreDB(Env)

	tm, err := utils.NewTokenManager(Env.GetPrivateKey(), Env.GetPublicKey())
	if err != nil {
		log.Fatal().AnErr("❌ Lỗi khởi tạo Token Manager: %v", err)
	}
	authMiddleware := middleware.AuthMiddleware(tm)

	// 2. Khởi tạo các Service/Handler (Dependency Injection)
	userRepo := user.NewRepository(db)
	userService := user.NewService(userRepo)
	userHandler := user.NewHandler(userService)

	authRepo := auth.NewRepository(db)
	authService := auth.NewService(authRepo, userRepo, tm)
	authHandler := auth.NewHandler(authService)

	// 3. Tạo Versioning Group
	v1 := r.Group("/api/v1")

	// 4. ĐĂNG KÝ CÁC DOMAIN
	//Public group
	auth.InitRouter(v1, authHandler)
	user.InitRouter(v1, userHandler, authMiddleware)

	//Private
	v1.Use(authMiddleware)

	return r
}
