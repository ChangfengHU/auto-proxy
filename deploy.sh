#!/bin/bash

# Auto Proxy 远程部署脚本
# 使用方法: ./deploy.sh

set -e

# 配置（从环境变量读取）
REMOTE_HOST=${REMOTE_HOST:-"47.111.1.177"}
REMOTE_USER=${REMOTE_USER:-"root"}
REMOTE_PASSWORD=${REMOTE_PASSWORD:-"sd@123456*"}
REMOTE_PATH="/usr/local/bin/auto-proxy"
SERVICE_FILE="/etc/systemd/system/auto-proxy.service"

echo "=== Auto Proxy 远程部署 ==="
echo ""
echo "目标服务器: $REMOTE_USER@$REMOTE_HOST"
echo ""

# 1. 编译 Linux 版本
echo "[1/6] 编译 Linux 版本..."
GOOS=linux GOARCH=amd64 go build -o auto-proxy-linux .
ls -lh auto-proxy-linux
echo "✓ 编译完成"
echo ""

# 2. 上传二进制文件和 web 目录
echo "[2/6] 上传到服务器..."
sshpass -p "$REMOTE_PASSWORD" scp -o StrictHostKeyChecking=no auto-proxy-linux $REMOTE_USER@$REMOTE_HOST:$REMOTE_PATH
sshpass -p "$REMOTE_PASSWORD" ssh -o StrictHostKeyChecking=no $REMOTE_USER@$REMOTE_HOST "chmod +x $REMOTE_PATH"

# 创建工作目录并上传 web 文件
sshpass -p "$REMOTE_PASSWORD" ssh -o StrictHostKeyChecking=no $REMOTE_USER@$REMOTE_HOST "mkdir -p /opt/auto-proxy/web"
sshpass -p "$REMOTE_PASSWORD" scp -r -o StrictHostKeyChecking=no web/* $REMOTE_USER@$REMOTE_HOST:/opt/auto-proxy/web/
echo "✓ 上传完成"
echo ""

# 3. 创建 systemd 服务
echo "[3/6] 创建 systemd 服务..."
sshpass -p "$REMOTE_PASSWORD" ssh -o StrictHostKeyChecking=no $REMOTE_USER@$REMOTE_HOST << 'ENDSSH'
cat > /etc/systemd/system/auto-proxy.service << 'EOF'
[Unit]
Description=Auto Proxy Service
After=network.target

[Service]
Type=simple
User=root
WorkingDirectory=/opt/auto-proxy
ExecStart=/usr/local/bin/auto-proxy daemon
Restart=always
RestartSec=10
StandardOutput=append:/var/log/auto-proxy.log
StandardError=append:/var/log/auto-proxy-error.log

[Install]
WantedBy=multi-user.target
EOF
ENDSSH
echo "✓ 服务文件创建完成"
echo ""

# 4. 启动服务
echo "[4/6] 启动服务..."
sshpass -p "$REMOTE_PASSWORD" ssh -o StrictHostKeyChecking=no $REMOTE_USER@$REMOTE_HOST << 'ENDSSH'
systemctl daemon-reload
systemctl enable auto-proxy
systemctl restart auto-proxy
sleep 2
systemctl status auto-proxy --no-pager
ENDSSH
echo "✓ 服务已启动"
echo ""

# 5. 配置防火墙
echo "[5/6] 配置防火墙..."
sshpass -p "$REMOTE_PASSWORD" ssh -o StrictHostKeyChecking=no $REMOTE_USER@$REMOTE_HOST << 'ENDSSH'
# 尝试 UFW (Ubuntu/Debian)
if command -v ufw &> /dev/null; then
    ufw allow 1020/tcp 2>/dev/null || true
    echo "✓ UFW 规则已添加"
# 尝试 firewalld (CentOS/RHEL)
elif command -v firewall-cmd &> /dev/null; then
    firewall-cmd --add-port=1020/tcp --permanent 2>/dev/null || true
    firewall-cmd --reload 2>/dev/null || true
    echo "✓ firewalld 规则已添加"
else
    echo "⚠ 未检测到防火墙，请手动开放 1020 端口"
fi
ENDSSH
echo ""

# 6. 显示访问信息
echo "[6/6] 部署完成！"
echo ""
echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
echo "📱 Web UI 访问地址:"
echo "   http://$REMOTE_HOST:1020"
echo ""
echo "🔧 服务管理命令:"
echo "   systemctl status auto-proxy   # 查看状态"
echo "   systemctl restart auto-proxy  # 重启服务"
echo "   systemctl stop auto-proxy     # 停止服务"
echo "   tail -f /var/log/auto-proxy.log  # 查看日志"
echo ""
echo "📖 使用示例:"
echo "   1. 浏览器打开 http://$REMOTE_HOST:1020"
echo "   2. 点击「导入配置」或「添加服务器」"
echo "   3. 粘贴配置: direct.miyaip.online:8001:password:aes-256-gcm"
echo "   4. 点击「连接」启动代理"
echo "   5. 配置浏览器代理: SOCKS5 127.0.0.1:1080"
echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
echo ""

# 清理本地文件
rm -f auto-proxy-linux

echo "✓ 部署完成！"
