import React from 'react';
import { Layout, Menu, Typography, Button } from 'antd';
import { 
  HomeOutlined, 
  AppstoreOutlined, 
  UserOutlined,
  LoginOutlined 
} from '@ant-design/icons';
import { Routes, Route, Link, useLocation } from 'react-router-dom';
import HomePage from './pages/Home';
import ProductsPage from './pages/Products';
import ProfilePage from './pages/Profile';
import './App.css';

const { Header, Content, Footer } = Layout;
const { Title } = Typography;

const App: React.FC = () => {
  const location = useLocation();

  const menuItems = [
    {
      key: '/',
      label: <Link to="/">首页</Link>,
      icon: <HomeOutlined />,
    },
    {
      key: '/products',
      label: <Link to="/products">产品</Link>,
      icon: <AppstoreOutlined />,
    },
    {
      key: '/profile',
      label: <Link to="/profile">个人中心</Link>,
      icon: <UserOutlined />,
    },
  ];

  return (
    <Layout className="layout">
      <Header style={{ display: 'flex', alignItems: 'center' }}>
        <div className="logo" style={{ color: 'white', fontSize: '18px', fontWeight: 'bold', marginRight: '20px' }}>
          我的项目
        </div>
        <Menu 
          theme="dark" 
          mode="horizontal" 
          defaultSelectedKeys={[location.pathname]}
          items={menuItems}
          style={{ flex: 1, minWidth: 0 }}
        />
        <Button type="primary" icon={<LoginOutlined />}>登录</Button>
      </Header>
      <Content style={{ padding: '50px 20px', minHeight: 'calc(100vh - 120px)' }}>
        <div className="site-layout-content">
          <Routes>
            <Route path="/" element={<HomePage />} />
            <Route path="/products" element={<ProductsPage />} />
            <Route path="/profile" element={<ProfilePage />} />
          </Routes>
        </div>
      </Content>
      <Footer style={{ textAlign: 'center' }}>
        <Typography.Text type="secondary">
          © 2023 我的项目 - 使用 React 和 Taro 构建
        </Typography.Text>
      </Footer>
    </Layout>
  );
};

export default App;