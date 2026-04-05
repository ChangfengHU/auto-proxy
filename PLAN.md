# Auto Proxy - 开发计划

## 目标
实现类似 Clash Party 的轻量级代理工具（Go + Web UI），Linux 版本

## 核心功能
1. ✅ 支持多种配置格式自动解析
   - Clash YAML
   - Shadowsocks ss://
   - 简化格式：host:port:password:method
   
2. ✅ Web UI（端口 1020）
   - Dashboard：状态、流量统计
   - 服务器管理：添加、切换、删除
   - 配置导入：粘贴/订阅URL
   
3. ✅ SOCKS5 代理（端口 1080）
   - go-shadowsocks2 实现
   - 进程管理
   
4. ✅ 功能
   - 延迟测试
   - 连接测试
   - 配置持久化

## 技术栈
- 后端：Go + Gin + go-shadowsocks2
- 前端：纯 HTML/CSS/JS（无需编译）
- 配置：~/.auto-proxy/config.json
