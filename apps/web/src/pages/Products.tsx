import React from 'react';
import { Typography, Card, Row, Col, Button, Tag, Space } from 'antd';
import { ShoppingCartOutlined, StarFilled } from '@ant-design/icons';

const { Title, Text, Paragraph } = Typography;

const ProductsPage: React.FC = () => {
  // 模拟产品数据
  const products = [
    {
      id: 1,
      name: '产品A',
      description: '这是一个优秀的产品，具有卓越的性能和用户体验',
      price: 99.99,
      rating: 4.8,
      tags: ['热销', '新品'],
      image: 'https://via.placeholder.com/300x200'
    },
    {
      id: 2,
      name: '产品B',
      description: '功能强大的产品，满足您的多样化需求',
      price: 149.99,
      rating: 4.6,
      tags: ['推荐'],
      image: 'https://via.placeholder.com/300x200'
    },
    {
      id: 3,
      name: '产品C',
      description: '性价比之选，为您提供优质服务',
      price: 79.99,
      rating: 4.7,
      tags: ['特价'],
      image: 'https://via.placeholder.com/300x200'
    },
    {
      id: 4,
      name: '产品D',
      description: '高端产品，专为专业用户设计',
      price: 299.99,
      rating: 4.9,
      tags: ['精选', '高端'],
      image: 'https://via.placeholder.com/300x200'
    }
  ];

  return (
    <div>
      <div style={{ textAlign: 'center', marginBottom: '40px' }}>
        <Title level={2}>产品中心</Title>
        <Text type="secondary">我们提供多种优质产品供您选择</Text>
      </div>

      <Row gutter={[24, 24]}>
        {products.map((product) => (
          <Col xs={24} sm={12} lg={6} key={product.id}>
            <Card
              hoverable
              cover={<img alt={product.name} src={product.image} style={{ height: 150, objectFit: 'cover' }} />}
              actions={[
                <Button type="primary" icon={<ShoppingCartOutlined />}>
                  加入购物车
                </Button>
              ]}
            >
              <Card.Meta
                title={product.name}
                description={
                  <div>
                    <Paragraph ellipsis={{ rows: 2, expandable: true, symbol: '展开' }}>
                      {product.description}
                    </Paragraph>
                    <Space style={{ marginTop: '10px' }}>
                      {product.tags.map((tag, index) => (
                        <Tag color="blue" key={index}>{tag}</Tag>
                      ))}
                    </Space>
                  </div>
                }
              />
              <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginTop: '15px' }}>
                <div>
                  <Text strong style={{ fontSize: '18px', color: '#ff6b35' }}>¥{product.price}</Text>
                  <div style={{ marginTop: '5px' }}>
                    <StarFilled style={{ color: '#faad14', marginRight: '4px' }} />
                    <Text type="secondary">{product.rating}</Text>
                  </div>
                </div>
              </div>
            </Card>
          </Col>
        ))}
      </Row>
    </div>
  );
};

export default ProductsPage;