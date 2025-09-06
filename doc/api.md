# FileStore API 文档

## 概述

FileStore 是一个文件存储服务系统，提供文件上传、下载、管理和用户认证功能。

## 基础URL

```
http://localhost:8080
```

## 认证方式

大部分API需要通过JWT Token进行认证，需要在请求头中添加：

```
Authorization: Bearer <token>
```

其中 `<token>` 是用户登录后获得的JWT Token。

## 数据格式

除特殊说明外，所有请求和响应数据都使用JSON格式。

## 前端页面

### 1. 首页（文件列表）

- **URL**: `/`
- **Method**: `GET`
- **描述**: 返回文件管理主页面，显示文件列表和分页功能

### 2. 文件上传页面

- **URL**: `/upload`
- **Method**: `GET`
- **描述**: 返回文件上传页面，提供文件上传功能

### 3. 注册页面

- **URL**: `/register`
- **Method**: `GET`
- **描述**: 返回用户注册页面

### 4. 登录页面

- **URL**: `/login`
- **Method**: `GET`
- **描述**: 返回用户登录页面

## API接口

### 用户相关接口

#### 1. 用户注册

- **URL**: `/api/user/register`
- **Method**: `POST`
- **Content-Type**: `application/json`
- **参数** (JSON body):
  - `username` (string, required): 用户名，长度5-32个字符
  - `password` (string, required): 密码，长度8-64个字符
- **响应**:
  - `code` (int): 状态码，0表示成功
  - `msg` (string): 响应消息
  - `data` (object): 返回数据
    - `username` (string): 注册的用户名
- **示例**:
  ```bash
  curl -X POST http://localhost:8080/api/user/register \
    -H "Content-Type: application/json" \
    -d '{"username":"testuser", "password":"testpass123"}'
  ```

#### 2. 用户登录

- **URL**: `/api/user/login`
- **Method**: `POST`
- **Content-Type**: `application/json`
- **参数** (JSON body):
  - `username` (string, required): 用户名
  - `password` (string, required): 密码
- **响应**:
  - `code` (int): 状态码，0表示成功
  - `msg` (string): 响应消息
  - `data` (object): 返回数据
    - `token` (string): JWT认证令牌
    - `username` (string): 用户名
- **示例**:
  ```bash
  curl -X POST http://localhost:8080/api/user/login \
    -H "Content-Type: application/json" \
    -d '{"username":"testuser", "password":"testpass123"}'
  ```

#### 3. 获取用户信息

- **URL**: `/api/user/info`
- **Method**: `GET`
- **Header**: 需要认证头 `Authorization: Bearer <token>`
- **响应**:
  - `code` (int): 状态码，0表示成功
  - `msg` (string): 响应消息
  - `data` (object): 返回数据
    - `name` (string): 用户名
    - `email` (string): 邮箱
    - `phone` (string): 电话
    - `signup_at` (string): 注册时间
    - `last_active_at` (string): 最后活跃时间
    - `status` (string): 用户状态
- **示例**:
  ```bash
  curl -H "Authorization: Bearer <token>" \
    http://localhost:8080/api/user/info
  ```

### 文件相关接口

#### 1. 上传文件

- **URL**: `/api/file/upload`
- **Method**: `POST`
- **Header**: 需要认证头 `Authorization: Bearer <token>`
- **Content-Type**: `multipart/form-data`
- **参数**:
  - `file` (file, required): 要上传的文件
- **响应**:
  - `code` (int): 状态码，0表示成功
  - `msg` (string): 响应消息
  - `data` (object): 返回数据
    - `sha1` (string): 文件SHA1哈希值
    - `name` (string): 文件名
    - `size` (int): 文件大小(字节)
    - `location` (string): 文件存储位置
    - `upload_at` (string): 上传时间
- **示例**:
  ```bash
  curl -X POST http://localhost:8080/api/file/upload \
    -H "Authorization: Bearer <token>" \
    -F "file=@/path/to/file.txt"
  ```

#### 2. 快速上传文件

- **URL**: `/api/file/fast_upload`
- **Method**: `POST`
- **Header**: 
  - `Authorization: Bearer <token>`
  - `Content-Type: application/json`
- **参数** (JSON body):
  - `sha1` (string, required): 文件SHA1哈希值
  - `name` (string, required): 文件名
- **响应**:
  - `code` (int): 状态码，0表示成功
  - `msg` (string): 响应消息
  - `data` (object): 返回数据
    - `sha1` (string): 文件SHA1哈希值
    - `name` (string): 文件名
    - `size` (int): 文件大小(字节)
    - `location` (string): 文件存储位置
    - `upload_at` (string): 上传时间
- **示例**:
  ```bash
  curl -X POST http://localhost:8080/api/file/fast_upload \
    -H "Authorization: Bearer <token>" \
    -H "Content-Type: application/json" \
    -d '{"sha1": "<file_sha1>", "name": "filename.txt"}'
  ```

#### 3. 下载文件

- **URL**: `/api/file/download`
- **Method**: `GET`
- **Header**: 需要认证头 `Authorization: Bearer <token>`
- **参数**:
  - `sha1` (string, required): 文件SHA1哈希值
  - `name` (string, required): 文件名
- **响应**: 文件二进制流
- **示例**:
  ```bash
  curl -H "Authorization: Bearer <token>" \
    "http://localhost:8080/api/file/download?sha1=<file_sha1>&name=filename.txt" \
    -o downloaded_file.txt
  ```

#### 4. 获取文件列表

- **URL**: `/api/file/list`
- **Method**: `POST`
- **Header**: 
  - `Authorization: Bearer <token>`
  - `Content-Type: application/json`
- **参数** (JSON body):
  - `page_size` (int, optional): 每页数量，默认为10
  - `last_create_time` (string, optional): 最后创建时间，用于分页，格式为"YYYY-MM-DD HH:MM:SS"
  - `last_id` (int64, optional): 最后一条记录的ID，用于分页
- **响应**:
  - `code` (int): 状态码，0表示成功
  - `msg` (string): 响应消息
  - `data` (array): 文件列表
    - `sha1` (string): 文件SHA1哈希值
    - `name` (string): 文件名
    - `size` (int): 文件大小(字节)
    - `location` (string): 文件存储位置
    - `upload_at` (string): 上传时间
- **示例**:
  ```bash
  curl -X POST http://localhost:8080/api/file/list \
    -H "Authorization: Bearer <token>" \
    -H "Content-Type: application/json" \
    -d '{"page_size": 10, "last_create_time": "2023-01-01 00:00:00", "last_id": 0}'
  ```

#### 5. 重命名文件

- **URL**: `/api/file/rename`
- **Method**: `POST`
- **Header**: 
  - `Authorization: Bearer <token>`
  - `Content-Type: application/json`
- **参数** (JSON body):
  - `sha1` (string, required): 文件SHA1哈希值
  - `old_name` (string, required): 原文件名
  - `new_name` (string, required): 新文件名
- **响应**:
  - `code` (int): 状态码，0表示成功
  - `msg` (string): 响应消息
- **示例**:
  ```bash
  curl -X POST http://localhost:8080/api/file/rename \
    -H "Authorization: Bearer <token>" \
    -H "Content-Type: application/json" \
    -d '{"sha1": "<file_sha1>", "old_name": "old_filename.txt", "new_name": "new_filename.txt"}'
  ```

#### 6. 删除文件

- **URL**: `/api/file/delete`
- **Method**: `POST`
- **Header**: 
  - `Authorization: Bearer <token>`
  - `Content-Type: application/json`
- **参数** (JSON body):
  - `sha1` (string, required): 文件SHA1哈希值
  - `name` (string, required): 文件名
- **响应**:
  - `code` (int): 状态码，0表示成功
  - `msg` (string): 响应消息
  - `data` (object): 返回数据
    - `sha1` (string): 文件SHA1哈希值
    - `name` (string): 文件名
    - `size` (int): 文件大小(字节)
    - `location` (string): 文件存储位置
    - `upload_at` (string): 上传时间

- **示例**:
  ```bash
  curl -X POST http://localhost:8080/api/file/delete \
    -H "Authorization: Bearer <token>" \
    -H "Content-Type: application/json" \
    -d '{"sha1": "<file_sha1>", "name": "filename.txt"}'
  ```

## 状态码

| 状态码 | 描述 |
|-------|------|
| 0 | 成功 |
| 10001 | 无效参数 |
| 10002 | 内部错误 |
| 10003 | 用户已存在 |
| 10004 | 上传文件失败 |
| 10005 | 文件未找到 |
| 10006 | 无效文件名 |
| 10007 | 文件名冲突 |
| 10008 | 重命名失败 |
| 10009 | 删除失败 |
| 10010 | 禁止访问 |