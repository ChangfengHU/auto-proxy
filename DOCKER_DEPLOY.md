# 🐳 Docker 一键部署指南

## ⚡ 超快速部署

```bash
# 1. 编辑配置（填写 Docker 仓库账号）
vim .env

# 2. 一键部署
cd deploy && ./deploy.sh
```

## 📝 详细步骤

### 1. 准备环境

确保你有：
- ✅ 阿里云容器镜像服务账号
- ✅ 本地安装了 Docker
- ✅ 远程服务器安装了 Docker

### 2. 配置 .env

编辑项目根目录的 `.env` 文件：

```env
# Docker Registry 配置（需要填写）
DOCKER_REGISTRY=registry.cn-hangzhou.aliyuncs.com
DOCKER_USERNAME=你的阿里云账号
DOCKER_PASSWORD=你的Docker密码

# 远程服务器配置（已配置好）
REMOTE_HOST=47.111.1.177
REMOTE_USER=root
REMOTE_PASSWORD=sd@123456*
REMOTE_DIR=/root/projects/_managed/auto-proxy
```

### 3. 执行部署

```bash
cd deploy
./deploy.sh
```

部署脚本会自动：
1. 📦 构建 Docker 镜像
2. ⬆️  推送到阿里云镜像仓库
3. 🚀 在远程服务器拉取镜像
4. ✅ 启动容器

### 4. 访问服务

部署完成后：
- **Web UI**: http://47.111.1.177:1020
- **SOCKS5**: socks5://127.0.0.1:1080

## 🎯 使用步骤

1. 浏览器打开 Web UI
2. 点击「导入配置」
3. 粘贴你的配置：
   ```
   direct.miyaip.online:8001:password:aes-256-gcm
   ```
4. 点击「连接」启动代理
5. 配置浏览器使用 SOCKS5 代理：127.0.0.1:1080

## 🔧 管理命令

### 查看容器状态

```bash
ssh root@47.111.1.177
docker ps | grep auto-proxy
```

### 查看日志

```bash
docker logs -f auto-proxy
```

### 重启容器

```bash
docker restart auto-proxy
```

### 停止容器

```bash
docker stop auto-proxy
```

### 重新部署

```bash
cd deploy
./deploy.sh
```

## 📊 端口说明

| 端口 | 用途 | 说明 |
|------|------|------|
| 1020 | Web UI | 浏览器管理界面 |
| 1080 | SOCKS5 | 代理服务端口 |

## 💾 数据持久化

配置数据保存在服务器：
```
/root/projects/_managed/auto-proxy/data
```

即使容器重启，配置也不会丢失。

## 🚨 故障排查

### 无法访问 Web UI

1. 检查容器是否运行：
   ```bash
   docker ps | grep auto-proxy
   ```

2. 查看容器日志：
   ```bash
   docker logs auto-proxy
   ```

3. 检查端口是否开放：
   ```bash
   netstat -tlnp | grep 1020
   ```

### 代理无法连接

1. 确认服务器上容器正常运行
2. 检查 Web UI 中代理状态是否为「运行中」
3. 确认服务器配置正确

### 需要更新代码

```bash
# 本地修改代码后
cd deploy
./deploy.sh  # 重新构建和部署
```

## 🎨 优势

✅ **简单** - 一键部署，无需手动配置  
✅ **隔离** - Docker 容器，不影响系统  
✅ **稳定** - 自动重启，服务更可靠  
✅ **便捷** - 统一管理，易于维护  
✅ **安全** - 数据持久化，配置不丢失  

## 📚 更多信息

- 详细文档：[README.md](README.md)
- Docker 说明：[deploy/README.md](deploy/README.md)
- 快速开始：[QUICKSTART.md](QUICKSTART.md)
