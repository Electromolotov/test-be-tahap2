package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type User struct {
	ID          string `gorm:"type:uuid;primaryKey" json:"user_id"`
	FirstName   string `json:"first_name"`
	LastName    string `json:"last_name"`
	PhoneNumber string `gorm:"uniqueIndex;not null" json:"phone_number"`
	Address     string `json:"address"`
	PINHash     string `json:"-"`
	Balance     int64  `gorm:"not null;default:0" json:"-"`
	CreatedAt   time.Time `json:"created_date"`
	UpdatedAt   time.Time `json:"updated_date"`
}

func (u *User) BeforeCreate(tx *gorm.DB) error {
	if u.ID == "" {
		u.ID = uuid.NewString()
	}
	return nil
}

type TopUp struct {
	ID            string    `gorm:"type:uuid;primaryKey" json:"top_up_id"`
	UserID        string    `gorm:"type:uuid;index;not null" json:"user_id"`
	Amount        int64     `gorm:"not null" json:"amount_top_up"`
	BalanceBefore int64     `gorm:"not null" json:"balance_before"`
	BalanceAfter  int64     `gorm:"not null" json:"balance_after"`
	CreatedAt     time.Time `json:"created_date"`
}

func (t *TopUp) BeforeCreate(tx *gorm.DB) error {
	if t.ID == "" {
		t.ID = uuid.NewString()
	}
	return nil
}

type Payment struct {
	ID            string    `gorm:"type:uuid;primaryKey" json:"payment_id"`
	UserID        string    `gorm:"type:uuid;index;not null" json:"user_id"`
	Amount        int64     `gorm:"not null" json:"amount"`
	Remarks       string    `gorm:"not null" json:"remarks"`
	BalanceBefore int64     `gorm:"not null" json:"balance_before"`
	BalanceAfter  int64     `gorm:"not null" json:"balance_after"`
	CreatedAt     time.Time `json:"created_date"`
}

func (p *Payment) BeforeCreate(tx *gorm.DB) error {
	if p.ID == "" {
		p.ID = uuid.NewString()
	}
	return nil
}

type TransferStatus string

const (
	TransferPending TransferStatus = "PENDING"
	TransferSuccess TransferStatus = "SUCCESS"
	TransferFailed  TransferStatus = "FAILED"
)

type Transfer struct {
	ID            string         `gorm:"type:uuid;primaryKey" json:"transfer_id"`
	FromUserID    string         `gorm:"type:uuid;index;not null" json:"from_user_id"`
	ToUserID      string         `gorm:"type:uuid;index;not null" json:"target_user"`
	Amount        int64          `gorm:"not null" json:"amount"`
	Remarks       string         `gorm:"not null" json:"remarks"`
	BalanceBefore int64          `gorm:"not null" json:"balance_before"`
	BalanceAfter  int64          `gorm:"not null" json:"balance_after"`
	Status        TransferStatus `gorm:"type:varchar(16);not null;default:'PENDING'" json:"status"`
	CreatedAt     time.Time      `json:"created_date"`
	UpdatedAt     time.Time      `json:"updated_date"`
}

func (t *Transfer) BeforeCreate(tx *gorm.DB) error {
	if t.ID == "" {
		t.ID = uuid.NewString()
	}
	return nil
}

type TransactionType string

const (
	TxnCredit TransactionType = "CREDIT"
	TxnDebit  TransactionType = "DEBIT"
)

type Transaction struct {
	ID              uint64          `gorm:"primaryKey;autoIncrement" json:"-"`
	UserID          string          `gorm:"type:uuid;index;not null" json:"user_id"`
	Status          string          `gorm:"type:varchar(16);not null" json:"status"`
	TransactionType TransactionType `gorm:"type:varchar(8);not null" json:"transaction_type"`
	Amount          int64           `gorm:"not null" json:"amount"`
	Remarks         string          `gorm:"not null" json:"remarks"`
	BalanceBefore   int64           `gorm:"not null" json:"balance_before"`
	BalanceAfter    int64           `gorm:"not null" json:"balance_after"`
	TopUpID         *string         `gorm:"type:uuid" json:"top_up_id,omitempty"`
	PaymentID       *string         `gorm:"type:uuid" json:"payment_id,omitempty"`
	TransferID      *string         `gorm:"type:uuid" json:"transfer_id,omitempty"`
	CreatedAt       time.Time       `json:"created_date"`
}
