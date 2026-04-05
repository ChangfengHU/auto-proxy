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
WEB_UI_PORT=1020
SOCKS_PORT=1080
DOCKER_REGISTRY="${DOCKER_REGISTRY:-registry.cn-hangzhou.aliyuncs.com}"
IMAGE_NAME="${DOCKER_REGISTRY}/vyibc/${SERVICE_NAME}:latest"
REMOTE_DIR="${REMOTE_DIR:-/root/projects/_managed/${SERVICE_NAME}}"

if [[ -z "$DOCKER_USERNAME" || -z "$DOCKER_PASSWORD" || -z "$REMOTE_HOST" || -z "$REMOTE_PASSWORD" ]]; then
  echo "❌ Error: Missing DOCKER_USERNAME, DOCKER_PASSWORD, REMOTE_HOST, or REMOTE_PASSWORD in .env"
  exit 1
fi

# 创建临时文件
REMOTE_SCRIPT=$(mktemp)
REMOTE_ENV_FILE=$(mktemp)

# 创建远程 .env 文件
cat > "$REMOTE_ENV_FILE" <<EOF
SERVICE_NAME=$SERVICE_NAME
DOCKER_USERNAME=$DOCKER_USERNAME
DOCKER_PASSWORD=$DOCKER_PASSWORD
DOCKER_REGISTRY=$DOCKER_REGISTRY
IMAGE_NAME=$IMAGE_NAME
REMOTE_DIR=$REMOTE_DIR
EOF

# 创建远程部署脚本
cat > "$REMOTE_SCRIPT" <<'EOF'
#!/bin/bash
set -e

set -a
source "$REMOTE_DIR/.env"
set +a

mkdir -p "$REMOTE_DIR/data"

echo "$DOCKER_PASSWORD" | docker login --username "$DOCKER_USERNAME" --password-stdin "$DOCKER_REGISTRY"
docker pull "$IMAGE_NAME"

# 停止并删除旧容器
if [ "$(docker ps -aq -f name=$SERVICE_NAME)" ]; then
  docker stop $SERVICE_NAME || true
  docker rm $SERVICE_NAME || true
fi

# 运行新容器
docker run -d \
  --name $SERVICE_NAME \
  --restart unless-stopped \
  -p 1020:1020 \
  -p 1080:1080 \
  -v "$REMOTE_DIR/data:/root/.auto-proxy" \
  "$IMAGE_NAME"

# 清理旧镜像
docker image prune -f

echo "✅ Service deployed successfully"
echo "   Web UI: http://$(hostname -I | awk '{print $1}'):1020"
echo "   SOCKS5: socks5://127.0.0.1:1080"
EOF

# 替换变量
sed "s|\$REMOTE_DIR|$REMOTE_DIR|g" "$REMOTE_SCRIPT" > "${REMOTE_SCRIPT}.tmp"
mv "${REMOTE_SCRIPT}.tmp" "$REMOTE_SCRIPT"

echo "📦 Deploying to remote server: $REMOTE_HOST"

# 上传文件到服务器
sshpass -p "$REMOTE_PASSWORD" ssh -o StrictHostKeyChecking=no "$REMOTE_USER@$REMOTE_HOST" "mkdir -p $REMOTE_DIR"
sshpass -p "$REMOTE_PASSWORD" scp -o StrictHostKeyChecking=no "$REMOTE_ENV_FILE" "$REMOTE_USER@$REMOTE_HOST:$REMOTE_DIR/.env"
sshpass -p "$REMOTE_PASSWORD" scp -o StrictHostKeyChecking=no "$REMOTE_SCRIPT" "$REMOTE_USER@$REMOTE_HOST:$REMOTE_DIR/deploy.sh"

# 执行部署脚本
echo "🚀 Running deployment on remote server..."
sshpass -p "$REMOTE_PASSWORD" ssh -o StrictHostKeyChecking=no "$REMOTE_USER@$REMOTE_HOST" "bash $REMOTE_DIR/deploy.sh"

# 清理临时文件
rm -f "$REMOTE_SCRIPT"
rm -f "$REMOTE_ENV_FILE"

echo ""
echo "🎉 Remote deploy finished!"
echo ""
echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
echo "📱 Web UI: http://$REMOTE_HOST:1020"
echo "🔌 SOCKS5: socks5://127.0.0.1:1080"
echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
