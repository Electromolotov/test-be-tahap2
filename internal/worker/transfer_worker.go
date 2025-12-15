package worker

import (
	"context"
	"log"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"wallet-api/internal/config"
	"wallet-api/internal/models"
)

func StartTransferWorker(ctx context.Context, cfg config.Config, db *gorm.DB) {
	ticker := time.NewTicker(cfg.TransferPollEvery)
	defer ticker.Stop()

	log.Printf("transfer worker started; poll every %s", cfg.TransferPollEvery)
	for {
		select {
		case <-ctx.Done():
			log.Println("transfer worker stopped")
			return
		case <-ticker.C:
			processBatch(ctx, cfg, db)
		}
	}
}

func processBatch(ctx context.Context, cfg config.Config, db *gorm.DB) {
	var transfers []models.Transfer
	// select pending transfers
	if err := db.Where("status = ?", models.TransferPending).
		Order("created_at ASC").Limit(cfg.TransferBatchSize).
		Find(&transfers).Error; err != nil {
		log.Printf("transfer worker query error: %v", err)
		return
	}
	for _, tr := range transfers {
		select {
		case <-ctx.Done():
			return
		default:
		}
		if err := processOne(db, tr.ID); err != nil {
			log.Printf("transfer %s process error: %v", tr.ID, err)
		}
	}
}

func processOne(db *gorm.DB, transferID string) error {
	return db.Transaction(func(tx *gorm.DB) error {
		var tr models.Transfer
		// lock the transfer row to avoid double processing
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&tr, "id = ?", transferID).Error; err != nil {
			return err
		}
		if tr.Status != models.TransferPending {
			return nil
		}

		// lock receiver and update balance
		var receiver models.User
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&receiver, "id = ?", tr.ToUserID).Error; err != nil {
			tr.Status = models.TransferFailed
			_ = tx.Save(&tr).Error
			return err
		}
		before := receiver.Balance
		after := before + tr.Amount
		receiver.Balance = after
		if err := tx.Save(&receiver).Error; err != nil {
			return err
		}

		// credit transaction for receiver
		trID := tr.ID
		txn := models.Transaction{
			UserID:          receiver.ID,
			Status:          "SUCCESS",
			TransactionType: models.TxnCredit,
			Amount:          tr.Amount,
			Remarks:         tr.Remarks,
			BalanceBefore:   before,
			BalanceAfter:    after,
			TransferID:      &trID,
		}
		if err := tx.Create(&txn).Error; err != nil {
			return err
		}

		tr.Status = models.TransferSuccess
		return tx.Save(&tr).Error
	})
}
