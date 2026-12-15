package dbr

// Verification codes and reset tickets are stored only as keyed hashes.
type ContactVerification struct {
	ID              int64 `gorm:"primaryKey"`
	UserID          int64 `gorm:"index"`
	Mode            string
	Purpose         string  `gorm:"not null;default:bind"`
	Address         string  `gorm:"index"`
	IPHash          string  `gorm:"index"`
	CodeHash        string  `json:"-"`
	ResetTicketHash *string `json:"-"`
	CreatedOn       int64   `gorm:"index"`
	ExpiresOn       int64
	Attempts        int
	Used            bool
	Delivered       bool
}
