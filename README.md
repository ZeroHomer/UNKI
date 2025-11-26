# Unki - 智能记忆卡片系统

Unki是一个基于Anki记忆算法的智能复习系统，采用Monorepo架构开发，支持H5页面和微信小程序，使用Go语言后端和阿里云Serverless部署。

## 项目概述

Unki旨在提供一个高效、智能的记忆辅助工具，帮助用户通过科学的复习算法提高学习效率。系统实现了完整的Anki SM-2算法，支持多端同步学习。

## 项目架构

### 前端 (React + Taro)
- 使用React构建用户界面
- 采用Taro框架实现多端统一开发
- 支持H5和微信小程序部署
- 响应式设计，适配多种设备

### 后端 (Go)
- 基于Gin框架的RESTful API
- 实现Anki SM-2记忆算法
- 数据存储与用户管理
- JWT认证和权限控制

### 部署 (阿里云Serverless)
- 函数计算 (FC) 部署后端服务
- 对象存储 (OSS) 托管前端静态资源
- API网关提供统一入口

## 功能模块详解

### 1. 用户管理模块
- **用户注册/登录**：支持用户名和邮箱注册，JWT认证
- **个人资料管理**：用户信息查看和编辑
- **学习数据同步**：跨设备数据同步功能
- **安全认证**：密码加密存储，安全登录验证

### 2. 卡片管理模块
- **创建/编辑记忆卡片**：支持富文本编辑，正反面内容
- **卡片分类与标签**：Deck分类管理，标签系统
- **批量导入导出**：CSV/TXT格式批量操作
- **多媒体支持**：支持图片、音频等多媒体内容

### 3. 学习算法模块 (核心)
- **Anki SM-2算法实现**：科学的记忆间隔算法
  - 初始间隔：1天 → 6天 → 根据表现调整
  - 容易因子：根据用户表现动态调整
  - 复习评分：Again(0), Hard(1), Good(2), Easy(3), Very Easy(4)
- **智能复习计划**：根据遗忘曲线自动安排复习
- **学习进度跟踪**：记录学习历史和趋势分析

### 4. 复习系统模块
- **交互式复习界面**：卡片翻转，评分反馈
- **多种复习模式**：正面回忆、反面提示、自测模式
- **复习统计分析**：正确率、复习时长、掌握度
- **间隔重算**：根据用户表现动态调整下次复习时间

### 5. 数据统计模块
- **学习时长统计**：每日、每周、每月学习时间
- **复习正确率分析**：各Deck正确率对比
- **学习趋势图表**：可视化学习进度和效果
- **掌握度分析**：基于算法的掌握度评估

## 数据库设计

### 数据库配置
- 支持MySQL和PostgreSQL
- 通过环境变量配置数据库连接
- 自动迁移脚本确保数据库结构同步

### 数据模型
- **用户表 (users)**: 存储用户基本信息
- **卡片表 (flashcards)**: 存储记忆卡片内容及算法参数
- **复习记录表 (reviews)**: 存储用户复习历史

### 算法参数
- `ease_factor`: 容易因子，影响复习间隔计算
- `interval`: 复习间隔，按天计算
- `reps`: 总复习次数
- `lapses`: 失败次数
- `next_review`: 下次复习时间

## 技术栈

### 前端技术
- **React 18+**：组件化开发
- **Taro 3.x**：多端统一开发框架
- **TypeScript**：类型安全
- **CSS Modules/UnoCSS**：样式管理

### 后端技术
- **Go 1.21+**：高性能后端语言
- **Gin框架**：Web框架
- **GORM**：ORM框架
- **JWT**：用户认证
- **MySQL/PostgreSQL**：数据存储
- **Redis**：缓存和会话管理

### 部署技术
- **阿里云函数计算 (FC)**：Serverless后端服务
- **阿里云对象存储 (OSS)**：静态资源托管
- **阿里云API网关**：API统一入口

## API 接口文档

### 用户相关
- `POST /api/v1/users/register` - 用户注册
- `POST /api/v1/users/login` - 用户登录
- `GET /api/v1/users/profile` - 获取用户信息

### 卡片相关
- `GET /api/v1/cards` - 获取用户卡片
- `POST /api/v1/cards` - 创建卡片
- `PUT /api/v1/cards/:id` - 更新卡片
- `DELETE /api/v1/cards/:id` - 删除卡片

### 复习相关
- `GET /api/v1/review` - 获取待复习卡片
- `POST /api/v1/review/:id` - 提交复习结果
- `GET /api/v1/review/stats` - 获取复习统计

### 统计相关
- `GET /api/v1/stats` - 获取用户统计数据

## 快速开始

### 环境准备
```bash
# 安装依赖
npm install

# 安装Go依赖
cd packages/backend
go mod tidy
```

### 数据库初始化
```bash
# 复制环境配置文件
cp .env.example .env

# 编辑 .env 文件配置数据库连接信息
vim .env

# 运行数据库迁移
go run main.go migrate
```

### 本地开发
```bash
# 启动前后端开发服务
npm run dev

# 或分别启动
npm run dev:frontend  # 前端开发
npm run dev:backend   # 后端开发
```

### 前端开发
```bash
cd packages/frontend
npm run dev:h5      # H5开发
npm run dev:weapp   # 微信小程序开发
```

### 后端开发
```bash
cd packages/backend
go run main.go
```

### 构建部署
```bash
# 构建项目
npm run build

# 部署到阿里云
./deploy.sh
```

## 项目结构

```
unki/
├── packages/
│   ├── frontend/          # 前端项目 (React + Taro)
│   │   ├── src/
│   │   │   ├── components/  # 组件
│   │   │   ├── pages/       # 页面
│   │   │   ├── utils/       # 工具函数
│   │   │   ├── store/       # 状态管理
│   │   │   └── types/       # 类型定义
│   │   ├── config/          # Taro配置
│   │   └── package.json
│   ├── backend/           # 后端项目 (Go)
│   │   ├── api/           # API接口
│   │   ├── config/        # 配置文件
│   │   ├── migrations/    # 数据库迁移
│   │   ├── models/        # 数据模型
│   │   ├── scripts/       # 脚本工具
│   │   ├── services/      # 业务逻辑
│   │   ├── utils/         # 工具函数
│   │   ├── .env.example   # 环境变量示例
│   │   ├── fc.yaml        # 阿里云函数计算配置
│   │   ├── main.go        # 主入口
│   │   └── go.mod
│   └── shared/            # 共享代码
├── deploy.sh              # 部署脚本
├── README.md
└── package.json           # 根目录配置
```

## Anki算法实现说明

Unki实现了Anki SM-2算法的核心逻辑：

1. **初始阶段**：新卡片间隔为1天
2. **复习评分**：根据用户反馈调整间隔
3. **容易因子**：基于用户表现动态调整
4. **间隔计算**：使用公式计算下次复习时间

具体实现位于 `packages/backend/api/review.go` 中的 `calculateNextReview` 函数。

## 部署说明

系统支持阿里云Serverless部署：

1. **配置阿里云函数计算环境变量**：包含数据库连接信息
2. **运行数据库初始化脚本**：创建表结构
3. **后端部署**：使用函数计算运行Go服务
4. **前端部署**：使用OSS托管静态资源
5. **域名配置**：通过CDN加速访问

执行 `./deploy.sh` 脚本可完成一键部署。

## 扩展功能

- [ ] 微信小程序原生开发
- [ ] 离线学习支持
- [ ] 更多复习模式
- [ ] 学习社区功能
- [ ] AI智能推荐
