#!/bin/bash

echo "=== Auto Proxy 本地测试 ==="
echo ""

# 1. 编译
echo "[1/5] 编译项目..."
go build -o auto-proxy . || exit 1
echo "✓ 编译成功"
echo ""

# 2. 测试配置解析
echo "[2/5] 测试配置解析..."
cat > /tmp/test-config.go << 'GOEOF'
package main

import (
"fmt"
"auto-proxy/internal/config"
)

func main() {
// 测试简化格式
servers, err := config.ParseConfig("test.com:8001:password:aes-256-gcm")
if err != nil {
fmt.Println("❌ 简化格式解析失败:", err)
return
}
fmt.Println("✓ 简化格式解析成功:", servers[0].Name)

// 测试 Clash YAML
yaml := `
proxies:
  - name: test-server
    type: ss
    server: example.com
    port: 8001
    cipher: aes-256-gcm
    password: testpass
`
servers, err = config.ParseConfig(yaml)
if err != nil {
fmt.Println("❌ YAML解析失败:", err)
return
}
fmt.Println("✓ YAML解析成功:", servers[0].Name)

fmt.Println("✓ 所有配置解析测试通过")
}
GOEOF

go run /tmp/test-config.go || exit 1
rm /tmp/test-config.go
echo ""

# 3. 测试配置管理
echo "[3/5] 测试配置管理..."
rm -rf ~/.auto-proxy
./auto-proxy status 2>/dev/null
if [ -d ~/.auto-proxy ]; then
    echo "✓ 配置目录创建成功"
else
    echo "❌ 配置目录创建失败"
    exit 1
fi
echo ""

# 4. 显示使用示例
echo "[4/5] 使用示例："
echo ""
echo "# 启动 Web UI（推荐）"
echo "  ./auto-proxy daemon"
echo "  然后访问: http://localhost:1020"
echo ""
echo "# 快速启动（命令行）"
echo "  ./auto-proxy start --config 'direct.miyaip.online:8001:password:aes-256-gcm'"
echo ""
echo "# 查看状态"
echo "  ./auto-proxy status"
echo ""

# 5. 询问是否启动 Web UI
echo "[5/5] 是否启动 Web UI 测试? (y/n)"
read -r answer

if [ "$answer" = "y" ]; then
    echo "启动 Web UI（按 Ctrl+C 停止）..."
    ./auto-proxy daemon
fi

echo ""
echo "=== 测试完成 ==="
