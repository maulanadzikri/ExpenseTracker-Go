package repository

import (
	"expense-tracker/models"

	"gorm.io/gorm"
)

type TransactionRepository interface {
	Create(transaction *models.Transaction) error
	GetAll() ([]models.Transaction, error)
}

type transactionRepository struct {
		db *gorm.DB
}

func NewTransactionRepository(db *gorm.DB) TransactionRepository {
	return &transactionRepository{db}
}

func (r *transactionRepository) Create(transaction *models.Transaction) error {
	err := r.db.Create(transaction).Error
	return err
}

func (r *transactionRepository) GetAll() ([]models.Transaction, error){
	var transactions []models.Transaction
	
	err := r.db.Find(&transactions).Error
	return transactions, err
}