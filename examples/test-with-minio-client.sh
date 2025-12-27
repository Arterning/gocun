#!/bin/bash

# Gocun S3 API 测试脚本（使用 MinIO Client）

ENDPOINT="http://localhost:9000"
ACCESS_KEY="your-access-key"
SECRET_KEY="your-secret-key"
ALIAS="gocun"
BUCKET="test-bucket"

echo "=== Gocun S3 API 测试（使用 MinIO Client）==="
echo ""

echo "1. 安装 MinIO Client (mc):"
echo "   https://min.io/docs/minio/linux/reference/minio-mc.html"
echo ""

echo "2. 配置别名:"
echo "   mc alias set $ALIAS $ENDPOINT $ACCESS_KEY $SECRET_KEY"
mc alias set $ALIAS $ENDPOINT $ACCESS_KEY $SECRET_KEY

echo ""
echo "3. 创建桶:"
echo "   mc mb $ALIAS/$BUCKET"
mc mb $ALIAS/$BUCKET

echo ""
echo "4. 创建测试文件并上传:"
echo "   echo 'Hello, Gocun!' > test.txt"
echo "   mc cp test.txt $ALIAS/$BUCKET/"
echo 'Hello, Gocun!' > test.txt
mc cp test.txt $ALIAS/$BUCKET/

echo ""
echo "5. 列出桶中的对象:"
echo "   mc ls $ALIAS/$BUCKET/"
mc ls $ALIAS/$BUCKET/

echo ""
echo "6. 下载文件:"
echo "   mc cp $ALIAS/$BUCKET/test.txt downloaded.txt"
mc cp $ALIAS/$BUCKET/test.txt downloaded.txt

echo ""
echo "7. 验证下载的文件:"
cat downloaded.txt

echo ""
echo "8. 删除对象:"
echo "   mc rm $ALIAS/$BUCKET/test.txt"
mc rm $ALIAS/$BUCKET/test.txt

echo ""
echo "9. 删除桶:"
echo "   mc rb $ALIAS/$BUCKET"
mc rb $ALIAS/$BUCKET

echo ""
echo "清理测试文件..."
rm -f test.txt downloaded.txt

echo ""
echo "测试完成！"
