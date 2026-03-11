# 图书商城系统 (Bookstore)

一个基于现代 Web 技术栈的全栈图书商城系统，包含完整的图书管理、购物车、订单系统和用户权限管理功能。

![Go](https://img.shields.io/badge/Go-1.26+-00ADD8?style=flat&logo=go)
![Vue](https://img.shields.io/badge/Vue-3.5+-4FC08D?style=flat&logo=vue.js)
![License](https://img.shields.io/badge/License-MIT-green.svg)

## 📋 目录

- [项目简介](#项目简介)
- [技术栈](#技术栈)
- [功能特性](#功能特性)
- [快速开始](#快速开始)
- [项目结构](#项目结构)
- [API 文档](#api-文档)
- [默认账号](#默认账号)
- [部署说明](#部署说明)
- [开发指南](#开发指南)
- [常见问题](#常见问题)
- [贡献指南](#贡献指南)

## 🎯 项目简介

本系统是一个功能完整的图书电商平台，分为用户端和管理端两大模块。用户可以浏览图书、加入购物车、下单购买、管理收货地址和订单；管理员可以管理图书、分类、订单和用户，超级管理员可以查看所有操作审计日志。

系统采用前后端分离架构，后端提供 RESTful API，前端使用现代框架构建响应式用户界面。

## 🛠 技术栈

### 后端
- **语言**: Go 1.26+
- **Web 框架**: Gin
- **ORM**: GORM
- **数据库**: SQLite (可配置为 PostgreSQL)
- **认证**: JWT (JSON Web Token)
- **密码加密**: bcrypt

### 用户端前端
- **框架**: Vue 3.5+
- **构建工具**: Vite 7.3+
- **UI 组件库**: Ant Design Vue 4.2+
- **状态管理**: Pinia 3.0+
- **路由**: Vue Router 4.6+
- **HTTP 客户端**: Axios
- **语言**: TypeScript

### 管理端前端
- **框架**: Vue 3.5+
- **构建工具**: Vite 7.3+
- **UI 组件库**: Element Plus 2.13+
- **状态管理**: Pinia 3.0+
- **路由**: Vue Router 4.6+
- **HTTP 客户端**: Axios
- **语言**: TypeScript

## ✨ 功能特性

### 用户功能
- 🔐 **用户认证**: 注册、登录、JWT 令牌管理
- 📚 **图书浏览**: 查看图书列表、图书详情、分类筛选
- 🛒 **购物车**: 添加商品、修改数量、删除商品
- 📦 **订单管理**: 创建订单、查看订单详情、订单支付
- 📍 **地址管理**: 添加/编辑/删除收货地址、设置默认地址
- 👤 **个人中心**: 查看个人信息、订单历史

### 管理员功能
- 📖 **图书管理**: CRUD 操作、库存管理、分类管理
- 📂 **分类管理**: 创建/编辑/删除图书分类
- 📋 **订单管理**: 查看所有订单、发货、取消订单
- 👥 **用户管理**: 查看用户列表和基本信息
- 📊 **审计日志**: 查看系统操作记录（仅超级管理员）

### 安全特性
- 🔒 JWT 认证授权
- 👑 基于角色的访问控制（用户、管理员、超级管理员）
- 🛡️ 密码加密存储
- 🚫 CORS 跨域保护
- 📝 操作审计日志

## 🚀 快速开始

### 前置要求

- Go 1.26 或更高版本
- Node.js 20 或更高版本
- npm 或 pnpm 或 yarn

### 安装步骤

1. **克隆仓库**

```bash
git clone https://github.com/zhangjh360/bookstore.git
cd bookstore
```

2. **安装后端依赖**

```bash
cd backend
go mod download
```

3. **配置环境变量**

```bash
cp .env.example .env
# 根据需要修改 .env 文件中的配置
```

4. **启动后端服务**

```bash
go run main.go
```

后端服务将在 `http://localhost:8080` 启动。

5. **安装用户端前端依赖**

```bash
cd ../user-frontend
npm install
```

6. **启动用户端前端**

```bash
npm run dev
```

用户端前端将在 `http://localhost:5173` 启动。

7. **安装管理端前端依赖**

```bash
cd ../admin-frontend
npm install
```

8. **启动管理端前端**

```bash
npm run dev -- --port 5174
```

管理端前端将在 `http://localhost:5174` 启动。

### 使用 Docker 部署（可选）

```bash
cd bookstore
docker-compose up -d
```

## 📁 项目结构

```
bookstore/
├── backend/                 # 后端代码
│   ├── api/                # API 层
│   │   ├── dto/            # 数据传输对象
│   │   └── handlers/       # 路由处理器
│   ├── config/             # 配置文件
│   ├── models/             # 数据模型
│   ├── repository/         # 数据访问层
│   ├── services/           # 业务逻辑层
│   ├── middleware/         # 中间件
│   ├── utils/              # 工具函数
│   ├── main.go             # 应用入口
│   ├── .env                # 环境变量（不提交到 Git）
│   └── .env.example        # 环境变量示例
├── user-frontend/         # 用户端前端
│   ├── src/
│   │   ├── api/           # API 调用
│   │   ├── components/    # 组件
│   │   ├── layouts/       # 布局
│   │   ├── router/        # 路由配置
│   │   ├── stores/        # Pinia 状态管理
│   │   ├── styles/        # 样式
│   │   ├── types/         # TypeScript 类型
│   │   ├── views/         # 页面视图
│   │   ├── App.vue        # 根组件
│   │   └── main.ts        # 入口文件
│   ├── public/            # 静态资源
│   ├── index.html         # HTML 模板
│   └── package.json       # 项目配置
├── admin-frontend/        # 管理端前端
│   ├── src/
│   │   ├── api/           # API 调用
│   │   ├── components/    # 组件
│   │   ├── layouts/       # 布局
│   │   ├── router/        # 路由配置
│   │   ├── stores/        # Pinia 状态管理
│   │   ├── styles/        # 样式
│   │   ├── types/         # TypeScript 类型
│   │   ├── views/         # 页面视图
│   │   ├── App.vue        # 根组件
│   │   └── main.ts        # 入口文件
│   ├── public/            # 静态资源
│   ├── index.html         # HTML 模板
│   └── package.json       # 项目配置
├── docs/                  # 文档
├── docker-compose.yml     # Docker Compose 配置
└── README.md             # 项目说明
```

## 📖 API 文档

### 认证 API

| 方法 | 路径 | 描述 | 权限 |
|------|------|------|------|
| POST | `/api/auth/register` | 用户注册 | 公开 |
| POST | `/api/auth/login` | 用户登录 | 公开 |
| GET | `/api/auth/me` | 获取当前用户信息 | 用户 |

### 图书 API

| 方法 | 路径 | 描述 | 权限 |
|------|------|------|------|
| GET | `/api/books` | 获取图书列表 | 公开 |
| GET | `/api/books/:id` | 获取图书详情 | 公开 |
| POST | `/api/admin/books` | 创建图书 | 管理员 |
| PUT | `/api/admin/books/:id` | 更新图书 | 管理员 |
| DELETE | `/api/admin/books/:id` | 删除图书 | 管理员 |

### 分类 API

| 方法 | 路径 | 描述 | 权限 |
|------|------|------|------|
| GET | `/api/categories` | 获取分类列表 | 公开 |
| GET | `/api/categories/:id` | 获取分类详情 | 公开 |
| POST | `/api/admin/categories` | 创建分类 | 管理员 |
| PUT | `/api/admin/categories/:id` | 更新分类 | 管理员 |
| DELETE | `/api/admin/categories/:id` | 删除分类 | 管理员 |

### 购物车 API

| 方法 | 路径 | 描述 | 权限 |
|------|------|------|------|
| GET | `/api/cart` | 获取购物车 | 用户 |
| POST | `/api/cart` | 添加商品到购物车 | 用户 |
| PUT | `/api/cart/:id` | 更新购物车商品 | 用户 |
| DELETE | `/api/cart/:id` | 删除购物车商品 | 用户 |

### 订单 API

| 方法 | 路径 | 描述 | 权限 |
|------|------|------|------|
| GET | `/api/orders` | 获取我的订单 | 用户 |
| POST | `/api/orders` | 创建订单 | 用户 |
| GET | `/api/orders/:id` | 获取订单详情 | 用户 |
| POST | `/api/orders/:id/pay` | 支付订单 | 用户 |
| GET | `/api/admin/orders` | 获取所有订单 | 管理员 |
| PUT | `/api/admin/orders/:id/ship` | 发货 | 管理员 |
| PUT | `/api/admin/orders/:id/cancel` | 取消订单 | 管理员 |

### 地址 API

| 方法 | 路径 | 描述 | 权限 |
|------|------|------|------|
| GET | `/api/addresses` | 获取地址列表 | 用户 |
| GET | `/api/addresses/:id` | 获取地址详情 | 用户 |
| POST | `/api/addresses` | 创建地址 | 用户 |
| PUT | `/api/addresses/:id` | 更新地址 | 用户 |
| DELETE | `/api/addresses/:id` | 删除地址 | 用户 |
| PUT | `/api/addresses/:id/default` | 设置默认地址 | 用户 |

### 审计日志 API

| 方法 | 路径 | 描述 | 权限 |
|------|------|------|------|
| GET | `/api/admin/audit-logs` | 获取审计日志 | 超级管理员 |

## 👤 默认账号

系统启动时会自动创建以下测试账号：

| 用户名 | 密码 | 角色 | 说明 |
|--------|------|------|------|
| `superadmin` | `admin123` | 超级管理员 | 可查看审计日志 |
| `admin` | `admin123` | 管理员 | 可管理图书、订单等 |
| `user1` | `admin123` | 普通用户 | 可购物下单 |

⚠️ **安全提示**: 生产环境请立即修改默认密码！

## 🌐 部署说明

### 生产环境配置

1. **修改环境变量**

```bash
# backend/.env
SERVER_PORT=8080
GIN_MODE=release

# Database (推荐使用 PostgreSQL)
DB_HOST=your-db-host
DB_PORT=5432
DB_USER=your-db-user
DB_PASSWORD=your-db-password
DB_NAME=bookstore

# JWT
JWT_SECRET=your-secret-key-change-this-in-production
JWT_EXPIRATION_HOURS=168

# CORS
CORS_ALLOWED_ORIGINS=https://your-domain.com
```

2. **构建后端**

```bash
cd backend
go build -o bookstore main.go
```

3. **构建前端**

```bash
cd user-frontend
npm run build

cd ../admin-frontend
npm run build
```

4. **使用 Nginx 部署**

```nginx
# 用户端
server {
    listen 80;
    server_name your-domain.com;
    root /path/to/user-frontend/dist;
    index index.html;

    location / {
        try_files $uri $uri/ /index.html;
    }

    location /api {
        proxy_pass http://localhost:8080;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
    }
}

# 管理端
server {
    listen 80;
    server_name admin.your-domain.com;
    root /path/to/admin-frontend/dist;
    index index.html;

    location / {
        try_files $uri $uri/ /index.html;
    }

    location /api {
        proxy_pass http://localhost:8080;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
    }
}
```

### Docker 部署

```bash
# 构建并启动所有服务
docker-compose up -d

# 查看日志
docker-compose logs -f

# 停止服务
docker-compose down
```

## 💻 开发指南

### 后端开发

```bash
cd backend

# 运行开发服务器（热重载）
go run main.go

# 运行测试
go test ./...

# 代码格式化
go fmt ./...

# 代码检查
go vet ./...
```

### 前端开发

```bash
cd user-frontend  # 或 admin-frontend

# 运行开发服务器
npm run dev

# 构建生产版本
npm run build

# 预览生产构建
npm run preview

# 类型检查
npm run type-check
```

### 代码规范

- **Go**: 遵循 [Effective Go](https://go.dev/doc/effective_go) 规范
- **TypeScript**: 使用 ESLint 和 Prettier 格式化
- **Git**: 使用 Conventional Commits 规范提交信息

示例提交信息：
```
feat: 添加图书搜索功能
fix: 修复购物车数量计算错误
docs: 更新 API 文档
style: 格式化代码
refactor: 重构用户认证逻辑
test: 添加订单单元测试
chore: 更新依赖包版本
```

## ❓ 常见问题

### 1. 后端启动失败

**问题**: `Failed to connect to database`

**解决方案**:
- 检查 `.env` 文件中的数据库配置
- 确保 SQLite 数据库文件有写入权限
- 如果使用 PostgreSQL，确保数据库服务已启动

### 2. 前端无法访问后端 API

**问题**: CORS 错误或网络请求失败

**解决方案**:
- 检查 `.env` 文件中的 `CORS_ALLOWED_ORIGINS` 配置
- 确保后端服务已启动
- 检查防火墙设置

### 3. JWT 令牌过期

**问题**: API 返回 401 Unauthorized

**解决方案**:
- 检查 `JWT_EXPIRATION_HOURS` 配置
- 重新登录获取新令牌
- 前端实现自动刷新令牌逻辑

### 4. 前端构建失败

**问题**: `npm run build` 报错

**解决方案**:
- 删除 `node_modules` 和 `package-lock.json`
- 重新运行 `npm install`
- 确保 Node.js 版本符合要求

## 🤝 贡献指南

欢迎贡献代码！请遵循以下步骤：

1. Fork 本仓库
2. 创建特性分支 (`git checkout -b feature/AmazingFeature`)
3. 提交更改 (`git commit -m 'feat: add some AmazingFeature'`)
4. 推送到分支 (`git push origin feature/AmazingFeature`)
5. 开启 Pull Request

### 贡献要求

- 代码必须通过所有测试
- 遵循项目代码规范
- 添加必要的测试用例
- 更新相关文档

## 📄 许可证

本项目采用 MIT 许可证 - 详见 [LICENSE](LICENSE) 文件

## 📮 联系方式

- 作者: zhangjh360
- 项目链接: [https://github.com/zhangjh360/bookstore](https://github.com/zhangjh360/bookstore)
- 问题反馈: [Issues](https://github.com/zhangjh360/bookstore/issues)

## 🙏 致谢

感谢所有为本项目贡献的开发者！

---

**注意**: 本项目仅供学习和参考使用，请勿用于生产环境而未经过充分的安全审计。
