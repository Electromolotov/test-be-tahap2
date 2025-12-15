package http

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"wallet-api/internal/config"
	"wallet-api/internal/middleware"
	"wallet-api/internal/service"
)

type Handler struct {
	cfg        config.Config
	authSvc    *service.AuthService
	walletSvc  *service.WalletService
	profileSvc *service.ProfileService
}

func NewHandler(cfg config.Config, a *service.AuthService, w *service.WalletService, p *service.ProfileService) *Handler {
	return &Handler{cfg: cfg, authSvc: a, walletSvc: w, profileSvc: p}
}

func (h *Handler) Register(c *gin.Context) {
	var req service.RegisterInput
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
		return
	}
	u, err := h.authSvc.Register(req)
	if err != nil {
		status := http.StatusBadRequest
		if err == service.ErrPhoneAlreadyRegistered {
			c.JSON(status, gin.H{"message": err.Error()})
			return
		}
		c.JSON(status, gin.H{"message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"status": "SUCCESS",
		"result": gin.H{
			"user_id":       u.ID,
			"first_name":    u.FirstName,
			"last_name":     u.LastName,
			"phone_number":  u.PhoneNumber,
			"address":       u.Address,
			"created_date":  u.CreatedAt.Format("2006-01-02 15:04:05"),
		},
	})
}

func (h *Handler) Login(c *gin.Context) {
	var req service.LoginInput
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
		return
	}
	tokens, err := h.authSvc.Login(req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"status": "SUCCESS",
		"result": tokens,
	})
}

func (h *Handler) TopUp(c *gin.Context) {
	userID := c.GetString(middleware.CtxUserID)
	var req service.TopUpInput
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
		return
	}
	out, err := h.walletSvc.TopUp(userID, req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"status": "SUCCESS",
		"result": gin.H{
			"top_up_id":       out.ID,
			"amount_top_up":   out.Amount,
			"balance_before":  out.BalanceBefore,
			"balance_after":   out.BalanceAfter,
			"created_date":    out.CreatedAt.Format("2006-01-02 15:04:05"),
		},
	})
}

func (h *Handler) Pay(c *gin.Context) {
	userID := c.GetString(middleware.CtxUserID)
	var req service.PayInput
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
		return
	}
	out, err := h.walletSvc.Pay(userID, req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"status": "SUCCESS",
		"result": gin.H{
			"payment_id":      out.ID,
			"amount":          out.Amount,
			"remarks":         out.Remarks,
			"balance_before":  out.BalanceBefore,
			"balance_after":   out.BalanceAfter,
			"created_date":    out.CreatedAt.Format("2006-01-02 15:04:05"),
		},
	})
}

func (h *Handler) Transfer(c *gin.Context) {
	userID := c.GetString(middleware.CtxUserID)
	var req service.TransferInput
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
		return
	}
	out, err := h.walletSvc.Transfer(userID, req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"status": "SUCCESS",
		"result": gin.H{
			"transfer_id":     out.ID,
			"amount":          out.Amount,
			"remarks":         out.Remarks,
			"balance_before":  out.BalanceBefore,
			"balance_after":   out.BalanceAfter,
			"created_date":    out.CreatedAt.Format("2006-01-02 15:04:05"),
		},
	})
}

func (h *Handler) Transactions(c *gin.Context) {
	userID := c.GetString(middleware.CtxUserID)
	items, err := h.walletSvc.ListTransactions(userID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"status": "SUCCESS",
		"result": items,
	})
}

func (h *Handler) UpdateProfile(c *gin.Context) {
	userID := c.GetString(middleware.CtxUserID)
	var req service.UpdateProfileInput
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
		return
	}
	u, err := h.profileSvc.Update(userID, req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"status": "SUCCESS",
		"result": gin.H{
			"user_id":      u.ID,
			"first_name":   u.FirstName,
			"last_name":    u.LastName,
			"address":      u.Address,
			"updated_date": u.UpdatedAt.Format("2006-01-02 15:04:05"),
		},
	})
}
