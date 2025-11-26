import { Component } from 'react'
import { View, Text, Button, Swiper, SwiperItem } from '@tarojs/components'
import './index.css'

interface ReviewState {
  cards: Array<{
    id: number
    front: string
    back: string
  }>
  currentCardIndex: number
  showBack: boolean
  reviewStats: {
    total: number
    reviewed: number
    due: number
  }
}

class Review extends Component<{}, ReviewState> {
  constructor(props: {}) {
    super(props)
    this.state = {
      cards: [
        { id: 1, front: 'JavaScript的全称是什么？', back: 'JavaScript (JS)' },
        { id: 2, front: 'React是什么？', back: '一个用于构建用户界面的JavaScript库' },
        { id: 3, front: 'Taro是什么？', back: '一个开放式跨端跨框架解决方案' }
      ],
      currentCardIndex: 0,
      showBack: false,
      reviewStats: {
        total: 10,
        reviewed: 3,
        due: 7
      }
    }
  }

  // 显示卡片背面
  showCardBack = () => {
    this.setState({ showBack: true })
  }

  // 提交复习评分
  submitGrade = (grade: number) => {
    console.log(`评分: ${grade}`)
    // 这里应该调用API提交评分
    this.nextCard()
  }

  // 下一张卡片
  nextCard = () => {
    const { currentCardIndex, cards } = this.state
    if (currentCardIndex < cards.length - 1) {
      this.setState({
        currentCardIndex: currentCardIndex + 1,
        showBack: false
      })
    } else {
      // 复习完成
      console.log('复习完成')
    }
  }

  // 上一张卡片
  prevCard = () => {
    const { currentCardIndex } = this.state
    if (currentCardIndex > 0) {
      this.setState({
        currentCardIndex: currentCardIndex - 1,
        showBack: false
      })
    }
  }

  render() {
    const { cards, currentCardIndex, showBack, reviewStats } = this.state
    const currentCard = cards[currentCardIndex]

    return (
      <View className="review-container">
        <View className="review-header">
          <Text className="review-title">复习卡片</Text>
          <View className="review-progress">
            <Text className="progress-text">
              {currentCardIndex + 1} / {cards.length}
            </Text>
          </View>
        </View>

        <View className="review-stats">
          <View className="stat-item">
            <Text className="stat-number">{reviewStats.due}</Text>
            <Text className="stat-label">待复习</Text>
          </View>
          <View className="stat-item">
            <Text className="stat-number">{reviewStats.reviewed}</Text>
            <Text className="stat-label">已复习</Text>
          </View>
          <View className="stat-item">
            <Text className="stat-number">{reviewStats.total}</Text>
            <Text className="stat-label">总计</Text>
          </View>
        </View>

        <View className="card-container">
          <View className="flashcard">
            <View className="card-content">
              <Text className="card-question">
                {currentCard ? currentCard.front : '没有更多卡片'}
              </Text>
              
              {showBack && currentCard && (
                <Text className="card-answer">{currentCard.back}</Text>
              )}
            </View>
            
            {!showBack ? (
              <Button className="show-answer-btn" onClick={this.showCardBack}>
                显示答案
              </Button>
            ) : (
              <View className="rating-buttons">
                <Button className="btn btn-again" onClick={() => this.submitGrade(0)}>
                  再来一次
                </Button>
                <Button className="btn btn-hard" onClick={() => this.submitGrade(1)}>
                  有点难
                </Button>
                <Button className="btn btn-good" onClick={() => this.submitGrade(2)}>
                  还不错
                </Button>
                <Button className="btn btn-easy" onClick={() => this.submitGrade(3)}>
                  很简单
                </Button>
              </View>
            )}
          </View>
        </View>

        <View className="navigation-buttons">
          <Button className="btn btn-secondary" onClick={this.prevCard} disabled={currentCardIndex === 0}>
            上一张
          </Button>
          <Button className="btn btn-secondary" onClick={this.nextCard} disabled={currentCardIndex === cards.length - 1}>
            下一张
          </Button>
        </View>
      </View>
    )
  }
}

export default Review