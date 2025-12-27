#!/usr/bin/env python3
"""
Gocun S3 API 测试脚本（使用 boto3）

安装依赖:
    pip install boto3

使用方法:
    python test_gocun.py
"""

import boto3
from botocore.client import Config

# 配置
ENDPOINT = 'http://localhost:9000'
ACCESS_KEY = 'your-access-key'
SECRET_KEY = 'your-secret-key'
BUCKET = 'test-bucket'
REGION = 'us-east-1'

def main():
    # 创建 S3 客户端
    s3 = boto3.client(
        's3',
        endpoint_url=ENDPOINT,
        aws_access_key_id=ACCESS_KEY,
        aws_secret_access_key=SECRET_KEY,
        region_name=REGION,
        config=Config(signature_version='s3v4')
    )

    print("=== Gocun S3 API 测试（使用 boto3）===\n")

    # 1. 列出所有桶
    print("1. 列出所有桶:")
    list_buckets(s3)

    # 2. 创建桶
    print("\n2. 创建桶:")
    create_bucket(s3, BUCKET)

    # 3. 上传对象
    print("\n3. 上传对象:")
    put_object(s3, BUCKET, 'test.txt', 'Hello, Gocun from Python boto3!')

    # 4. 列出桶中的对象
    print("\n4. 列出桶中的对象:")
    list_objects(s3, BUCKET)

    # 5. 获取对象
    print("\n5. 获取对象:")
    get_object(s3, BUCKET, 'test.txt')

    # 6. 删除对象
    print("\n6. 删除对象:")
    delete_object(s3, BUCKET, 'test.txt')

    # 7. 删除桶
    print("\n7. 删除桶:")
    delete_bucket(s3, BUCKET)

    print("\n测试完成！")


def list_buckets(s3):
    try:
        response = s3.list_buckets()
        buckets = response.get('Buckets', [])
        print(f"找到 {len(buckets)} 个桶:")
        for bucket in buckets:
            print(f"  - {bucket['Name']} (创建时间: {bucket['CreationDate']})")
    except Exception as e:
        print(f"列出桶失败: {e}")


def create_bucket(s3, bucket):
    try:
        s3.create_bucket(Bucket=bucket)
        print(f"成功创建桶: {bucket}")
    except Exception as e:
        print(f"创建桶失败: {e}")


def put_object(s3, bucket, key, content):
    try:
        s3.put_object(Bucket=bucket, Key=key, Body=content.encode('utf-8'))
        print(f"成功上传对象: {bucket}/{key}")
    except Exception as e:
        print(f"上传对象失败: {e}")


def list_objects(s3, bucket):
    try:
        response = s3.list_objects(Bucket=bucket)
        objects = response.get('Contents', [])
        print(f"找到 {len(objects)} 个对象:")
        for obj in objects:
            print(f"  - {obj['Key']} (大小: {obj['Size']} bytes, 最后修改: {obj['LastModified']})")
    except Exception as e:
        print(f"列出对象失败: {e}")


def get_object(s3, bucket, key):
    try:
        response = s3.get_object(Bucket=bucket, Key=key)
        content = response['Body'].read().decode('utf-8')
        print(f"成功获取对象 {bucket}/{key}:")
        print(f"内容: {content}")
    except Exception as e:
        print(f"获取对象失败: {e}")


def delete_object(s3, bucket, key):
    try:
        s3.delete_object(Bucket=bucket, Key=key)
        print(f"成功删除对象: {bucket}/{key}")
    except Exception as e:
        print(f"删除对象失败: {e}")


def delete_bucket(s3, bucket):
    try:
        s3.delete_bucket(Bucket=bucket)
        print(f"成功删除桶: {bucket}")
    except Exception as e:
        print(f"删除桶失败: {e}")


if __name__ == '__main__':
    main()
