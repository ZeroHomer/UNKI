package models

import (
	"time"
	"github.com/jinzhu/gorm"
)

// Review 复习记录模型
type Review struct {
	ID           uint      `json:"id" gorm:"primary_key"`
	UserID       uint      `json:"user_id" gorm:"not null"`
	FlashcardID  uint      `json:"flashcard_id" gorm:"not null"`
	Grade        int       `json:"grade"`        // 0-4: again, hard, good, easy, very easy
	EaseFactor   float64   `json:"ease_factor"`  // 复习后的容易因子
	Interval     int       `json:"interval"`     // 复习后的间隔
	NextReview   time.Time `json:"next_review"`  // 下次复习时间
	ReviewTime   time.Time `json:"review_time"`  // 复习时间
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`

	// 关联关系
	User      User      `json:"-" gorm:"foreignkey:UserID"`
	Flashcard Flashcard `json:"-" gorm:"foreignkey:FlashcardID"`
}

// TableName 指定表名
func (Review) TableName() string {
	return "reviews"
}

// BeforeCreate 在创建复习记录前设置时间
func (r *Review) BeforeCreate(scope *gorm.Scope) error {
	if r.ReviewTime.IsZero() {
		r.ReviewTime = time.Now()
	}
	if r.NextReview.IsZero() {
		r.NextReview = time.Now()
	}
	return nil
}