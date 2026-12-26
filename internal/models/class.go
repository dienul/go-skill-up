package models

import "time"

// Class represents a row in classes.
type Class struct {
	ID          int64  `gorm:"primaryKey;generated:identity;index:classes_status_id_idx,priority:2"`
	AdminID     int64  `gorm:"not null;index:classes_admin_id_idx"`
	Name        string `gorm:"not null;check:classes_name_not_blank,name ~ '[^[:space:]]'"`
	Description string `gorm:"not null;check:classes_description_not_blank,description ~ '[^[:space:]]'"`
	Category    string `gorm:"not null;check:classes_category_not_blank,category ~ '[^[:space:]]'"`
	// Keep decimal money exact instead of rounding through a float.
	Price     string    `gorm:"type:numeric(14,2);not null;check:classes_price_positive,price > 0 AND price <> 'NaN'::numeric"`
	Status    string    `gorm:"default:inactive;index:classes_status_id_idx,priority:1;not null;check:classes_status_valid,status IN ('active', 'inactive')"`
	CreatedAt time.Time `gorm:"type:timestamptz;not null;default:now()"`
	UpdatedAt time.Time `gorm:"type:timestamptz;not null;default:now()"`
	Admin     *User     `gorm:"foreignKey:AdminID;references:ID;constraint:classes_admin_fk,OnUpdate:RESTRICT,OnDelete:RESTRICT"`
}
