package models

import (
	"gorm.io/gorm"
	"github.com/satori/go.uuid"
)

type User struct {
	ID       string `json:"id" gorm:"primaryKey"`
	Username string `json:"username" gorm:"uniqueIndex;not null"`
	Email    string `json:"email" gorm:"uniqueIndex;not null"`
	Password string `json:"password" gorm:"not null"`
	Nickname string `json:"nickname"`
	Avatar   string `json:"avatar"`
	Status   int    `json:"status"` // 0: 正常, 1: 禁用
	BaseModel
}

type BaseModel struct {
	gorm.Model
}

// BeforeCreate 在创建用户前生成UUID
func (u *User) BeforeCreate(tx *gorm.DB) error {
	u.ID = uuid.NewV4().String()
	return nil
}