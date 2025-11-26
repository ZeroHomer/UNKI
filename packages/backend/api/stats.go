package api

import (
	"net/http"
	"time"
	"github.com/gin-gonic/gin"
	"github.com/unki/backend/config"
	"github.com/unki/backend/models"
)

// GetUserStats 获取用户统计数据
func GetUserStats(c *gin.Context) {
	userID := c.MustGet("user_id").(uint)

	// 计算各种统计数据
	var stats struct {
		TotalCards      int       `json:"total_cards"`
		NewCards        int       `json:"new_cards"`
		DueCards        int       `json:"due_cards"`
		ReviewedToday   int       `json:"reviewed_today"`
		ReviewStreak    int       `json:"review_streak"`
		MasteredCards   int       `json:"mastered_cards"`
		CardsByDeck     []DeckStat `json:"cards_by_deck"`
		ReviewHistory   []ReviewDay `json:"review_history"`
	}

	// 总卡片数
	config.GetDB().Model(&models.Flashcard{}).
		Where("user_id = ?", userID).
		Count(&stats.TotalCards)

	// 新卡片数（复习次数为0的卡片）
	config.GetDB().Model(&models.Flashcard{}).
		Where("user_id = ? AND reps = 0", userID).
		Count(&stats.NewCards)

	// 待复习卡片数
	config.GetDB().Model(&models.Flashcard{}).
		Where("user_id = ? AND next_review <= ?", userID, time.Now()).
		Count(&stats.DueCards)

	// 今日复习数
	config.GetDB().Model(&models.Review{}).
		Where("user_id = ? AND DATE(review_time) = DATE(?)", userID, time.Now()).
		Count(&stats.ReviewedToday)

	// 掌握的卡片数（复习次数大于等于3且容易因子>=2.5）
	config.GetDB().Model(&models.Flashcard{}).
		Where("user_id = ? AND reps >= 3 AND ease_factor >= ?", userID, 2.5).
		Count(&stats.MasteredCards)

	// 按甲统计卡片数
	var decks []struct {
		Deck  string
		Count int
	}
	config.GetDB().Table("flashcards").
		Select("COALESCE(deck, '未分类') as deck, COUNT(*) as count").
		Where("user_id = ?", userID).
		Group("COALESCE(deck, '未分类')").
		Scan(&decks)

	for _, d := range decks {
		stats.CardsByDeck = append(stats.CardsByDeck, DeckStat{
			Name:  d.Deck,
			Count: d.Count,
		})
	}

	// 最近7天的复习历史
	var reviewHistory []struct {
		Date  time.Time
		Count int
	}
	config.GetDB().Table("reviews").
		Select("DATE(review_time) as date, COUNT(*) as count").
		Where("user_id = ? AND review_time >= ?", userID, time.Now().AddDate(0, 0, -7)).
		Group("DATE(review_time)").
		Order("date DESC").
		Scan(&reviewHistory)

	for _, rh := range reviewHistory {
		stats.ReviewHistory = append(stats.ReviewHistory, ReviewDay{
			Date:  rh.Date.Format("2006-01-02"),
			Count: rh.Count,
		})
	}

	c.JSON(http.StatusOK, gin.H{
		"stats": stats,
	})
}

// DeckStat 甲统计
type DeckStat struct {
	Name  string `json:"name"`
	Count int    `json:"count"`
}

// ReviewDay 复习日期统计
type ReviewDay struct {
	Date  string `json:"date"`
	Count int    `json:"count"`
}