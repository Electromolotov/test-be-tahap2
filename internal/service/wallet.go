package service

import (
	"errors"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"wallet-api/internal/models"
)

var ErrBalanceNotEnough = errors.New("Balance is not enough")
var ErrTargetUserNotFound = errors.New("Target user not found")

type WalletService struct {
	db *gorm.DB
}

func NewWalletService(db *gorm.DB) *WalletService {
	return &WalletService{db: db}
}

type TopUpInput struct {
	Amount int64 `json:"amount" binding:"required"`
}

func (s *WalletService) TopUp(userID string, in TopUpInput) (models.TopUp, error) {
	var out models.TopUp
	err := s.db.Transaction(func(tx *gorm.DB) error {
		var u models.User
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&u, "id = ?", userID).Error; err != nil {
			return err
		}
		if in.Amount <= 0 {
			return errors.New("amount must be > 0")
		}
		before := u.Balance
		after := before + in.Amount

		u.Balance = after
		if err := tx.Save(&u).Error; err != nil {
			return err
		}

		out = models.TopUp{
			UserID:        userID,
			Amount:        in.Amount,
			BalanceBefore: before,
			BalanceAfter:  after,
		}
		if err := tx.Create(&out).Error; err != nil {
			return err
		}

		topUpID := out.ID
		txn := models.Transaction{
			UserID:          userID,
			Status:          "SUCCESS",
			TransactionType: models.TxnCredit,
			Amount:          in.Amount,
			Remarks:         "",
			BalanceBefore:   before,
			BalanceAfter:    after,
			TopUpID:         &topUpID,
		}
		return tx.Create(&txn).Error
	})
	return out, err
}

type PayInput struct {
	Amount  int64  `json:"amount" binding:"required"`
	Remarks string `json:"remarks" binding:"required"`
}

func (s *WalletService) Pay(userID string, in PayInput) (models.Payment, error) {
	var out models.Payment
	err := s.db.Transaction(func(tx *gorm.DB) error {
		var u models.User
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&u, "id = ?", userID).Error; err != nil {
			return err
		}
		if in.Amount <= 0 {
			return errors.New("amount must be > 0")
		}
		before := u.Balance
		if before < in.Amount {
			return ErrBalanceNotEnough
		}
		after := before - in.Amount
		u.Balance = after
		if err := tx.Save(&u).Error; err != nil {
			return err
		}

		out = models.Payment{
			UserID:        userID,
			Amount:        in.Amount,
			Remarks:       in.Remarks,
			BalanceBefore: before,
			BalanceAfter:  after,
		}
		if err := tx.Create(&out).Error; err != nil {
			return err
		}

		paymentID := out.ID
		txn := models.Transaction{
			UserID:          userID,
			Status:          "SUCCESS",
			TransactionType: models.TxnDebit,
			Amount:          in.Amount,
			Remarks:         in.Remarks,
			BalanceBefore:   before,
			BalanceAfter:    after,
			PaymentID:       &paymentID,
		}
		return tx.Create(&txn).Error
	})
	return out, err
}

type TransferInput struct {
	TargetUser string `json:"target_user" binding:"required"`
	Amount     int64  `json:"amount" binding:"required"`
	Remarks    string `json:"remarks" binding:"required"`
}

// Transfer debits the sender immediately and enqueues the credit to receiver.
// The background worker will credit the receiver and mark the transfer SUCCESS.
func (s *WalletService) Transfer(fromUserID string, in TransferInput) (models.Transfer, error) {
	var out models.Transfer
	err := s.db.Transaction(func(tx *gorm.DB) error {
		if in.Amount <= 0 {
			return errors.New("amount must be > 0")
		}

		var sender models.User
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&sender, "id = ?", fromUserID).Error; err != nil {
			return err
		}
		var target models.User
		if err := tx.First(&target, "id = ?", in.TargetUser).Error; err != nil {
			return ErrTargetUserNotFound
		}
		before := sender.Balance
		if before < in.Amount {
			return ErrBalanceNotEnough
		}
		after := before - in.Amount
		sender.Balance = after
		if err := tx.Save(&sender).Error; err != nil {
			return err
		}

		out = models.Transfer{
			FromUserID:    fromUserID,
			ToUserID:      in.TargetUser,
			Amount:        in.Amount,
			Remarks:       in.Remarks,
			BalanceBefore: before,
			BalanceAfter:  after,
			Status:        models.TransferPending,
		}
		if err := tx.Create(&out).Error; err != nil {
			return err
		}

		transferID := out.ID
		txn := models.Transaction{
			UserID:          fromUserID,
			Status:          "SUCCESS",
			TransactionType: models.TxnDebit,
			Amount:          in.Amount,
			Remarks:         in.Remarks,
			BalanceBefore:   before,
			BalanceAfter:    after,
			TransferID:      &transferID,
		}
		return tx.Create(&txn).Error
	})
	return out, err
}

func (s *WalletService) ListTransactions(userID string) ([]models.Transaction, error) {
	var txns []models.Transaction
	err := s.db.Where("user_id = ?", userID).Order("created_at DESC").Find(&txns).Error
	return txns, err
}
