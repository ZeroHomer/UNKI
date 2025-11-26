package models

import (
	"time"
	"golang.org/x/crypto/bcrypt"
	"github.com/jinzhu/gorm"
)

// User 用户模型
type User struct {
	ID        uint      `json:"id" gorm:"primary_key"`
	Username  string    `json:"username" gorm:"unique;not null"`
	Email     string    `json:"email" gorm:"unique;not null"`
	Password  string    `json:"password" gorm:"not null"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	
	// 关联关系
	Flashcards []Flashcard `json:"-" gorm:"foreignkey:UserID"`
	Reviews    []Review    `json:"-" gorm:"foreignkey:UserID"`
}

// HashPassword 对密码进行哈希处理
func (u *User) HashPassword(password string) error {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), 14)
	if err != nil {
		return err
	}
	u.Password = string(bytes)
	return nil
}

// CheckPassword 检查密码是否正确
func (u *User) CheckPassword(password string) error {
	return bcrypt.CompareHashAndPassword([]byte(u.Password), []byte(password))
}

// TableName 指定表名
func (User) TableName() string {
	return "users"
}

// BeforeCreate 在创建用户前对密码进行哈希
func (u *User) BeforeCreate(scope *gorm.Scope) error {
	if u.Password != "" {
		return u.HashPassword(u.Password)
	}
	return nil
}