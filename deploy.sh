#!/bin/bash

# Unki项目部署脚本
# 用于部署到阿里云Serverless服务

set -e

echo "开始部署Unki项目..."

# 检查必要工具
if ! command -v terraform &> /dev/null; then
    echo "错误: 未找到terraform，请先安装"
    exit 1
fi

if ! command -v fc &> /dev/null; then
    echo "错误: 未找到阿里云函数计算CLI，请先安装"
    exit 1
fi

# 构建后端
echo "构建后端服务..."
cd packages/backend
go build -o bin/server main.go
if [ $? -ne 0 ]; then
    echo "后端构建失败"
    exit 1
fi

# 构建前端
echo "构建前端H5应用..."
cd ../frontend
npm install
npm run build:h5

# 部署后端到函数计算
echo "部署后端到阿里云函数计算..."
cd ../../
mkdir -p deploy/backend
cp packages/backend/bin/server deploy/backend/
cp -r packages/backend/config deploy/backend/

# 创建函数计算部署配置
cat > deploy/function-config.json << EOF
{
  "service": {
    "name": "unki-backend",
    "description": "Unki后端服务"
  },
  "function": {
    "name": "api-server",
    "description": "Unki API服务",
    "runtime": "custom",
    "handler": "server",
    "codeUri": "./backend",
    "environmentVariables": {
      "PORT": "9000",
      "ENV": "production",
      "DB_DRIVER": "mysql",
      "DB_HOST": "${DB_HOST:-localhost}",
      "DB_PORT": "${DB_PORT:-3306}",
      "DB_USER": "${DB_USER:-root}",
      "DB_PASSWORD": "${DB_PASSWORD:-}",
      "DB_NAME": "${DB_NAME:-unki}",
      "JWT_SECRET": "${JWT_SECRET:-unki_default_secret}"
    },
    "instanceConcurrency": 10,
    "instanceType": "e1",
    "memorySize": 512,
    "timeout": 30
  }
}
EOF

# 部署函数
echo "正在部署函数..."
fc deploy -t deploy/function-config.json

# 部署前端到OSS
echo "部署前端到阿里云OSS..."
# 这里需要配置ossutil工具来上传静态文件
if command -v ossutil &> /dev/null; then
    ossutil cp -r packages/frontend/dist oss://unki-frontend-h5/ --force
else
    echo "警告: 未找到ossutil，请手动上传前端文件到OSS"
fi

echo "部署完成！"
echo "后端API地址: https://<service-name>.<region>.fc.aliyuncs.com/2016-08-15/proxy/unki-backend/api-server/"
echo "前端H5地址: https://unki-frontend-h5.<region>.aliyuncs.com"