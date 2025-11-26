import React from 'react';
import { Typography, Card, Descriptions, Avatar, Button, List, Space } from 'antd';
import { UserOutlined, EditOutlined, SettingOutlined, LogoutOutlined } from '@ant-design/icons';

const { Title } = Typography;

const ProfilePage: React.FC = () => {
  // 模拟用户数据
  const user = {
    name: '张三',
    email: 'zhangsan@example.com',
    phone: '13800138000',
    joinDate: '2023-01-15',
    avatar: 'https://via.placeholder.com/100x100'
  };

  // 模拟订单数据
  const orders = [
    { id: 'ORD001', title: '产品A', date: '2023-06-15', amount: 99.99, status: '已完成' },
    { id: 'ORD002', title: '产品B', date: '2023-07-20', amount: 149.99, status: '配送中' },
    { id: 'ORD003', title: '产品C', date: '2023-08-05', amount: 79.99, status: '待付款' }
  ];

  return (
    <div>
      <div style={{ textAlign: 'center', marginBottom: '40px' }}>
        <Avatar size={100} icon={<UserOutlined />} src={user.avatar} style={{ marginBottom: '20px' }} />
        <Title level={2}>{user.name}</Title>
        <Space>
          <Button icon={<EditOutlined />}>编辑资料</Button>
          <Button icon={<SettingOutlined />}>设置</Button>
          <Button danger icon={<LogoutOutlined />}>退出登录</Button>
        </Space>
      </div>

      <Card title="个人信息" style={{ marginBottom: '24px' }}>
        <Descriptions column={2}>
          <Descriptions.Item label="姓名">{user.name}</Descriptions.Item>
          <Descriptions.Item label="邮箱">{user.email}</Descriptions.Item>
          <Descriptions.Item label="手机号">{user.phone}</Descriptions.Item>
          <Descriptions.Item label="注册日期">{user.joinDate}</Descriptions.Item>
        </Descriptions>
      </Card>

      <Card title="最近订单">
        <List
          dataSource={orders}
          renderItem={(order) => (
            <List.Item
              actions={[
                <Button type="link" key="view">查看详情</Button>,
                <Button type="primary" key="action">
                  {order.status === '待付款' ? '去支付' : 
                   order.status === '配送中' ? '确认收货' : '再次购买'}
                </Button>
              ]}
            >
              <List.Item.Meta
                title={`订单号: ${order.id}`}
                description={order.title}
              />
              <div>
                <div>金额: ¥{order.amount}</div>
                <div>日期: {order.date}</div>
                <div>状态: {order.status}</div>
              </div>
            </List.Item>
          )}
        />
      </Card>
    </div>
  );
};

export default ProfilePage;