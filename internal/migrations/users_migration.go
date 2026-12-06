package migrations

import (
	"time"

	"gorm.io/gorm"
)

type UsersMigration struct {
	ID        uint64    `gorm:"column:id; primary_key;auto_increment; not null"`
	UUID      string    `gorm:"column:uuid; unique_index; not null"`
	Name      string    `gorm:"column:name; type:varchar(255)"`
	CreatedAt time.Time `gorm:"column:created_at; type:timestamp"`
}

func (UsersMigration) TableName() string {
	return "users"
}

func (UsersMigration) Migrate(db *gorm.DB) error {
	return db.AutoMigrate(&UsersMigration{})
}
