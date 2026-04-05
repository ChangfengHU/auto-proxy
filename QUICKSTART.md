# 🚀 快速开始指南

## 10 秒上手

```bash
# 1. 编译
go build -o auto-proxy .

# 2. 启动 Web UI
./auto-proxy daemon

# 3. 浏览器访问
open http://localhost:1020

# 4. 导入配置（在 Web UI 中粘贴）
direct.miyaip.online:8001:your_password:aes-256-gcm

# 5. 点击「连接」启动代理

# 6. 配置浏览器
# SOCKS5: 127.0.0.1:1080
```

## 命令行快速启动

```bash
# 一行启动
./auto-proxy start --config "direct.miyaip.online:8001:password:aes-256-gcm"

# 停止
./auto-proxy stop

# 状态
./auto-proxy status
```

## 远程服务器部署

```bash
# 设置服务器信息
export REMOTE_HOST="152.32.214.95"
export REMOTE_USER="root"
export REMOTE_PASSWORD="sd@123456*"

# 一键部署
./deploy.sh

# 访问 Web UI
open http://152.32.214.95:1020
```

## 支持的配置格式

### 1. 简化格式（推荐）
```
host:port:password:method
```
示例：
```
direct.miyaip.online:8001:sqzaceacxr:aes-256-gcm
```

### 2. Shadowsocks URI
```
ss://base64@server:port#name
```

### 3. Clash YAML
```yaml
proxies:
  - name: server1
    type: ss
    server: direct.miyaip.online
    port: 8001
    cipher: aes-256-gcm
    password: sqzaceacxr
```

### 4. 订阅 URL
```
https://your-subscription-url
```

## 常见问题

**Q: 端口被占用怎么办？**

编辑 `~/.auto-proxy/config.json`：
```json
{
  "local_port": 1025,
  "webui_port": 1020
}
```

**Q: 如何测试代理是否工作？**

```bash
# 使用 curl 测试
curl --proxy socks5://127.0.0.1:1080 https://www.google.com
```

**Q: 如何在终端使用代理？**

```bash
export http_proxy=socks5://127.0.0.1:1080
export https_proxy=socks5://127.0.0.1:1080
```

**Q: 如何设置开机自启？**

使用 systemd（Linux）：
```bash
sudo systemctl enable auto-proxy
```

## 更多帮助

- 详细文档：[README.md](README.md)
- 使用手册：[USAGE.md](USAGE.md)
