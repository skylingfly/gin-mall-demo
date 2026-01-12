# Gin Mall - 电商后端 API

基于 Gin 框架 + GORM + MySQL 构建的电商后端 API 项目，采用 MVC 架构。

## 项目结构

```
gin-mall/
├── config/           # 配置文件
├── controllers/      # 控制器层 (处理 HTTP 请求)
├── dao/             # 数据访问层 (数据库操作)
├── database/        # 数据库初始化
├── middlewares/     # 中间件 (CORS 等)
├── models/          # 数据模型
├── router/          # 路由配置
│   ├── router.go    # 路由入口
│   ├── category.go  # 分类路由
│   └── product.go   # 商品路由
├── services/        # 业务逻辑层
├── utils/           # 工具函数 (统一响应等)
└── main.go          # 入口文件
```

## 功能特性

- **商品分类管理**：增删改查
- **商品管理**：增删改查、分页查询、按分类筛选
- **联表查询**：查询商品时自动关联分类信息
- **统一响应**：标准化的 JSON 响应格式
- **CORS 支持**：跨域请求支持
- **热更新开发**：集成 Air 工具

## 快速开始

### 1. 依赖安装

```bash
go mod tidy
```

### 2. 环境配置

项目支持通过 `.env` 文件或系统环境变量进行配置。项目根目录下已提供 `.env` 模板。

| 环境变量 | 默认值 | 说明 |
|----------|--------|------|
| DB_HOST | 127.0.0.1 | 数据库地址 |
| DB_PORT | 3306 | 数据库端口 |
| DB_USER | root | 数据库用户名 |
| DB_PASSWORD | root | 数据库密码 |
| DB_NAME | gin_mall | 数据库名称 |
| SERVER_PORT | 8080 | 服务端口 |
| GIN_MODE | debug | 运行模式 (debug/release/test) |

### 3. Docker 启动 (推荐)

使用 Docker Compose 快速启动 MySQL 和项目所需的数据库环境：

```bash
# 启动 MySQL
docker compose up -d
```

### 4. 开发运行

#### 使用 Air 热更新（推荐）

首先安装 Air：

```bash
go install github.com/air-verse/air@latest
```

启动项目：

```bash
air
```

#### 普通运行

```bash
go run main.go
```

服务器将在 `http://localhost:8080` 启动。

## API 文档

项目集成了 Swagger 自动生成文档。

- **Swagger UI**: [http://localhost:8080/swagger/index.html](http://localhost:8080/swagger/index.html)
- **更新文档**:
  ```bash
  swag init
  ```

## API 接口列表

### 商品分类

- `POST /api/categories` - 创建分类
- `GET /api/categories` - 获取分类列表
- `GET /api/categories/:id` - 获取分类详情
- `PUT /api/categories/:id` - 更新分类
- `DELETE /api/categories/:id` - 删除分类

### 商品

- `POST /api/products` - 创建商品
- `GET /api/products` - 获取商品列表 (支持分页 `?page=1&page_size=10` 和分类筛选 `?category_id=1`)
- `GET /api/products/:id` - 获取商品详情
- `PUT /api/products/:id` - 更新商品
- `DELETE /api/products/:id` - 删除商品
