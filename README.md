# Gocun - S3兼容对象存储系统

Gocun 是一个用 Go 语言实现的轻量级 S3 兼容对象存储系统，类似 MinIO。

## 特性

- ✅ S3 兼容 API
- ✅ AWS Signature V4 认证
- ✅ 桶管理（创建、删除、列出）
- ✅ 对象操作（上传、下载、删除、列出）
- ✅ 分片上传（Multipart Upload）
- ✅ 本地文件系统存储
- ✅ BoltDB 元数据存储

## 快速开始

### 安装

```bash
go build -o gocun ./cmd/gocun
```

### 生成凭证

```bash
./gocun -generate-creds
```

这将生成 Access Key 和 Secret Key，用于 S3 客户端配置。

### 启动服务器

```bash
# 使用默认配置
./gocun

# 使用自定义配置文件
./gocun -config custom-config.yaml

# 使用环境变量设置凭证
export GOCUN_ACCESS_KEY=your-access-key
export GOCUN_SECRET_KEY=your-secret-key
./gocun
```

服务器默认监听在 `0.0.0.0:9000`

## 配置

配置文件示例 (`config.yaml`):

```yaml
server:
  address: 0.0.0.0
  port: 9000

storage:
  type: filesystem
  data_dir: ./data

metadata:
  type: boltdb
  db_path: ./metadata.db
```

## 使用示例

### 使用 AWS CLI

1. 配置 AWS CLI:

```bash
aws configure
# AWS Access Key ID: <your-access-key>
# AWS Secret Access Key: <your-secret-key>
# Default region name: us-east-1
# Default output format: json
```

2. 创建桶:

```bash
aws --endpoint-url http://localhost:9000 s3 mb s3://mybucket
```

3. 上传文件:

```bash
aws --endpoint-url http://localhost:9000 s3 cp file.txt s3://mybucket/
```

4. 列出对象:

```bash
aws --endpoint-url http://localhost:9000 s3 ls s3://mybucket/
```

5. 下载文件:

```bash
aws --endpoint-url http://localhost:9000 s3 cp s3://mybucket/file.txt ./downloaded.txt
```

6. 删除文件:

```bash
aws --endpoint-url http://localhost:9000 s3 rm s3://mybucket/file.txt
```

### 使用 MinIO Client (mc)

1. 添加服务器配置:

```bash
mc alias set gocun http://localhost:9000 <access-key> <secret-key>
```

2. 创建桶:

```bash
mc mb gocun/mybucket
```

3. 上传文件:

```bash
mc cp file.txt gocun/mybucket/
```

4. 列出对象:

```bash
mc ls gocun/mybucket/
```

### 使用 Go SDK

```go
package main

import (
    "github.com/aws/aws-sdk-go/aws"
    "github.com/aws/aws-sdk-go/aws/credentials"
    "github.com/aws/aws-sdk-go/aws/session"
    "github.com/aws/aws-sdk-go/service/s3"
)

func main() {
    sess := session.Must(session.NewSession(&aws.Config{
        Region:           aws.String("us-east-1"),
        Endpoint:         aws.String("http://localhost:9000"),
        Credentials:      credentials.NewStaticCredentials("access-key", "secret-key", ""),
        S3ForcePathStyle: aws.Bool(true),
    }))

    svc := s3.New(sess)

    // 创建桶
    svc.CreateBucket(&s3.CreateBucketInput{
        Bucket: aws.String("mybucket"),
    })

    // 上传对象
    svc.PutObject(&s3.PutObjectInput{
        Bucket: aws.String("mybucket"),
        Key:    aws.String("myfile.txt"),
        Body:   strings.NewReader("Hello, World!"),
    })
}
```

## 支持的 S3 API

### 桶操作

- ✅ ListBuckets
- ✅ CreateBucket
- ✅ DeleteBucket
- ✅ HeadBucket
- ✅ ListObjects (GET Bucket)

### 对象操作

- ✅ PutObject
- ✅ GetObject
- ✅ DeleteObject
- ✅ HeadObject

### 分片上传

- ✅ InitiateMultipartUpload
- ✅ UploadPart
- ✅ CompleteMultipartUpload
- ✅ AbortMultipartUpload

## 项目结构

```
gocun/
├── cmd/
│   └── gocun/
│       └── main.go              # 程序入口
├── internal/
│   ├── api/                     # S3 API handlers
│   │   ├── bucket.go            # 桶管理
│   │   ├── object.go            # 对象操作
│   │   └── multipart.go         # 分片上传
│   ├── auth/                    # 认证
│   │   ├── credentials.go       # 凭证管理
│   │   └── signature.go         # AWS Signature V4
│   ├── config/                  # 配置管理
│   │   └── config.go
│   ├── metadata/                # 元数据存储
│   │   └── metadata.go          # BoltDB 实现
│   ├── storage/                 # 存储后端
│   │   ├── storage.go           # 接口定义
│   │   └── filesystem.go        # 文件系统实现
│   └── server/                  # HTTP 服务器
│       └── server.go
├── pkg/
│   └── s3types/                 # S3 类型定义
│       └── types.go
├── config.yaml                  # 配置文件
├── go.mod
└── README.md
```

## 技术栈

- Go 1.23+
- BoltDB (元数据存储)
- AWS Signature V4 (认证)
- 标准库 HTTP 服务器

## 许可证

MIT License
