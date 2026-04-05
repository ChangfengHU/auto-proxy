#!/bin/bash
set -e

# 加载环境变量
if [ -f .env ]; then
  set -a
  source .env
  set +a
else
  echo "❌ Error: .env file not found in project root."
  exit 1
fi

SERVICE_NAME="auto-proxy"
DOCKER_REGISTRY="${DOCKER_REGISTRY:-registry.cn-hangzhou.aliyuncs.com}"
IMAGE_NAME="${DOCKER_REGISTRY}/vyibc/${SERVICE_NAME}:latest"

if [[ -z "$DOCKER_USERNAME" || -z "$DOCKER_PASSWORD" ]]; then
  echo "❌ Error: Missing DOCKER_USERNAME or DOCKER_PASSWORD in .env"
  exit 1
fi

if [ ! -f "go.mod" ]; then
  echo "❌ Error: Please run this script from the project root directory."
  exit 1
fi

echo "🏗  Building image for $SERVICE_NAME..."

# 先本地编译 Linux 二进制
echo "📦 Building Linux binary..."
GOOS=linux GOARCH=amd64 go build -o auto-proxy-linux .

# 登录 Docker 仓库
echo "$DOCKER_PASSWORD" | docker login --username "$DOCKER_USERNAME" --password-stdin "$DOCKER_REGISTRY"

# 构建并推送镜像
echo "📤 Building and pushing linux/amd64 image to registry..."
docker build \
  --platform linux/amd64 \
  -f deploy/Dockerfile \
  -t "$IMAGE_NAME" \
  .

docker push "$IMAGE_NAME"

echo "✅ Build and Push completed: $IMAGE_NAME"
