import { Component, PropsWithChildren } from 'react'
import './app.css'

class App extends Component<PropsWithChildren> {
  componentDidMount() {}

  componentDidShow() {}

  componentDidHide() {}

  render() {
    // 在 H5 端可以通过「渲染函数」或「组件」来返回内容
    // 如果返回的是组件，需要在 render 方法中将 props.children 渲染
    // 如果返回的是「渲染函数」，则需要将 props.children 作为参数传入
    return this.props.children
  }
}

export default App