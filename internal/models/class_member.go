package models

import "time"

// ClassMember represents a row in class_members.
type ClassMember struct {
	ID            int64     `gorm:"primaryKey;generated:identity"`
	UserID        int64     `gorm:"not null;uniqueIndex:class_members_user_class_unique,priority:1;index:class_members_class_user_idx,priority:2"`
	ClassID       int64     `gorm:"not null;uniqueIndex:class_members_user_class_unique,priority:2;index:class_members_class_user_idx,priority:1"`
	TransactionID int64     `gorm:"not null;unique"`
	JoinedAt      time.Time `gorm:"type:timestamptz;not null;default:now()"`
	User          *User     `gorm:"foreignKey:UserID;references:ID;constraint:class_members_user_fk,OnUpdate:RESTRICT,OnDelete:RESTRICT"`
	Class         *Class    `gorm:"foreignKey:ClassID;references:ID;constraint:class_members_class_fk,OnUpdate:RESTRICT,OnDelete:RESTRICT"`
	// The order must belong to the same student and class as the membership.
	Transaction *Transaction `gorm:"foreignKey:TransactionID,UserID,ClassID;references:ID,UserID,ClassID;constraint:class_members_transaction_fk,OnUpdate:RESTRICT,OnDelete:RESTRICT"`
}
