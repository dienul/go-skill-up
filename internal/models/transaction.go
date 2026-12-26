package models

import "time"

// Transaction represents a row in transactions.
type Transaction struct {
	ID              int64      `gorm:"primaryKey;generated:identity;uniqueIndex:transactions_id_user_class_unique,priority:1"`
	UserID          int64      `gorm:"not null;uniqueIndex:transactions_id_user_class_unique,priority:2;index:transactions_user_date_idx,priority:1"`
	ClassID         int64      `gorm:"not null;uniqueIndex:transactions_id_user_class_unique,priority:3;index:transactions_class_status_date_idx,priority:1"`
	Name            string     `gorm:"not null;check:transactions_name_not_blank,name ~ '[^[:space:]]'"`
	OrderID         string     `gorm:"unique;not null;check:transactions_order_id_not_blank,order_id ~ '[^[:space:]]'"`
	Amount          string     `gorm:"type:numeric(14,2);not null;check:transactions_amount_positive,amount > 0 AND amount <> 'NaN'::numeric"`
	Status          string     `gorm:"default:pending;index:transactions_class_status_date_idx,priority:2;not null;check:transactions_status_valid,status IN ('pending', 'paid', 'failed', 'expired')"`
	TransactionDate time.Time  `gorm:"type:timestamptz;not null;default:now();index:transactions_user_date_idx,priority:2,sort:desc;index:transactions_class_status_date_idx,priority:3,sort:desc"`
	PaidAt          *time.Time `gorm:"type:timestamptz;check:transactions_paid_at_matches_status,(status = 'paid') = (paid_at IS NOT NULL)"`
	UpdatedAt       time.Time  `gorm:"type:timestamptz;not null;default:now()"`
	User            *User      `gorm:"foreignKey:UserID;references:ID;constraint:transactions_user_fk,OnUpdate:RESTRICT,OnDelete:RESTRICT"`
	Class           *Class     `gorm:"foreignKey:ClassID;references:ID;constraint:transactions_class_fk,OnUpdate:RESTRICT,OnDelete:RESTRICT"`
}
