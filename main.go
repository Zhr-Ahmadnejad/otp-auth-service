// package main

// import (
// 	"otp-auth-service/config"
// 	"otp-auth-service/internal/handlers"
// 	mylog "otp-auth-service/internal/logger"
// 	"otp-auth-service/internal/middleware"
// 	"otp-auth-service/internal/repositories"
// 	"otp-auth-service/internal/services"

// 	"github.com/gin-gonic/gin"
// )

// func main() {
// 	cfg := config.LoadConfig()

// 	log := mylog.New(cfg.LogLevel, cfg.AppEnv)
// 	log.Info().Msg("starting otp-auth-service")

// 	db, err := repositories.InitPostgres(cfg)
//     if err != nil {
//         log.Fatal().Err(err).Msg("postgres init failed")
// 	}
// 	redisClient, err := repositories.InitRedis(cfg)
//     if err != nil {
//         log.Fatal().Err(err).Msg("redis init failed")
//     }


// 	userRepo := repositories.NewUserRepository(db)
// 	authService := services.NewAuthService(userRepo, redisClient, cfg.JWTSecret)
// 	userService := services.NewUserService(userRepo)


// 	authHandler := handlers.NewAuthHandler(authService)
// 	userHandler := handlers.NewUserHandler(userService)


// 	r := gin.New()
// 	r.Use(middleware.RequestID())
// 	r.Use(middleware.RecoveryWithLogger(log))
// 	r.Use(middleware.AccessLogger(log))

	
// 	r.GET("/health", func(c *gin.Context) {
// 		c.JSON(200, gin.H{"status": "ok"})
// 	})


// 	auth := r.Group("/auth")
// 	{
// 		auth.POST("/request-otp", authHandler.RequestOTP)
// 		auth.POST("/verify-otp", authHandler.VerifyOTP)
// 	}

//     users := r.Group("/users")
//     users.Use(middleware.JWTAuth(cfg.JWTSecret))
//     {
// 		users.GET("", userHandler.GetUsers)
// 	    users.GET("/:id", userHandler.GetUser)
// 	    users.POST("", userHandler.CreateUser)
// 	    users.PUT("/:id", userHandler.UpdateUser)
// 	    users.DELETE("/:id", userHandler.DeleteUser)
//     }


// 	if err := r.Run(":8080"); err != nil {
// 		log.Fatal().Err(err).Msg("server failed")
// 	}
// }
package main

import (
	"otp-auth-service/config"
	"otp-auth-service/internal/handlers"
	mylog "otp-auth-service/internal/logger"
	"otp-auth-service/internal/middleware"
	"otp-auth-service/internal/repositories"
	"otp-auth-service/internal/services"

	"github.com/gin-gonic/gin"
)

func main() {
	cfg := config.LoadConfig()
	log := mylog.New(cfg.LogLevel, cfg.AppEnv)

	db, err := repositories.InitPostgres(cfg)
	if err != nil {
		log.Fatal().Err(err).Msg("postgres init failed")
	}

	redisClient, err := repositories.InitRedis(cfg)
	if err != nil {
		log.Fatal().Err(err).Msg("redis init failed")
	}

	userRepo := repositories.NewUserRepository(db)
	authService := services.NewAuthService(userRepo, redisClient, cfg.JWTSecret)
	userService := services.NewUserService(userRepo)

	authHandler := handlers.NewAuthHandler(authService)
	userHandler := handlers.NewUserHandler(userService)

	r := gin.New()
	r.Use(middleware.RequestID())
	r.Use(middleware.RecoveryWithLogger(log))
	r.Use(middleware.AccessLogger(log))

	r.GET("/health", func(c *gin.Context) { c.JSON(200, gin.H{"status": "ok"}) })

	auth := r.Group("/auth")
	{
		auth.POST("/request-otp", authHandler.RequestOTP)
		auth.POST("/verify-otp", authHandler.VerifyOTP)
	}

	users := r.Group("/users")
	users.Use(middleware.JWTAuth(cfg.JWTSecret))
	{
		users.GET("", userHandler.GetUsers)
		users.GET("/:id", userHandler.GetUser)
		users.POST("", userHandler.CreateUser)
		users.PUT("/:id", userHandler.UpdateUser)
		users.DELETE("/:id", userHandler.DeleteUser)
	}

	if err := r.Run(":8080"); err != nil {
		log.Fatal().Err(err).Msg("server failed")
	}
}
