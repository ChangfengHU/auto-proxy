#!/bin/bash
# 简化的手动部署指南

echo "=== Auto Proxy 手动部署步骤 ==="
echo ""
echo "二进制文件已上传到: /usr/local/bin/auto-proxy"
echo ""
echo "请在服务器上执行以下命令："
echo ""
echo "# 1. 创建工作目录"
echo "mkdir -p /opt/auto-proxy/web"
echo ""
echo "# 2. 创建 HTML 文件"
cat << 'HTMLEOF'
cat > /opt/auto-proxy/web/index.html << 'INDEXHTML'
INDEXHTML
cat web/index.html
cat << 'HTMLEOF'
INDEXHTML
HTMLEOF
echo ""
echo "# 3. 创建 systemd 服务"
cat << 'SERVICEEOF'
cat > /etc/systemd/system/auto-proxy.service << 'SERVICE'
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

[Install]
WantedBy=multi-user.target
SERVICE
SERVICEEOF
echo ""
echo "# 4. 启动服务"
echo "systemctl daemon-reload"
echo "systemctl enable auto-proxy"
echo "systemctl start auto-proxy"
echo "systemctl status auto-proxy"
echo ""
echo "# 5. 配置防火墙（如果有）"
echo "firewall-cmd --add-port=1020/tcp --permanent 2>/dev/null || true"
echo "firewall-cmd --reload 2>/dev/null || true"
echo ""
echo "完成后访问: http://47.111.1.177:1020"
