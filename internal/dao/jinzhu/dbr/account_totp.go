package dbr

import (
	"errors"

	"gorm.io/gorm"
)

// AccountTOTP is the stored second factor. Never serialize its contents to clients.
type AccountTOTP struct {
	UserID         int64  `gorm:"primaryKey" json:"-"`
	EncryptedSeed  []byte `json:"-"`
	LastStep       int64  `json:"-"`
	RecoveryHashes []byte `gorm:"type:jsonb" json:"-"`
}

func FindTOTP(tx *gorm.DB, uid int64) (*AccountTOTP, error) {
	var row AccountTOTP
	err := tx.Where("user_id = ?", uid).Take(&row).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &row, err
}

// The caller holds the user row lock. Apply the proof in the transaction
// that also commits the protected operation (login, password reset, etc.).
func (factor *AccountTOTP) Consume(tx *gorm.DB, verify func(*AccountTOTP) error) error {
	if err := verify(factor); err != nil {
		return err
	}
	res := tx.Model(factor).Updates(map[string]any{
		"last_step":       factor.LastStep,
		"recovery_hashes": string(factor.RecoveryHashes),
	})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected != 1 {
		return gorm.ErrRecordNotFound
	}
	return nil
}
