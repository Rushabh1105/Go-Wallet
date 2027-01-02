package handler

import (
	"net/http"

	"github.com/Rushabh1105/Go-Wallet/monolith/internal/wallet/service"
	"github.com/gin-gonic/gin"
)

type WalletHandler struct {
	service service.WalletService
}

func NewWalletHandler(srv service.WalletService) *WalletHandler {
	return &WalletHandler{service: srv}
}

// GetWalletByUserID godoc
// @Summary			Get Current User Wallet
// @Description		Get wallet details for the authenticated user
// @Tags			Wallets
// @Produce			json
// @Security		BearerAuth
// @Success			200 {object} map[string]interface{}
// @Failure			401 {object} errors.AppError
// @Failure			404 {object} errors.AppError
// @Router			/wallet/me [get]
func (handler *WalletHandler) GetWalletByUserID(ctx *gin.Context) {
	userId, _ := ctx.Get("user_id")

	wallet, err := handler.service.GetWalletByUserId(ctx.Request.Context(), userId.(string))
	if err != nil {
		ctx.Error(err)
		return
	}

	ctx.JSON(
		http.StatusOK,
		gin.H {
			"success": true,
			"data": wallet,
		},
	)
}