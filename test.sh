#!/bin/bash

echo "=== Auto Proxy 快速测试 ==="
echo ""

# 检查编译
if [ ! -f "./auto-proxy" ]; then
    echo "[1] 编译项目..."
    go build -o auto-proxy . || exit 1
    echo "✓ 编译成功"
else
    echo "✓ 二进制文件已存在"
fi
echo ""

# 清理旧配置
echo "[2] 清理旧配置..."
rm -rf ~/.auto-proxy
echo "✓ 配置已清理"
echo ""

# 显示命令
echo "[3] 可用命令："
echo ""
echo "  ./auto-proxy daemon           # 启动 Web UI (http://localhost:1020)"
echo "  ./auto-proxy start --config '...'  # 快速启动"
echo "  ./auto-proxy status           # 查看状态"
echo "  ./auto-proxy stop             # 停止代理"
echo ""

# 显示配置格式
echo "[4] 支持的配置格式："
echo ""
echo "  简化格式:"
echo "    direct.miyaip.online:8001:password:aes-256-gcm"
echo ""
echo "  Shadowsocks URI:"
echo "    ss://YWVzLTI1Ni1nY206cGFzc3dvcmQ@server:8001#name"
echo ""
echo "  Clash YAML 或订阅 URL"
echo ""

# 询问是否启动
echo "[5] 是否现在启动 Web UI? (输入 y 启动，其他键跳过)"
read -t 5 -r answer

if [ "$answer" = "y" ]; then
    echo ""
    echo "🚀 启动 Web UI..."
    echo "   访问: http://localhost:1020"
    echo "   按 Ctrl+C 停止"
    echo ""
    ./auto-proxy daemon
else
    echo ""
    echo "跳过启动，手动运行: ./auto-proxy daemon"
fi

echo ""
echo "=== 测试脚本结束 ==="
