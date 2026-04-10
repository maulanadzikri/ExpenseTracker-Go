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
	Update(id uint, input models.Transaction) (models.Transaction, error)
	Delete(id uint) error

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

func (u *transactionUsecase) Update(id uint, input models.Transaction) (models.Transaction, error) {
	existingTransaction, err := u.repo.FindById(id)
	if err != nil {
		return models.Transaction{}, errors.New("Transaksi tidak ditemukan")
	}

	if input.Amount <= 0 {
		return models.Transaction{}, errors.New("Jumlah uang harus lebih dari 0")
	}

	if input.Type != models.TRANSACTION_TYPE_INCOME && input.Type != models.TRANSACTION_TYPE_OUTCOME {
		return models.Transaction{}, errors.New("Tipe transaksi hanya boleh 'pemasukan' atau 'pengeluaran'")
	}

	if input.Date.IsZero() {
		input.Date = time.Now()
	}

	existingTransaction.Amount = input.Amount
	existingTransaction.Type = input.Type
	existingTransaction.Category = input.Category
	existingTransaction.Description = input.Description

	return u.repo.Update(existingTransaction)
}

func (u *transactionUsecase) Delete(id uint) error {
	err := u.repo.Delete(id)
	if err != nil {
		errors.New("Gagal menghapus transaksi")
	}

	return err
}