# 短链接服务 (Short URL Service)

基于 Go-Zero 微服务框架构建的高性能短链接生成系统。

## 项目简介

这是一个生产级的短链接服务，采用微服务架构设计，支持高并发访问，具备完整的链接生成、存储、查询功能。

### 核心功能

- ✅ 短链接生成与解析
- ✅ 支持永久有效、7 天失效、自定义过期时间
- ✅ 支持管理员手动禁用短链
- ✅ 基于 Redis 的分布式序列号生成
- ✅ 布隆过滤器快速判断链接存在性
- ✅ MD5 去重机制
- ✅ 62进制编码算法
- ✅ 服务发现与注册（Etcd）
- ✅ RESTful API + gRPC 双协议支持

## 技术栈

| 组件 | 技术选型 | 说明 |
|------|---------|------|
| Web框架 | Go-Zero v1.9.0 | 微服务框架 |
| 通信协议 | gRPC + HTTP | 双协议支持 |
| 数据库 | MySQL | 持久化存储 |
| 缓存 | Redis | 序列号生成、缓存 |
| 服务发现 | Etcd | 服务注册与发现 |
| 算法 | 布隆过滤器、62进制编码 | 性能优化 |

## 项目结构

```
.
├── api/                    # API 网关层
│   ├── etc/               # 配置文件
│   ├── frontend/          # 前端页面
│   └── internal/          # 内部逻辑
│       ├── config/        # 配置定义
│       ├── handler/       # HTTP 处理器
│       ├── logic/         # 业务逻辑
│       ├── svc/           # 服务上下文
│       └── types/         # 类型定义
├── rpc/                   # RPC 服务层
│   ├── transform/         # 短链接转换服务
│   └── proto/             # Protobuf 定义
└── go.mod                 # Go 模块定义
```

## 快速开始

### 前置要求

- Go 1.24.1+
- MySQL 5.7+
- Redis 6.0+
- Etcd 3.0+

### 安装依赖

```bash
go mod download
```

### 配置文件

修改 `api/etc/shorturl-api.yaml` 中的数据库、Redis、Etcd 配置。

### 数据库初始化

```sql
CREATE DATABASE shorturl;
USE shorturl;

CREATE TABLE `short_url_map` (
  `id` bigint NOT NULL AUTO_INCREMENT,
  `status` tinyint NOT NULL DEFAULT 1 COMMENT '1启用 2禁用',
  `surl` varchar(255) NOT NULL COMMENT '短链接',
  `lurl` text NOT NULL COMMENT '长链接',
  `md5` char(32) DEFAULT NULL COMMENT '长链接MD5',
  `expire_at` datetime DEFAULT NULL COMMENT '过期时间, NULL 表示永久有效',
  `disabled_at` datetime DEFAULT NULL COMMENT '手动禁用时间',
  `created_at` timestamp DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  UNIQUE KEY `idx_md5` (`md5`),
  UNIQUE KEY `idx_surl` (`surl`)
);
```

如果你已经有旧表，可以直接执行：

```sql
ALTER TABLE short_url_map
  ADD COLUMN status TINYINT UNSIGNED NOT NULL DEFAULT 1 COMMENT '短链状态: 1启用 2禁用' AFTER is_del,
  ADD COLUMN expire_at DATETIME DEFAULT NULL COMMENT '过期时间, NULL表示永久有效' AFTER surl,
  ADD COLUMN disabled_at DATETIME DEFAULT NULL COMMENT '手动禁用时间' AFTER expire_at,
  ADD INDEX idx_status (status),
  ADD INDEX idx_expire_at (expire_at);
```

### 启动服务

```bash
# 启动 RPC 服务
go run rpc/transform/transform.go -f rpc/etc/transform.yaml

# 启动 API 网关
go run api/shorturl.go -f api/etc/shorturl-api.yaml
```

### 访问前端

打开浏览器访问 `http://localhost:8888` 即可使用短链接生成界面。

## API 接口

### 生成短链接

```bash
POST /convert
Content-Type: application/json

{
  "longUrl": "https://example.com/path?a=1",
  "expireType": "permanent"
}

# Response
{
  "shortUrl": "http://localhost:8888/abc123",
  "status": "active",
  "expireAt": ""
}
```

`expireType` 支持：

- `permanent` 永久有效
- `7d` 7 天后失效
- `custom` 自定义失效时间，此时需要额外传 `expireAt`

### 手动禁用短链

```bash
POST /admin/disable
Content-Type: application/json

{
  "shortUrl": "abc123"
}
```

### 访问短链接

```bash
GET /{shortId}
# 正常时自动 302 跳转到原始长链接
# 已过期返回 410 Gone
# 已禁用返回 403 Forbidden
```

## 架构设计

```
┌─────────────┐
│   Client    │
└──────┬──────┘
       │
       ▼
┌─────────────────────┐
│   API Gateway       │ (Go-Zero API)
│  - HTTP Handler     │
│  - Route Mapping    │
└──────┬──────────────┘
       │ gRPC
       ▼
┌─────────────────────┐
│   RPC Service       │ (Transform)
│  - 短链生成逻辑      │
│  - 布隆过滤器        │
└──────┬──────────────┘
       │
       ├─► MySQL (持久化)
       ├─► Redis (序列号/缓存)
       └─► Etcd (服务发现)
```

## 性能特点

- **高性能**：基于 Go-Zero 框架，支持高并发
- **快速响应**：布隆过滤器 O(k) 时间复杂度判断链接存在性
- **分布式**：Redis INCR 实现分布式序列号生成
- **可扩展**：微服务架构，支持水平扩展

## 开发环境

- Go 1.24.1
- Go-Zero v1.9.0
- macOS / Linux

## License

MIT License

## 作者

zhangzhaoxue

## 致谢

感谢 Go-Zero 社区提供的优秀微服务框架。
