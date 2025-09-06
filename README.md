# FileStore - 文件存储系统

[![Go Version](https://img.shields.io/badge/go-1.24.1-blue.svg)](https://golang.org/)
[![License](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)

FileStore 是一个基于 Go 语言开发的轻量级文件存储服务系统，提供文件上传、下载、管理和用户认证功能。

## 功能特性

- 用户注册与登录（JWT 认证）
- 文件上传与存储
- 文件快速上传（基于 SHA1 校验）
- 文件下载
- 文件重命名
- 文件删除
- 文件列表分页展示
- 前端页面展示与交互

## 技术架构

### 后端技术栈

- **语言**: Go 1.24.1
- **框架**: 原生 `net/http`
- **数据库**: 
  - MySQL（用户和文件元数据存储）
  - Redis（缓存）
- **认证**: JWT Token

### 前端技术栈

- HTML5
- CSS3
- JavaScript (原生，无框架依赖)
- 组件化设计

## 项目结构

```
FileStore/
├── constant/           # 常量定义
├── db/                 # 数据库连接与操作
│   ├── mysql/          # MySQL相关
│   ├── redis/          # Redis相关
│   └── ...             # 数据库操作
├── doc/                # 文档
├── handler/            # HTTP请求处理器
├── middleware/         # 中间件
├── service/            # 业务逻辑层
├── static/             # 静态资源
│   ├── assets/         # CSS, JS, 组件
│   └── view/           # HTML页面
├── types/              # 数据结构定义
└── utils/              # 工具函数
```

## 快速开始

### 环境要求

- Go 1.24.1 或更高版本
- MySQL 5.7 或更高版本
- Redis 3.0 或更高版本

### 安装步骤

1. 克隆项目:
   ```bash
   git clone https://github.com/Jacko-John/filestroe.git
   cd filestroe
   ```

2. 初始化数据库:
   - 创建 MySQL 数据库
   - 执行 `doc/a.sql` 中的 SQL 语句创建表结构

3. 配置环境:
   - 修改 `db/mysql/conn.go` 中的数据库连接配置
   - 修改 `db/redis/conn.go` 中的 Redis 连接配置

4. 运行项目:
   ```bash
   go run main.go
   ```

5. 访问应用:
   打开浏览器访问 `http://localhost:8080`

### 构建与部署

```bash
# 构建可执行文件
go build -o filestore

# 运行
./filestore
```

## API 接口

完整的 API 文档请查看 [API 文档](doc/api.md)

主要接口包括:
- 用户注册: `POST /api/user/register`
- 用户登录: `POST /api/user/login`
- 文件上传: `POST /api/file/upload`
- 文件快速上传: `POST /api/file/fast_upload`
- 文件列表: `POST /api/file/list`
- 文件下载: `GET /api/file/download`
- 文件重命名: `POST /api/file/rename`
- 文件删除: `POST /api/file/delete`

## 前端页面

- 首页 (`/`) - 文件列表展示
- 上传页面 (`/upload`) - 文件上传
- 注册页面 (`/register`) - 用户注册
- 登录页面 (`/login`) - 用户登录

## 许可证

本项目采用 MIT 许可证，详情请见 [LICENSE](LICENSE) 文件。

