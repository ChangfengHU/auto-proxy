# Auto Proxy - 轻量级代理管理工具

## 🎯 特性

- ✅ **智能配置解析** - 支持多种格式自动识别
  - 简化格式：`host:port:password:method`
  - Shadowsocks URI：`ss://...`
  - Clash YAML 配置
  - 订阅 URL

- ✅ **Web UI 管理界面** - 美观的网页管理
  - Dashboard 仪表盘
  - 服务器列表管理
  - 一键启动/停止/切换
  - 延迟测试

- ✅ **命令行工具** - 快速操作
- ✅ **多服务器管理** - 保存和切换配置
- ✅ **本地 SOCKS5 代理** - 端口 1080

## 🚀 快速开始

### 1. 编译

```bash
cd auto-proxy
go build -o auto-proxy .
```

### 2. 启动 Web UI

```bash
./auto-proxy daemon
```

然后在浏览器打开：http://localhost:1020

### 3. 快速启动（命令行）

```bash
# 使用配置字符串
./auto-proxy start --config "direct.miyaip.online:8001:your_password:aes-256-gcm"

# 使用已保存的服务器
./auto-proxy start --server "server1"

# 停止代理
./auto-proxy stop

# 查看状态
./auto-proxy status
```

## 📖 使用方法

### Web UI 方式（推荐）

1. **启动 Web UI**
   ```bash
   ./auto-proxy daemon
   ```

2. **浏览器访问** http://localhost:1020

3. **添加服务器**
   - 点击"添加服务器"按钮
   - 填写服务器信息
   - 或者使用"导入配置"功能

4. **启动代理**
   - 选择一个服务器
   - 点击"连接"按钮
   - 代理自动启动在本地 1080 端口

5. **配置浏览器/系统代理**
   ```
   SOCKS5 代理: 127.0.0.1:1080
   ```

### 命令行方式

```bash
# 一键启动（支持多种格式）
./auto-proxy start --config "direct.miyaip.online:8001:password:aes-256-gcm"
./auto-proxy start --config "ss://Y2hhY2hhMjA6cGFzc3dvcmQ@server:8388#name"

# 使用已保存的服务器
./auto-proxy start --server "my-server"

# 停止代理
./auto-proxy stop

# 查看状态
./auto-proxy status
```

## 📦 配置格式支持

### 1. 简化格式（最简单）

```
direct.miyaip.online:8001:your_password:aes-256-gcm
```

格式：`host:port:password:method`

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

配置文件位置：`~/.auto-proxy/config.json`

```json
{
  "servers": [
    {
      "name": "server1",
      "type": "shadowsocks",
      "server": "direct.miyaip.online",
      "port": 8001,
      "password": "your_password",
      "cipher": "aes-256-gcm",
      "latency": 45
    }
  ],
  "current": "server1",
  "local_port": 1080,
  "webui_port": 1020,
  "proxy_status": "running"
}
```

## 🐧 Linux 部署

### 1. 上传到服务器

```bash
scp auto-proxy root@152.32.214.95:/usr/local/bin/
```

### 2. 添加执行权限

```bash
chmod +x /usr/local/bin/auto-proxy
```

### 3. 启动服务

```bash
# 后台运行
nohup /usr/local/bin/auto-proxy daemon > /var/log/auto-proxy.log 2>&1 &

# 或者使用 systemd（推荐）
cat > /etc/systemd/system/auto-proxy.service << 'EOF'
[Unit]
Description=Auto Proxy Service
After=network.target

[Service]
Type=simple
User=root
ExecStart=/usr/local/bin/auto-proxy daemon
Restart=always
RestartSec=10

[Install]
WantedBy=multi-user.target
EOF

# 启动服务
systemctl daemon-reload
systemctl enable auto-proxy
systemctl start auto-proxy
systemctl status auto-proxy
```

### 4. 访问 Web UI

```
http://服务器IP:1020
```

**注意**：如果有防火墙，需要开放 1020 端口：

```bash
# Ubuntu/Debian
ufw allow 1020

# CentOS/RHEL
firewall-cmd --add-port=1020/tcp --permanent
firewall-cmd --reload
```

## 🌐 使用代理

### 浏览器配置

1. **Chrome/Edge** - 使用 SwitchyOmega 插件
   - 协议：SOCKS5
   - 地址：127.0.0.1
   - 端口：1080

2. **Firefox** - 设置 > 网络设置
   - SOCKS5 主机：127.0.0.1
   - 端口：1080

### 终端使用

```bash
# 临时使用
export http_proxy=socks5://127.0.0.1:1080
export https_proxy=socks5://127.0.0.1:1080

# 测试
curl --proxy socks5://127.0.0.1:1080 https://www.google.com
```

### Git 使用代理

```bash
git config --global http.proxy socks5://127.0.0.1:1080
git config --global https.proxy socks5://127.0.0.1:1080
```

## 🛠️ 高级功能

### 自定义端口

编辑配置文件 `~/.auto-proxy/config.json`：

```json
{
  "local_port": 1025,  // SOCKS5 代理端口
  "webui_port": 1020   // Web UI 端口
}
```

### 批量导入服务器

在 Web UI 中粘贴多行配置：

```
direct.miyaip.online:8001:password1:aes-256-gcm
ss://YWVzLTI1Ni1nY206cGFzc3dvcmQy@server2:8002#Server2
https://subscribe-url.com/link
```

### 延迟测试

- Web UI：点击服务器旁边的"测速"按钮
- CLI：通过 API 接口调用

## 📝 API 接口

Web UI 基于 RESTful API，可以自己开发客户端：

```bash
# 获取状态
curl http://localhost:1020/api/proxy/status

# 启动代理
curl -X POST http://localhost:1020/api/proxy/start \
  -H "Content-Type: application/json" \
  -d '{"server_name":"server1"}'

# 停止代理
curl -X POST http://localhost:1020/api/proxy/stop

# 列出服务器
curl http://localhost:1020/api/servers

# 添加服务器
curl -X POST http://localhost:1020/api/servers \
  -H "Content-Type: application/json" \
  -d '{
    "name": "my-server",
    "type": "shadowsocks",
    "server": "example.com",
    "port": 8001,
    "password": "xxx",
    "cipher": "aes-256-gcm"
  }'

# 导入配置
curl -X POST http://localhost:1020/api/import \
  -H "Content-Type: application/json" \
  -d '{"content":"direct.miyaip.online:8001:pass:aes-256-gcm"}'
```

## ⚠️ 注意事项

1. **Shadowsocks 客户端依赖**
   - 当前版本需要系统安装 `shadowsocks-local`
   - 未来版本将集成 go-shadowsocks2 库

2. **端口占用**
   - 确保 1020（Web UI）和 1080（代理）端口未被占用
   - 可以在配置文件中修改端口

3. **权限**
   - Linux 上绑定低端口(<1024)需要 root 权限
   - 建议使用 1024 以上端口

## 🔄 未来计划

- [ ] 内置 go-shadowsocks2 实现（无需外部依赖）
- [ ] 支持 VMess、Trojan 协议
- [ ] 规则路由（PAC）
- [ ] 流量统计图表
- [ ] 自动选择最快节点
- [ ] 订阅自动更新
- [ ] Docker 镜像

## 📄 许可证

MIT License

## 🤝 贡献

欢迎提交 Issue 和 Pull Request！
