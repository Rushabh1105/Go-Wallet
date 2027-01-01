package handler

import (
	"net/http"

	customError "github.com/Rushabh1105/Go-Wallet/monolith/internal/errors"
	"github.com/Rushabh1105/Go-Wallet/monolith/internal/transaction/model"
	"github.com/Rushabh1105/Go-Wallet/monolith/internal/transaction/service"
	"github.com/gin-gonic/gin"
)

type TransactionHandler struct {
	service service.TransactionService
}

func NewTransactionHandler(s service.TransactionService) *TransactionHandler {
	return &TransactionHandler{service: s}
}

func (handler TransactionHandler) Transfer(ctx *gin.Context) {
	// Get sender userID from auth middleware
	senderUserID, exists := ctx.Get("user_id")
	if !exists {
		ctx.Error(
			customError.NewAppError(
				http.StatusUnauthorized,
				"UNAUTHORIZED",
				"User context not found",
			),
		)
		return
	}

	var req model.TranferRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.Error(customError.NewAppError(
			http.StatusBadRequest,
			"BAD_REQUEST",
			err.Error(),
		))
		return
	}

	tx, err := handler.service.Transfer(ctx.Request.Context(), senderUserID.(string), req)
	if err != nil {
		ctx.Error(err)
		return
	}

	ctx.JSON(
		http.StatusOK,
		gin.H{
			"success": true,
			"message": "Transaction successfull",
			"data": tx,
		},
	)
}

func (handler *TransactionHandler) GetHistory(ctx *gin.Context) {
	userID, exists := ctx.Get("user_id")
	if !exists {
		ctx.Error(
			customError.NewAppError(
				http.StatusUnauthorized,
				"UNAUTHORIZED",
				"User context not found",
			),
		)
		return
	}

	var params model.PaginationParams
	if err := ctx.ShouldBindQuery(&params); err != nil {
		ctx.Error(
			customError.NewAppError(
				http.StatusBadRequest,
				"BAD_REQUEST",
				err.Error(),
			),
		)
		return
	}

	txs, meta, err := handler.service.GetHistory(ctx.Request.Context(), userID.(string), params)

	if err != nil {
		ctx.Error(err)
		return
	}

	ctx.JSON(
		http.StatusOK,
		gin.H{
			"success": true,
			"message": "Transaction history",
			"data": txs,
			"meta": meta,
		},
	)
}