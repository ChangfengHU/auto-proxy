# 🚀 Auto Proxy

轻量级代理管理工具 - 类似 Clash Party / v2rayN，用 Go 实现，带 Web UI

<div align="center">

![Version](https://img.shields.io/badge/version-2.0.0-blue)
![Go](https://img.shields.io/badge/Go-1.21+-00ADD8?logo=go)
![Platform](https://img.shields.io/badge/platform-Linux-orange)
![License](https://img.shields.io/badge/license-MIT-green)

</div>

## ✨ 特性

- 🎯 **智能配置解析** - 自动识别多种配置格式
  - 简化格式：`host:port:password:method`
  - Shadowsocks URI：`ss://...`
  - Clash YAML 配置
  - 订阅 URL

- 🖥️ **Web UI 管理** - 美观的网页界面
  - Dashboard 仪表盘
  - 服务器列表管理
  - 一键启动/停止/切换
  - 延迟测试

- 🔧 **命令行工具** - 快速操作
- 💾 **多服务器管理** - 保存和切换配置
- 🌐 **本地 SOCKS5 代理** - 端口 1080

## 🤖 Codex Skill

已发布 `auto-proxy-vpn` skill，可在任意安装了 Codex 的机器上一键安装：

```bash
bash <(curl -fsSL https://skills.vyibc.com/install-auto-proxy-vpn.sh)
```

安装脚本地址：

```text
https://skills.vyibc.com/install-auto-proxy-vpn.sh
```

Skill 包地址：

```text
https://skills.vyibc.com/auto-proxy-vpn-20260406034151.zip
```

## 📸 截图

Web UI 界面功能：
- Dashboard：实时状态显示
- 服务器管理：添加、删除、切换
- 配置导入：支持多种格式
- 延迟测试：选择最快节点

## 🚀 快速开始

### 1. 编译

```bash
git clone <repo>
cd auto-proxy
go build -o auto-proxy .
```

### 2. 启动 Web UI（推荐）

```bash
./auto-proxy daemon
```

然后浏览器打开：**http://localhost:1020**

### 3. 添加服务器

在 Web UI 中点击「导入配置」，粘贴配置：

```
direct.miyaip.online:8001:your_password:aes-256-gcm
```

或使用「添加服务器」按钮手动填写。

### 4. 启动代理

点击服务器旁边的「连接」按钮，代理将启动在本地 **1080** 端口。

### 5. 配置浏览器

设置浏览器代理：
- 类型：SOCKS5
- 地址：127.0.0.1
- 端口：1080

## 📖 使用方法

### Web UI 方式（推荐）

```bash
# 启动 Web UI
./auto-proxy daemon

# 浏览器访问
open http://localhost:1020
```

### 命令行方式

```bash
# 快速启动（一行配置）
./auto-proxy start --config "direct.miyaip.online:8001:password:aes-256-gcm"

# 使用已保存的服务器
./auto-proxy start --server "my-server"

# 停止代理
./auto-proxy stop

# 查看状态
./auto-proxy status
```

## 🐧 Linux 服务器部署

### Docker 部署（推荐）⭐

使用 Docker 部署，无需安装 Go 环境，一键完成：

```bash
# 1. 配置环境变量
cp .env.example .env
# 编辑 .env，填写 Docker 仓库账号

# 2. 一键部署
cd deploy
./deploy.sh
```

详细说明：[deploy/README.md](deploy/README.md)

### 手动部署

```bash
# 1. 编译 Linux 版本
GOOS=linux GOARCH=amd64 go build -o auto-proxy-linux .

# 2. 上传到服务器
scp auto-proxy-linux root@your-server:/usr/local/bin/auto-proxy

# 3. 设置权限
ssh root@your-server "chmod +x /usr/local/bin/auto-proxy"

# 4. 创建 systemd 服务
ssh root@your-server "cat > /etc/systemd/system/auto-proxy.service << 'EOF'
[Unit]
Description=Auto Proxy Service
After=network.target

[Service]
Type=simple
ExecStart=/usr/local/bin/auto-proxy daemon
Restart=always

[Install]
WantedBy=multi-user.target
EOF"

# 5. 启动服务
ssh root@your-server "systemctl daemon-reload && systemctl enable auto-proxy && systemctl start auto-proxy"

# 6. 开放端口
ssh root@your-server "ufw allow 1020/tcp"
```

### 访问远程 Web UI

```
http://your-server-ip:1020
```

## 📦 支持的配置格式

### 1. 简化格式（最简单）

```
direct.miyaip.online:8001:your_password:aes-256-gcm
```

### 2. Shadowsocks URI

```
ss://YWVzLTI1Ni1nY206cGFzc3dvcmQ@server:8001#MyServer
```

### 3. Clash YAML

```yaml
proxies:
  - name: "my-server"
    type: ss
    server: direct.miyaip.online
    port: 8001
    cipher: aes-256-gcm
    password: "your_password"
```

### 4. 订阅 URL

```
https://example.com/subscribe?token=xxx
```

## 🔧 配置文件

配置存储在：`~/.auto-proxy/config.json`

```json
{
  "servers": [
    {
      "name": "server1",
      "type": "shadowsocks",
      "server": "direct.miyaip.online",
      "port": 8001,
      "password": "your_password",
      "cipher": "aes-256-gcm"
    }
  ],
  "current": "server1",
  "local_port": 1080,
  "webui_port": 1020
}
```

## 🌐 使用代理

### 浏览器（Chrome/Edge）

使用 [SwitchyOmega](https://chrome.google.com/webstore/detail/proxy-switchyomega/) 插件：
- 协议：SOCKS5
- 地址：127.0.0.1
- 端口：1080

### 终端

```bash
export http_proxy=socks5://127.0.0.1:1080
export https_proxy=socks5://127.0.0.1:1080

# 测试
curl https://www.google.com
```

### Git

```bash
git config --global http.proxy socks5://127.0.0.1:1080
git config --global https.proxy socks5://127.0.0.1:1080
```

## 🛠️ 服务管理

```bash
# 查看状态
systemctl status auto-proxy

# 重启服务
systemctl restart auto-proxy

# 停止服务
systemctl stop auto-proxy

# 查看日志
journalctl -u auto-proxy -f
```

## 📡 API 接口

```bash
# 获取状态
curl http://localhost:1020/api/proxy/status

# 启动代理
curl -X POST http://localhost:1020/api/proxy/start

# 停止代理
curl -X POST http://localhost:1020/api/proxy/stop

# 列出服务器
curl http://localhost:1020/api/servers

# 导入配置
curl -X POST http://localhost:1020/api/import \
  -H "Content-Type: application/json" \
  -d '{"content":"host:port:pass:method"}'
```

## 🏗️ 项目结构

```
auto-proxy/
├── main.go              # 入口
├── internal/
│   ├── config/          # 配置管理和解析
│   ├── ss/              # Shadowsocks 代理
│   └── api/             # Web API 服务
├── web/
│   └── index.html       # Web UI 界面
├── deploy.sh            # 自动部署脚本
└── test.sh              # 本地测试脚本
```

## 🔄 未来计划

- [ ] 内置 go-shadowsocks2（无需外部依赖）
- [ ] 支持 VMess、Trojan 协议
- [ ] PAC 规则路由
- [ ] 流量统计图表
- [ ] 自动选择最快节点
- [ ] Docker 镜像
- [ ] Windows 和 macOS 支持

## 📝 参考项目

- [clash-party](https://github.com/mihomo-party-org/clash-party) - UI 设计参考
- [v2rayN](https://github.com/2dust/v2rayN) - 功能参考
- [go-shadowsocks2](https://github.com/shadowsocks/go-shadowsocks2) - 协议实现

## 📄 许可证

MIT License

## 🤝 贡献

欢迎提交 Issue 和 Pull Request！

---

<div align="center">
Made with ❤️ by <a href="https://github.com/yourusername">Your Name</a>
</div>
