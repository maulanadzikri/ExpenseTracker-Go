package repository

import (
	"expense-tracker/models"

	"gorm.io/gorm"
)

type TransactionRepository interface {
	Create(transaction *models.Transaction) error
	GetAll() ([]models.Transaction, error)
	Delete(id uint) error
	Update(transaction models.Transaction) (models.Transaction, error)
	FindById(id uint) (models.Transaction, error)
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

func (r *transactionRepository) FindById(id uint) (models.Transaction, error) {
	var transaction models.Transaction
	err := r.db.First(&transaction, id).Error
	return transaction, err
}

func (r *transactionRepository) Update(transaction models.Transaction) (models.Transaction, error) {
	err := r.db.Save(&transaction).Error
	return transaction, err
}
func (r *transactionRepository) Delete(id uint) error {
	err := r.db.Delete(&models.Transaction{}, id).Error
	return err
} 