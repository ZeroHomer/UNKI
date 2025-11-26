import React from 'react';
import { Typography, Card, Row, Col, Button } from 'antd';
import { ArrowRightOutlined } from '@ant-design/icons';

const { Title, Paragraph } = Typography;

const HomePage: React.FC = () => {
  return (
    <div>
      <div style={{ textAlign: 'center', marginBottom: '40px' }}>
        <Title level={2}>欢迎来到我的项目</Title>
        <Paragraph type="secondary" style={{ fontSize: '16px' }}>
          这是一个使用 React 和 Taro 构建的现代化应用，支持 H5 和微信小程序
        </Paragraph>
      </div>

      <Row gutter={[24, 24]}>
        <Col xs={24} md={8}>
          <Card 
            title="前端技术栈" 
            hoverable
            style={{ height: '100%' }}
          >
            <Paragraph>
              使用 React、TypeScript 和 Ant Design 构建现代化用户界面
            </Paragraph>
            <Button type="link" icon={<ArrowRightOutlined />}>
              了解更多
            </Button>
          </Card>
        </Col>
        <Col xs={24} md={8}>
          <Card 
            title="跨平台支持" 
            hoverable
            style={{ height: '100%' }}
          >
            <Paragraph>
              一套代码同时支持 H5 页面和微信小程序
            </Paragraph>
            <Button type="link" icon={<ArrowRightOutlined />}>
              了解更多
            </Button>
          </Card>
        </Col>
        <Col xs={24} md={8}>
          <Card 
            title="云原生部署" 
            hoverable
            style={{ height: '100%' }}
          >
            <Paragraph>
              使用阿里云 Serverless 服务进行部署
            </Paragraph>
            <Button type="link" icon={<ArrowRightOutlined />}>
              了解更多
            </Button>
          </Card>
        </Col>
      </Row>

      <div style={{ marginTop: '40px', textAlign: 'center' }}>
        <Title level={3}>项目特色</Title>
        <Row gutter={[32, 32]} style={{ marginTop: '20px' }}>
          <Col xs={24} md={6}>
            <div style={{ padding: '20px' }}>
              <div style={{ fontSize: '24px', marginBottom: '10px' }}>⚡</div>
              <Title level={5}>高性能</Title>
              <Paragraph type="secondary">优化的渲染和加载性能</Paragraph>
            </div>
          </Col>
          <Col xs={24} md={6}>
            <div style={{ padding: '20px' }}>
              <div style={{ fontSize: '24px', marginBottom: '10px' }}>📱</div>
              <Title level={5}>响应式</Title>
              <Paragraph type="secondary">适配各种设备屏幕尺寸</Paragraph>
            </div>
          </Col>
          <Col xs={24} md={6}>
            <div style={{ padding: '20px' }}>
              <div style={{ fontSize: '24px', marginBottom: '10px' }}>☁️</div>
              <Title level={5}>云原生</Title>
              <Paragraph type="secondary">Serverless 架构部署</Paragraph>
            </div>
          </Col>
          <Col xs={24} md={6}>
            <div style={{ padding: '20px' }}>
              <div style={{ fontSize: '24px', marginBottom: '10px' }}>🔒</div>
              <Title level={5}>安全可靠</Title>
              <Paragraph type="secondary">完善的安全机制</Paragraph>
            </div>
          </Col>
        </Row>
      </div>
    </div>
  );
};

export default HomePage;