import { Component } from 'react'
import { View, Text, Button } from '@tarojs/components'
import './index.css'

interface IndexState {
  motto: string
}

class Index extends Component<{}, IndexState> {
  constructor(props: {}) {
    super(props)
    this.state = {
      motto: 'Hello Unki!'
    }
  }

  render() {
    return (
      <View className="container">
        <View className="card">
          <Text className="title">Unki - 智能记忆助手</Text>
          <Text className="subtitle">基于Anki算法的高效学习工具</Text>
          
          <View className="actions">
            <Button className="btn btn-primary" onClick={() => console.log('开始学习')}>
              开始学习
            </Button>
            <Button className="btn btn-secondary" onClick={() => console.log('复习')}>
              复习卡片
            </Button>
          </View>
        </View>
        
        <View className="card">
          <Text className="section-title">学习统计</Text>
          <View className="stats">
            <View className="stat-item">
              <Text className="stat-number">0</Text>
              <Text className="stat-label">今日复习</Text>
            </View>
            <View className="stat-item">
              <Text className="stat-number">0</Text>
              <Text className="stat-label">累计卡片</Text>
            </View>
            <View className="stat-item">
              <Text className="stat-number">0%</Text>
              <Text className="stat-label">掌握率</Text>
            </View>
          </View>
        </View>
      </View>
    )
  }
}

export default Index