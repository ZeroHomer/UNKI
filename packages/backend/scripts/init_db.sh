#!/bin/bash

# 数据库初始化脚本
# 用于在阿里云函数计算环境中初始化数据库

set -e

echo "开始初始化数据库..."

# 检查必要环境变量
if [ -z "$DB_HOST" ] || [ -z "$DB_USER" ] || [ -z "$DB_PASSWORD" ] || [ -z "$DB_NAME" ]; then
    echo "错误: 缺少必要的数据库环境变量"
    echo "请设置: DB_HOST, DB_USER, DB_PASSWORD, DB_NAME"
    exit 1
fi

# 运行数据库迁移
echo "执行数据库迁移..."
go run main.go migrate

echo "数据库初始化完成！"