package model

import "gorm.io/gorm"

// Users users表模型
type Users struct {
	gorm.Model
	Id          int64  `gorm:"column:id;not null" json:"id" validate:"required,max=255"`
	Uid         string `gorm:"column:uid;not null" json:"uid" validate:"required,max=255"`
	Slat        string `gorm:"column:slat;not null" json:"slat" validate:"required,max=255"`
	Seed        int    `gorm:"column:seed;not null" json:"seed" validate:"required"`
	PublicKey   string `gorm:"column:public_key;not null" json:"public_key" validate:"required"`
	LastJournal int    `gorm:"column:last_journal" json:"last_journal" validate:"required"`
	Vector      string `gorm:"column:vector;not null" json:"vector" validate:"required"`
}

func (Users) TableName() string {
	return "users"
}
