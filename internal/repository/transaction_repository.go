package repository

import (
	"context"
	"errors"
	"time"

	"go-skill-up/internal/models"

	"github.com/jackc/pgx/v5/pgconn"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

var ErrOrderIDExists = errors.New("order ID already exists")

// TransactionRepository stores and finds payment transactions in PostgreSQL.
type TransactionRepository struct {
	db *gorm.DB
}

// NewTransactionRepository accepts the main connection or an open database transaction.
func NewTransactionRepository(db *gorm.DB) *TransactionRepository {
	return &TransactionRepository{db: db}
}

// Create saves a checkout transaction. The database fills in its ID.
func (repository *TransactionRepository) Create(ctx context.Context, transaction *models.Transaction) error {
	err := repository.db.WithContext(ctx).Create(transaction).Error
	if err == nil {
		return nil
	}

	return mapTransactionCreateError(err)
}

func mapTransactionCreateError(err error) error {
	// The ID is generated, so order_id is the only unique value the caller supplies.
	var postgresError *pgconn.PgError
	if errors.As(err, &postgresError) && postgresError.Code == "23505" {
		return ErrOrderIDExists
	}
	return err
}

// FindByOrderIDForUpdate locks the row until the surrounding database transaction ends.
// Call it on a repository created with that transaction, or the lock is released at once.
// It returns gorm.ErrRecordNotFound when the order does not exist.
func (repository *TransactionRepository) FindByOrderIDForUpdate(ctx context.Context, orderID string) (*models.Transaction, error) {
	var transaction models.Transaction
	err := repository.db.WithContext(ctx).
		Clauses(clause.Locking{Strength: "UPDATE"}).
		Where("order_id = ?", orderID).
		First(&transaction).Error
	if err != nil {
		return nil, err
	}
	return &transaction, nil
}

// UpdateStatus changes a transaction that is not paid yet and reports whether a row changed.
// It returns false when the transaction is already paid or does not exist.
// The database requires paidAt for "paid" and nil for every other status.
func (repository *TransactionRepository) UpdateStatus(ctx context.Context, transactionID int64, status string, paidAt *time.Time) (bool, error) {
	result := repository.db.WithContext(ctx).
		Model(&models.Transaction{}).
		Where("id = ? AND status <> ?", transactionID, "paid").
		Updates(map[string]any{"status": status, "paid_at": paidAt})
	if result.Error != nil {
		return false, result.Error
	}
	return result.RowsAffected == 1, nil
}

// FindByIDAndUser returns gorm.ErrRecordNotFound when the transaction is missing or owned by another Student.
func (repository *TransactionRepository) FindByIDAndUser(ctx context.Context, transactionID, userID int64) (*models.Transaction, error) {
	var transaction models.Transaction
	err := repository.db.WithContext(ctx).
		Where("id = ? AND user_id = ?", transactionID, userID).
		First(&transaction).Error
	if err != nil {
		return nil, err
	}
	return &transaction, nil
}

// ListByUser returns one page of a Student's transactions, newest first, and the total count.
func (repository *TransactionRepository) ListByUser(ctx context.Context, userID int64, offset, limit int) ([]models.Transaction, int64, error) {
	var total int64
	err := repository.db.WithContext(ctx).
		Model(&models.Transaction{}).
		Where("user_id = ?", userID).
		Count(&total).Error
	if err != nil {
		return nil, 0, err
	}

	var transactions []models.Transaction
	err = repository.db.WithContext(ctx).
		Where("user_id = ?", userID).
		Order("transaction_date DESC, id DESC").
		Offset(offset).
		Limit(limit).
		Find(&transactions).Error
	if err != nil {
		return nil, 0, err
	}
	return transactions, total, nil
}

// ListByClassAndAdmin returns one page of a class's transactions, newest first, and the total count.
// The result is empty when the class belongs to another Admin.
func (repository *TransactionRepository) ListByClassAndAdmin(ctx context.Context, classID, adminID int64, offset, limit int) ([]models.Transaction, int64, error) {
	const ownedClass = "class_id IN (SELECT id FROM classes WHERE id = ? AND admin_id = ?)"

	var total int64
	err := repository.db.WithContext(ctx).
		Model(&models.Transaction{}).
		Where(ownedClass, classID, adminID).
		Count(&total).Error
	if err != nil {
		return nil, 0, err
	}

	var transactions []models.Transaction
	err = repository.db.WithContext(ctx).
		Where(ownedClass, classID, adminID).
		Order("transaction_date DESC, id DESC").
		Offset(offset).
		Limit(limit).
		Find(&transactions).Error
	if err != nil {
		return nil, 0, err
	}
	return transactions, total, nil
}
