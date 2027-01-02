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

// Transfer		godoc
// @Summary			Transfer Funds
// @Description		Transfer funds from the authenticated user's wallet to another user by email
// @Tags			Transactions
// @Accept			json
// @Produce			json
// @Security		BearerAuth
// @Param			request body model.TranferRequest true "transfer payload"
// @Success			200 {object} map[string]interface{}
// @Failure			400 {object} errors.AppError
// @Failure			401 {object} errors.AppError
// @Failure			404 {object} errors.AppError
// @Failure			409 {object} errors.AppError
// @Router			/transactions/transfer [post]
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

// GetHistory		godoc
// @Summary			Get Transaction History
// @Description		Get paginated transaction history for the authenticated user's wallet
// @Tags			Transactions
// @Produce			json
// @Security		BearerAuth
// @Param			page query int false "Page number" default(1)
// @Param			limit query int false "Page size (max 100)" default(10)
// @Param			sort query string false "Sort field (created_at or amount)" default(created_at)
// @Param			order query string false "Sort order (asc or desc)" default(desc)
// @Param			status query string false "Filter by transaction status"
// @Success			200 {object} map[string]interface{}
// @Failure			400 {object} errors.AppError
// @Failure			401 {object} errors.AppError
// @Failure			404 {object} errors.AppError
// @Router			/transactions/history [get]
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