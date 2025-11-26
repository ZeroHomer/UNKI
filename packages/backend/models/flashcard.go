package models

import (
	"time"
	"github.com/jinzhu/gorm"
)

// Flashcard 闪卡模型
type Flashcard struct {
	ID          uint      `json:"id" gorm:"primary_key"`
	UserID      uint      `json:"user_id" gorm:"not null"`
	Front       string    `json:"front" gorm:"not null"`
	Back        string    `json:"back" gorm:"not null"`
	Deck        string    `json:"deck"`
	Tags        string    `json:"tags"` // 逗号分隔的标签
	EaseFactor  float64   `json:"ease_factor" gorm:"default:2.5"` // 容易因子
	Interval    int       `json:"interval" gorm:"default:1"`      // 复习间隔（天）
	Reps        int       `json:"reps" gorm:"default:0"`          // 总复习次数
	Lapses      int       `json:"lapses" gorm:"default:0"`        // 失败次数
	NextReview  time.Time `json:"next_review"`                    // 下次复习时间
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`

	// 关联关系
	User   User   `json:"-" gorm:"foreignkey:UserID"`
	Reviews []Review `json:"-" gorm:"foreignkey:FlashcardID"`
}

// TableName 指定表名
func (Flashcard) TableName() string {
	return "flashcards"
}

// BeforeCreate 在创建闪卡前设置默认下次复习时间
func (f *Flashcard) BeforeCreate(scope *gorm.Scope) error {
	if f.NextReview.IsZero() {
		f.NextReview = time.Now()
	}
	return nil
}

// BeforeUpdate 在更新闪卡前更新时间
func (f *Flashcard) BeforeUpdate(scope *gorm.Scope) error {
	f.UpdatedAt = time.Now()
	return nil
}