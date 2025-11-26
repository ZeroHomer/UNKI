package models

import (
	"gorm.io/gorm"
	"github.com/satori/go.uuid"
)

type Product struct {
	ID          string  `json:"id" gorm:"primaryKey"`
	Name        string  `json:"name" gorm:"not null"`
	Description string  `json:"description"`
	Price       float64 `json:"price" gorm:"not null"`
	Image       string  `json:"image"`
	Rating      float64 `json:"rating" gorm:"default:0"`
	Stock       int     `json:"stock" gorm:"default:0"`
	Status      int     `json:"status"` // 0: 上架, 1: 下架
	BaseModel
}

// BeforeCreate 在创建产品前生成UUID
func (p *Product) BeforeCreate(tx *gorm.DB) error {
	p.ID = uuid.NewV4().String()
	return nil
}