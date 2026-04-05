# Auto Proxy Docker 部署指南

## 前置要求

- Docker 已安装在本地和远程服务器
- 阿里云容器镜像服务账号（或其他 Docker Registry）
- `sshpass` 已安装（用于自动化部署）

## 快速开始

### 1. 配置环境变量

复制并编辑 `.env` 文件：

```bash
cp .env.example .env
```

编辑 `.env`，填写你的配置：

```env
# Docker Registry 配置
DOCKER_REGISTRY=registry.cn-hangzhou.aliyuncs.com
DOCKER_USERNAME=your_username
DOCKER_PASSWORD=your_password

# 远程服务器配置
REMOTE_HOST=47.111.1.177
REMOTE_USER=root
REMOTE_PASSWORD=your_password
REMOTE_DIR=/root/projects/_managed/auto-proxy
```

### 2. 一键部署

```bash
cd deploy
./deploy.sh
```

这个脚本会：
1. 构建 Docker 镜像
2. 推送到镜像仓库
3. 在远程服务器上拉取并运行镜像

### 3. 访问服务

部署完成后，访问：
- Web UI: http://47.111.1.177:1020
- SOCKS5: socks5://127.0.0.1:1080

## 手动步骤

如果需要单独执行某个步骤：

### 仅构建和推送镜像

```bash
./build-push.sh
```

### 仅远程部署

```bash
./remote-run.sh
```

## Docker 端口说明

- `1020`: Web UI 管理界面
- `1080`: SOCKS5 代理端口

## 数据持久化

容器配置数据保存在：
```
/root/projects/_managed/auto-proxy/data
```

映射到容器内的：
```
/root/.auto-proxy
```

## 管理命令

### 查看容器日志

```bash
ssh root@47.111.1.177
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

### 删除容器

```bash
docker stop auto-proxy
docker rm auto-proxy
```

## 本地测试

在本地测试 Docker 镜像：

```bash
# 构建镜像
docker build -f deploy/Dockerfile -t auto-proxy:test .

# 运行容器
docker run -d \
  --name auto-proxy-test \
  -p 1020:1020 \
  -p 1080:1080 \
  auto-proxy:test

# 访问 http://localhost:1020
```

## 故障排查

### 查看容器日志

```bash
docker logs auto-proxy
```

### 进入容器

```bash
docker exec -it auto-proxy sh
```

### 检查端口

```bash
netstat -tlnp | grep -E '1020|1080'
```
