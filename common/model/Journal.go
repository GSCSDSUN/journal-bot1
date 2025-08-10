package model

import "gorm.io/gorm"

// Journal journal表模型
type Journal struct {
	gorm.Model
	EncryptedJournal string `gorm:"column:encrypted_journal;not null" json:"encrypted_journal" validate:"required"`
	Vector           int    `gorm:"column:vector;not null" json:"vector" validate:"required"`
	Slat             string `gorm:"column:slat;not null" json:"slat" validate:"required,max=255"`
	Seed             int    `gorm:"column:seed;not null" json:"seed" validate:"required"`
}

// TableName 返回Journal的表名
func (Journal) TableName() string {
	return "journal"
}
