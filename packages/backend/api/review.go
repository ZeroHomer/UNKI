package api

import (
	"math"
	"net/http"
	"strconv"
	"time"
	"github.com/gin-gonic/gin"
	"github.com/unki/backend/config"
	"github.com/unki/backend/models"
)

// GetReviewCards 获取待复习的卡片
func GetReviewCards(c *gin.Context) {
	userID := c.MustGet("user_id").(uint)
	
	var flashcards []models.Flashcard
	// 获取所有需要复习的卡片（包括新卡片和到期的卡片）
	if err := config.GetDB().Where("user_id = ? AND next_review <= ?", userID, time.Now()).Find(&flashcards).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "获取待复习卡片失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"flashcards": flashcards,
	})
}

// ReviewCard 复习卡片并更新间隔
func ReviewCard(c *gin.Context) {
	userID := c.MustGet("user_id").(uint)
	cardID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的卡片ID"})
		return
	}

	var input struct {
		Grade int `json:"grade" binding:"required,min=0,max=4"` // 0-4: again, hard, good, easy, very easy
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var flashcard models.Flashcard
	if err := config.GetDB().Where("id = ? AND user_id = ?", cardID, userID).First(&flashcard).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "卡片不存在"})
		return
	}

	// 使用Anki算法更新卡片
	updatedCard := calculateNextReview(&flashcard, input.Grade)

	// 更新卡片信息
	if err := config.GetDB().Model(&flashcard).Updates(map[string]interface{}{
		"ease_factor": updatedCard.EaseFactor,
		"interval":    updatedCard.Interval,
		"reps":        updatedCard.Reps,
		"lapses":      updatedCard.Lapses,
		"next_review": updatedCard.NextReview,
	}).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "更新卡片失败"})
		return
	}

	// 创建复习记录
	review := models.Review{
		UserID:      userID,
		FlashcardID: uint(cardID),
		Grade:       input.Grade,
		EaseFactor:  updatedCard.EaseFactor,
		Interval:    updatedCard.Interval,
		NextReview:  updatedCard.NextReview,
	}

	if err := config.GetDB().Create(&review).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "创建复习记录失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "复习记录成功",
		"card":    flashcard,
		"review":  review,
	})
}

// GetReviewStats 获取复习统计
func GetReviewStats(c *gin.Context) {
	userID := c.MustGet("user_id").(uint)

	var todayCount int
	var totalCards int
	var dueCards int

	// 今日复习数量
	config.GetDB().Model(&models.Review{}).
		Where("user_id = ? AND DATE(review_time) = DATE(?)", userID, time.Now()).
		Count(&todayCount)

	// 总卡片数量
	config.GetDB().Model(&models.Flashcard{}).
		Where("user_id = ?", userID).
		Count(&totalCards)

	// 待复习卡片数量
	config.GetDB().Model(&models.Flashcard{}).
		Where("user_id = ? AND next_review <= ?", userID, time.Now()).
		Count(&dueCards)

	c.JSON(http.StatusOK, gin.H{
		"today_reviews": todayCount,
		"total_cards":   totalCards,
		"due_cards":     dueCards,
	})
}

// calculateNextReview 使用Anki算法计算下次复习时间
func calculateNextReview(card *models.Flashcard, grade int) *models.Flashcard {
	// Anki SM-2 算法的简化版本
	// grade: 0=again, 1=hard, 2=good, 3=easy, 4=very easy
	
	// 根据评分调整容易因子
	var easeFactor float64 = card.EaseFactor
	switch grade {
	case 0: // again
		easeFactor = math.Max(1.3, easeFactor-0.2)
		card.Interval = 1 // 下次1天后复习
		card.Lapses++     // 增加失败次数
	case 1: // hard
		easeFactor = math.Max(1.3, easeFactor-0.15)
		if card.Reps == 0 {
			card.Interval = 1
		} else {
			card.Interval = int(math.Max(2, float64(card.Interval)*1.2))
		}
	case 2: // good
		// 间隔保持不变，但调整容易因子
		if card.Reps == 0 {
			card.Interval = 1
		} else if card.Reps == 1 {
			card.Interval = 6 // 第一次复习后间隔6天
		} else {
			card.Interval = int(float64(card.Interval) * easeFactor)
		}
	case 3: // easy
		easeFactor += 0.15
		if card.Reps == 0 {
			card.Interval = 4
		} else {
			card.Interval = int(float64(card.Interval) * easeFactor * 1.3)
		}
	case 4: // very easy
		easeFactor += 0.3
		if card.Reps == 0 {
			card.Interval = 6
		} else {
			card.Interval = int(float64(card.Interval) * easeFactor * 1.5)
		}
	}

	// 确保容易因子不低于1.3
	easeFactor = math.Max(1.3, easeFactor)
	
	// 更新卡片属性
	card.EaseFactor = easeFactor
	card.Reps++
	card.NextReview = time.Now().AddDate(0, 0, card.Interval)

	return card
}