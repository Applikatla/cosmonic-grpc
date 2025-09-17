package db

import "gorm.io/gorm"

// hello entity
type Hello struct {
	Id      int64  `gorm:"primaryKey;type:bigserial" json:"id"`
	Message string `gorm:"not null" json:"message"`
}

// Automigration
func AutoMigrate(db *gorm.DB) error {
	return db.AutoMigrate(&Hello{})
}
