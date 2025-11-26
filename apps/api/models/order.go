package models

import (
	"gorm.io/gorm"
	"github.com/satori/go.uuid"
)

type Order struct {
	ID       string  `json:"id" gorm:"primaryKey"`
	UserID   string  `json:"user_id" gorm:"not null"`
	ProductID string `json:"product_id" gorm:"not null"`
	Amount   float64 `json:"amount" gorm:"not null"`
	Quantity int     `json:"quantity" gorm:"not null"`
	Status   int     `json:"status"` // 0: 待付款, 1: 已付款, 2: 配送中, 3: 已完成, 4: 已取消
	Address  string  `json:"address"`
	Remark   string  `json:"remark"`
	BaseModel
}

// BeforeCreate 在创建订单前生成UUID
func (o *Order) BeforeCreate(tx *gorm.DB) error {
	o.ID = uuid.NewV4().String()
	return nil
}