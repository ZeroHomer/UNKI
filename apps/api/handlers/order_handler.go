package handlers

import (
	"net/http"
	"strconv"
	"api/models"
	"api/services"

	"github.com/gin-gonic/gin"
)

// GetOrders 获取订单列表
func GetOrders(c *gin.Context) {
	pageStr := c.DefaultQuery("page", "1")
	page, err := strconv.Atoi(pageStr)
	if err != nil || page < 1 {
		page = 1
	}

	pageSizeStr := c.DefaultQuery("pageSize", "10")
	pageSize, err := strconv.Atoi(pageSizeStr)
	if err != nil || pageSize < 1 {
		pageSize = 10
	}
	if pageSize > 100 {
		pageSize = 100
	}

	var orders []models.Order
	var total int64

	// 查询总数
	services.DB.Model(&models.Order{}).Count(&total)

	// 查询数据
	offset := (page - 1) * pageSize
	if err := services.DB.Offset(offset).Limit(pageSize).Find(&orders).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code": http.StatusInternalServerError,
			"msg":  "获取订单列表失败",
			"data": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"msg":  "获取成功",
		"data": gin.H{
			"list": orders,
			"pagination": gin.H{
				"page":     page,
				"pageSize": pageSize,
				"total":    total,
				"pages":    (total + int64(pageSize) - 1) / int64(pageSize),
			},
		},
	})
}

// GetOrder 获取单个订单
func GetOrder(c *gin.Context) {
	id := c.Param("id")

	var order models.Order
	if err := services.DB.Where("id = ?", id).First(&order).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"code": http.StatusNotFound,
			"msg":  "订单不存在",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"msg":  "获取成功",
		"data": order,
	})
}

// CreateOrder 创建订单
func CreateOrder(c *gin.Context) {
	var req struct {
		UserID   string  `json:"user_id" binding:"required"`
		ProductID string `json:"product_id" binding:"required"`
		Amount   float64 `json:"amount" binding:"required"`
		Quantity int     `json:"quantity" binding:"required"`
		Address  string  `json:"address"`
		Remark   string  `json:"remark"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code": http.StatusBadRequest,
			"msg":  "请求参数错误",
			"data": err.Error(),
		})
		return
	}

	order := models.Order{
		UserID:    req.UserID,
		ProductID: req.ProductID,
		Amount:    req.Amount,
		Quantity:  req.Quantity,
		Status:    0, // 待付款
		Address:   req.Address,
		Remark:    req.Remark,
	}

	if err := services.DB.Create(&order).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code": http.StatusInternalServerError,
			"msg":  "创建订单失败",
			"data": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"msg":  "创建成功",
		"data": order,
	})
}

// UpdateOrder 更新订单
func UpdateOrder(c *gin.Context) {
	id := c.Param("id")

	var req struct {
		Status  int    `json:"status"`
		Address string `json:"address"`
		Remark  string `json:"remark"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code": http.StatusBadRequest,
			"msg":  "请求参数错误",
			"data": err.Error(),
		})
		return
	}

	updates := make(map[string]interface{})
	if req.Status != 0 {
		updates["status"] = req.Status
	}
	if req.Address != "" {
		updates["address"] = req.Address
	}
	if req.Remark != "" {
		updates["remark"] = req.Remark
	}

	if err := services.DB.Model(&models.Order{}).Where("id = ?", id).Updates(updates).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code": http.StatusInternalServerError,
			"msg":  "更新订单失败",
			"data": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"msg":  "更新成功",
		"data": nil,
	})
}

// DeleteOrder 删除订单
func DeleteOrder(c *gin.Context) {
	id := c.Param("id")

	if err := services.DB.Where("id = ?", id).Delete(&models.Order{}).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code": http.StatusInternalServerError,
			"msg":  "删除订单失败",
			"data": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"msg":  "删除成功",
		"data": nil,
	})
}