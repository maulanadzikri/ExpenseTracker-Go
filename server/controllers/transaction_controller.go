package controllers

import (
	"expense-tracker/models"
	"expense-tracker/usecase"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type TransactionController struct {
	usecase usecase.TransactionUsecase
}

func NewTransactionController(u usecase.TransactionUsecase) *TransactionController {
	return &TransactionController{usecase: u}
}

func (c *TransactionController) Create(ctx *gin.Context) {
	var transaction models.Transaction

	if err := ctx.ShouldBindJSON(&transaction); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Format data tidak valid"})
		return
	}

	if err := c.usecase.CreateTransaction(&transaction); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusCreated, gin.H{
		"message": "Transaksi berhasil dicatat",
		"data":    transaction,
	})
}

func (c *TransactionController) GetAll(ctx *gin.Context) {
	transaction, err := c.usecase.GetAllTransaction()

	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mengambil data dari server"})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": "Berhasil mengambil data transaksi",
		"data":    transaction,
	})
}

func (c *TransactionController) GetSummary(ctx *gin.Context) {
	summary, err := c.usecase.GetSummary()

	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mengambil ringkasan transaksi"})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": "Berhasil mengambil ringkasan transaksi",
		"data":    summary,
	})
}

func (c *TransactionController) Update(ctx *gin.Context) {
	idParam := ctx.Param("id")
	id, err := strconv.Atoi(idParam)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "ID transaksi harus berupa angka"})
	}

	var transaction models.Transaction
	if err := ctx.ShouldBindJSON(&transaction); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	updatedTransaction, err := c.usecase.Update(uint(id), transaction)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.IndentedJSON(http.StatusOK, gin.H{"data": updatedTransaction})
}

func (c *TransactionController) Delete(ctx *gin.Context) {
	idParam := ctx.Param("id")
	id, err := strconv.Atoi(idParam)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "ID transaksi harus berupa angka"})
	}

	if err := c.usecase.Delete(uint(id)); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "Transaction deleted successfully"})
}
