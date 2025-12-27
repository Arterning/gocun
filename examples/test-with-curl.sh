#!/bin/bash

# Gocun S3 API 测试脚本（使用 curl）
# 注意：此脚本需要 AWS CLI 生成正确的签名，或者使用 awscurl 工具

ENDPOINT="http://localhost:9000"
BUCKET="test-bucket"
OBJECT="test-file.txt"

echo "=== Gocun S3 API 测试 ==="
echo ""

# 建议使用 AWS CLI 进行测试
echo "推荐使用 AWS CLI 进行测试："
echo ""
echo "1. 配置 AWS CLI:"
echo "   aws configure"
echo "   # 输入生成的 Access Key 和 Secret Key"
echo ""
echo "2. 列出所有桶:"
echo "   aws --endpoint-url $ENDPOINT s3 ls"
echo ""
echo "3. 创建桶:"
echo "   aws --endpoint-url $ENDPOINT s3 mb s3://$BUCKET"
echo ""
echo "4. 上传文件:"
echo "   echo 'Hello, Gocun!' > test.txt"
echo "   aws --endpoint-url $ENDPOINT s3 cp test.txt s3://$BUCKET/"
echo ""
echo "5. 列出桶中的对象:"
echo "   aws --endpoint-url $ENDPOINT s3 ls s3://$BUCKET/"
echo ""
echo "6. 下载文件:"
echo "   aws --endpoint-url $ENDPOINT s3 cp s3://$BUCKET/test.txt downloaded.txt"
echo ""
echo "7. 删除文件:"
echo "   aws --endpoint-url $ENDPOINT s3 rm s3://$BUCKET/test.txt"
echo ""
echo "8. 删除桶:"
echo "   aws --endpoint-url $ENDPOINT s3 rb s3://$BUCKET"
