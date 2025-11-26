package api

import (
	"net/http"
	"strconv"
	"time"
	"github.com/gin-gonic/gin"
	"github.com/unki/backend/config"
	"github.com/unki/backend/models"
)

// GetCards 获取用户的所有闪卡
func GetCards(c *gin.Context) {
	userID := c.MustGet("user_id").(uint)
	
	var flashcards []models.Flashcard
	if err := config.GetDB().Where("user_id = ?", userID).Find(&flashcards).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "获取闪卡失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"flashcards": flashcards,
	})
}

// CreateCard 创建闪卡
func CreateCard(c *gin.Context) {
	userID := c.MustGet("user_id").(uint)
	
	var input struct {
		Front string `json:"front" binding:"required"`
		Back  string `json:"back" binding:"required"`
		Deck  string `json:"deck"`
		Tags  string `json:"tags"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	flashcard := models.Flashcard{
		UserID:     userID,
		Front:      input.Front,
		Back:       input.Back,
		Deck:       input.Deck,
		Tags:       input.Tags,
		NextReview: time.Now(), // 新卡片立即可以复习
	}

	if err := config.GetDB().Create(&flashcard).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "创建闪卡失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":   "闪卡创建成功",
		"flashcard": flashcard,
	})
}

// UpdateCard 更新闪卡
func UpdateCard(c *gin.Context) {
	userID := c.MustGet("user_id").(uint)
	cardID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的卡片ID"})
		return
	}

	var input struct {
		Front *string `json:"front"`
		Back  *string `json:"back"`
		Deck  *string `json:"deck"`
		Tags  *string `json:"tags"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var flashcard models.Flashcard
	if err := config.GetDB().Where("id = ? AND user_id = ?", cardID, userID).First(&flashcard).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "闪卡不存在"})
		return
	}

	updates := make(map[string]interface{})
	if input.Front != nil {
		updates["front"] = *input.Front
	}
	if input.Back != nil {
		updates["back"] = *input.Back
	}
	if input.Deck != nil {
		updates["deck"] = *input.Deck
	}
	if input.Tags != nil {
		updates["tags"] = *input.Tags
	}

	if err := config.GetDB().Model(&flashcard).Updates(updates).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "更新闪卡失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":   "闪卡更新成功",
		"flashcard": flashcard,
	})
}

// DeleteCard 删除闪卡
func DeleteCard(c *gin.Context) {
	userID := c.MustGet("user_id").(uint)
	cardID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的卡片ID"})
		return
	}

	var flashcard models.Flashcard
	if err := config.GetDB().Where("id = ? AND user_id = ?", cardID, userID).First(&flashcard).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "闪卡不存在"})
		return
	}

	if err := config.GetDB().Delete(&flashcard).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "删除闪卡失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "闪卡删除成功",
	})
}