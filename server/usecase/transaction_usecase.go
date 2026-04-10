package usecase

import (
	"errors"
	"expense-tracker/models"
	"expense-tracker/repository"
	"time"
)

type TransactionUsecase interface {
	CreateTransaction(transaction *models.Transaction) error
	GetAllTransaction() ([]models.Transaction, error)
	GetSummary() (models.TransactionSummaryResp, error)
}

type transactionUsecase struct {
	repo repository.TransactionRepository
}

func NewTransactionUsecase(repo repository.TransactionRepository) TransactionUsecase {
	return &transactionUsecase{repo}
}

func (u *transactionUsecase) CreateTransaction(transaction *models.Transaction) error {
	if transaction.Amount <= 0 {
		return errors.New("Jumlah uang harus lebih dari 0")
	}

	if transaction.Type != models.TRANSACTION_TYPE_INCOME && transaction.Type != models.TRANSACTION_TYPE_OUTCOME {
		return errors.New("Tipe transaksi hanya boleh 'pemasukan' atau 'pengeluaran'")
	}

	if transaction.Date.IsZero() {
		transaction.Date = time.Now()
	}

	return u.repo.Create(transaction)
}

func (u *transactionUsecase) GetAllTransaction() ([]models.Transaction, error) {
	return u.repo.GetAll()
}

func (u *transactionUsecase) GetSummary() (models.TransactionSummaryResp, error) {
	var totalIncome float64
	var totalOutcome float64
	var balance float64

	transactions, err := u.repo.GetAll()
	if err != nil {
		errors.New("Gagal mengambil data transaksi")
	}

	for _, val := range transactions {
		if val.Type == models.TRANSACTION_TYPE_INCOME {
			totalIncome += val.Amount
		} else if val.Type == models.TRANSACTION_TYPE_OUTCOME {
			totalOutcome += val.Amount
		} else {
			errors.New("Tipe transaksi tidak valid.")
		}
	}
	
	balance = totalIncome - totalOutcome

	summary := models.TransactionSummaryResp{
		TotalIncome:  totalIncome,
		TotalOutcome: totalOutcome,
		Balance:      balance,
	}

	return summary, nil
}
