package http

import (
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"wallet-api/internal/config"
	"wallet-api/internal/middleware"
	"wallet-api/internal/service"
)

func NewRouter(cfg config.Config, db *gorm.DB) *gin.Engine {
	r := gin.New()
	r.Use(gin.Logger(), gin.Recovery())

	authSvc := service.NewAuthService(cfg, db)
	walletSvc := service.NewWalletService(db)
	profileSvc := service.NewProfileService(db)

	h := NewHandler(cfg, authSvc, walletSvc, profileSvc)

	r.POST("/register", h.Register)
	r.POST("/login", h.Login)

	protected := r.Group("", middleware.AuthRequired(cfg))
	protected.POST("/topup", h.TopUp)
	protected.POST("/pay", h.Pay)
	protected.POST("/transfer", h.Transfer)
	protected.GET("/transactions", h.Transactions)
	protected.PUT("/profile", h.UpdateProfile)

	return r
}
