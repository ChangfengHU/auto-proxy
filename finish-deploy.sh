#!/usr/bin/expect -f
set timeout 30
set password "sd@123456*"
set host "47.111.1.177"

spawn ssh root@$host

expect "password:"
send "$password\r"

expect "#"
send "mkdir -p /opt/auto-proxy/web\r"

expect "#"
send "cat > /opt/auto-proxy/web/index.html << 'ENDHTML'\r"
<!DOCTYPE html>
<html lang="zh-CN">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Auto Proxy - 代理管理</title>
    <style>
        * {
            margin: 0;
            padding: 0;
            box-sizing: border-box;
        }
        
        body {
            font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, Arial, sans-serif;
            background: #1a1a1a;
            color: #e0e0e0;
            padding: 20px;
        }
        
        .container {
            max-width: 1200px;
            margin: 0 auto;
        }
        
        header {
            text-align: center;
            margin-bottom: 40px;
        }
        
        h1 {
            font-size: 2.5em;
            margin-bottom: 10px;
            background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
            -webkit-background-clip: text;
            -webkit-text-fill-color: transparent;
        }
        
        .status-card {
            background: #2d2d2d;
            border-radius: 12px;
            padding: 30px;
            margin-bottom: 30px;
            box-shadow: 0 4px 6px rgba(0, 0, 0, 0.3);
        }
        
        .status-header {
            display: flex;
            justify-content: space-between;
            align-items: center;
            margin-bottom: 20px;
        }
        
        .status-indicator {
            display: flex;
            align-items: center;
            gap: 10px;
            font-size: 1.2em;
        }
        
        .status-dot {
            width: 12px;
            height: 12px;
            border-radius: 50%;
            animation: pulse 2s infinite;
        }
        
        .status-dot.running {
            background: #4ade80;
        }
        
        .status-dot.stopped {
            background: #ef4444;
        }
        
        @keyframes pulse {
            0%, 100% { opacity: 1; }
            50% { opacity: 0.5; }
        }
        
        .btn {
            padding: 10px 24px;
            border: none;
            border-radius: 8px;
            font-size: 14px;
            cursor: pointer;
            transition: all 0.3s;
            font-weight: 500;
        }
        
        .btn-primary {
            background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
            color: white;
        }
        
        .btn-primary:hover {
            transform: translateY(-2px);
            box-shadow: 0 4px 12px rgba(102, 126, 234, 0.4);
        }
        
        .btn-danger {
            background: #ef4444;
            color: white;
        }
        
        .btn-danger:hover {
            background: #dc2626;
        }
        
        .btn-secondary {
            background: #4b5563;
            color: white;
        }
        
        .btn-secondary:hover {
            background: #374151;
        }
        
        .server-info {
            display: grid;
            grid-template-columns: repeat(auto-fit, minmax(200px, 1fr));
            gap: 20px;
            margin-top: 20px;
        }
        
        .info-item {
            background: #1f1f1f;
            padding: 15px;
            border-radius: 8px;
        }
        
        .info-label {
            font-size: 0.85em;
            color: #9ca3af;
            margin-bottom: 5px;
        }
        
        .info-value {
            font-size: 1.1em;
            font-weight: 500;
        }
        
        .section-title {
            font-size: 1.5em;
            margin-bottom: 20px;
            display: flex;
            justify-content: space-between;
            align-items: center;
        }
        
        .server-list {
            display: grid;
            gap: 15px;
        }
        
        .server-item {
            background: #2d2d2d;
            border-radius: 8px;
            padding: 20px;
            display: flex;
            justify-content: space-between;
            align-items: center;
            transition: all 0.3s;
            border: 2px solid transparent;
        }
        
        .server-item:hover {
            border-color: #667eea;
        }
        
        .server-item.active {
            border-color: #4ade80;
            background: #2d3d2d;
        }
        
        .server-details {
            flex: 1;
        }
        
        .server-name {
            font-size: 1.1em;
            font-weight: 500;
            margin-bottom: 8px;
        }
        
        .server-meta {
            font-size: 0.9em;
            color: #9ca3af;
        }
        
        .server-actions {
            display: flex;
            gap: 10px;
        }
        
        .latency {
            display: inline-block;
            padding: 4px 12px;
            border-radius: 12px;
            font-size: 0.85em;
            font-weight: 500;
        }
        
        .latency.good {
            background: #065f4620;
            color: #4ade80;
        }
        
        .latency.medium {
            background: #ca810020;
            color: #fbbf24;
        }
        
        .latency.bad {
            background: #99151520;
            color: #ef4444;
        }
        
        .import-section {
            background: #2d2d2d;
            border-radius: 12px;
            padding: 30px;
            margin-top: 30px;
        }
        
        textarea {
            width: 100%;
            min-height: 150px;
            background: #1f1f1f;
            border: 2px solid #3f3f3f;
            border-radius: 8px;
            padding: 15px;
            color: #e0e0e0;
            font-family: monospace;
            font-size: 14px;
            margin-bottom: 15px;
            resize: vertical;
        }
        
        textarea:focus {
            outline: none;
            border-color: #667eea;
        }
        
        .modal {
            display: none;
            position: fixed;
            top: 0;
            left: 0;
            width: 100%;
            height: 100%;
            background: rgba(0, 0, 0, 0.8);
            z-index: 1000;
            justify-content: center;
            align-items: center;
        }
        
        .modal.show {
            display: flex;
        }
        
        .modal-content {
            background: #2d2d2d;
            border-radius: 12px;
            padding: 30px;
            max-width: 500px;
            width: 90%;
        }
        
        .modal-title {
            font-size: 1.5em;
            margin-bottom: 20px;
        }
        
        .form-group {
            margin-bottom: 20px;
        }
        
        .form-label {
            display: block;
            margin-bottom: 8px;
            font-size: 0.9em;
            color: #9ca3af;
        }
        
        input[type="text"],
        input[type="number"],
        input[type="password"],
        select {
            width: 100%;
            padding: 10px 15px;
            background: #1f1f1f;
            border: 2px solid #3f3f3f;
            border-radius: 8px;
            color: #e0e0e0;
            font-size: 14px;
        }
        
        input:focus, select:focus {
            outline: none;
            border-color: #667eea;
        }
        
        .form-actions {
            display: flex;
            gap: 10px;
            justify-content: flex-end;
        }
        
        .toast {
            position: fixed;
            top: 20px;
            right: 20px;
            background: #2d2d2d;
            padding: 15px 20px;
            border-radius: 8px;
            box-shadow: 0 4px 12px rgba(0, 0, 0, 0.3);
            z-index: 2000;
            animation: slideIn 0.3s;
        }
        
        @keyframes slideIn {
            from {
                transform: translateX(400px);
                opacity: 0;
            }
            to {
                transform: translateX(0);
                opacity: 1;
            }
        }
        
        .toast.success {
            border-left: 4px solid #4ade80;
        }
        
        .toast.error {
            border-left: 4px solid #ef4444;
        }
    </style>
</head>
<body>
    <div class="container">
        <header>
            <h1>🚀 Auto Proxy</h1>
            <p>轻量级代理管理工具</p>
        </header>
        
        <!-- 状态卡片 -->
        <div class="status-card">
            <div class="status-header">
                <div class="status-indicator">
                    <div class="status-dot" id="statusDot"></div>
                    <span id="statusText">检查中...</span>
                </div>
                <div>
                    <button class="btn btn-primary" id="btnStart" onclick="startProxy()">启动代理</button>
                    <button class="btn btn-danger" id="btnStop" onclick="stopProxy()" style="display: none;">停止代理</button>
                    <button class="btn btn-secondary" onclick="testConnection()">测试连接</button>
                </div>
            </div>
            
            <div class="server-info">
                <div class="info-item">
                    <div class="info-label">当前服务器</div>
                    <div class="info-value" id="currentServer">未选择</div>
                </div>
                <div class="info-item">
                    <div class="info-label">本地端口</div>
                    <div class="info-value" id="localPort">1080</div>
                </div>
                <div class="info-item">
                    <div class="info-label">代理地址</div>
                    <div class="info-value">socks5://127.0.0.1:<span id="proxyPort">1080</span></div>
                </div>
            </div>
        </div>
        
        <!-- 服务器列表 -->
        <div class="status-card">
            <div class="section-title">
                <span>服务器列表</span>
                <button class="btn btn-primary" onclick="showAddServerModal()">+ 添加服务器</button>
            </div>
            <div class="server-list" id="serverList">
                <p style="text-align: center; color: #9ca3af;">暂无服务器配置</p>
            </div>
        </div>
        
        <!-- 导入配置 -->
        <div class="import-section">
            <div class="section-title">导入配置</div>
            <textarea id="importContent" placeholder="粘贴配置内容...
支持格式：
1. 简化格式：direct.miyaip.online:8001:password:aes-256-gcm
2. Shadowsocks链接：ss://...
3. Clash YAML配置
4. 订阅URL：https://..."></textarea>
            <button class="btn btn-primary" onclick="importConfig()">导入</button>
        </div>
    </div>
    
    <!-- 添加服务器模态框 -->
    <div class="modal" id="addServerModal">
        <div class="modal-content">
            <h2 class="modal-title">添加服务器</h2>
            <form id="addServerForm" onsubmit="addServer(event)">
                <div class="form-group">
                    <label class="form-label">服务器名称</label>
                    <input type="text" name="name" placeholder="例如: Server1" required>
                </div>
                <div class="form-group">
                    <label class="form-label">服务器地址</label>
                    <input type="text" name="server" placeholder="例如: direct.miyaip.online" required>
                </div>
                <div class="form-group">
                    <label class="form-label">端口</label>
                    <input type="number" name="port" placeholder="例如: 8001" required>
                </div>
                <div class="form-group">
                    <label class="form-label">密码</label>
                    <input type="password" name="password" required>
                </div>
                <div class="form-group">
                    <label class="form-label">加密方法</label>
                    <select name="cipher">
                        <option value="aes-256-gcm">aes-256-gcm</option>
                        <option value="aes-128-gcm">aes-128-gcm</option>
                        <option value="chacha20-ietf-poly1305">chacha20-ietf-poly1305</option>
                    </select>
                </div>
                <div class="form-actions">
                    <button type="button" class="btn btn-secondary" onclick="closeModal()">取消</button>
                    <button type="submit" class="btn btn-primary">添加</button>
                </div>
            </form>
        </div>
    </div>
    
    <script>
        let currentStatus = null;
        let servers = [];
        
        // 初始化
        document.addEventListener('DOMContentLoaded', function() {
            loadStatus();
            loadServers();
            setInterval(loadStatus, 3000); // 每3秒刷新状态
        });
        
        // 加载状态
        async function loadStatus() {
            try {
                const res = await fetch('/api/proxy/status');
                const data = await res.json();
                
                if (data.success) {
                    currentStatus = data.data;
                    updateStatusUI();
                }
            } catch (err) {
                console.error('加载状态失败:', err);
            }
        }
        
        // 更新状态UI
        function updateStatusUI() {
            const statusDot = document.getElementById('statusDot');
            const statusText = document.getElementById('statusText');
            const btnStart = document.getElementById('btnStart');
            const btnStop = document.getElementById('btnStop');
            
            if (currentStatus.running) {
                statusDot.className = 'status-dot running';
                statusText.textContent = '运行中';
                btnStart.style.display = 'none';
                btnStop.style.display = 'inline-block';
            } else {
                statusDot.className = 'status-dot stopped';
                statusText.textContent = '未运行';
                btnStart.style.display = 'inline-block';
                btnStop.style.display = 'none';
            }
            
            if (currentStatus.current_server) {
                document.getElementById('currentServer').textContent = currentStatus.current_server.name;
            }
            
            document.getElementById('localPort').textContent = currentStatus.local_port;
            document.getElementById('proxyPort').textContent = currentStatus.local_port;
        }
        
        // 加载服务器列表
        async function loadServers() {
            try {
                const res = await fetch('/api/servers');
                const data = await res.json();
                
                if (data.success) {
                    servers = data.data.servers || [];
                    renderServerList();
                }
            } catch (err) {
                console.error('加载服务器列表失败:', err);
            }
        }
        
        // 渲染服务器列表
        function renderServerList() {
            const list = document.getElementById('serverList');
            
            if (servers.length === 0) {
                list.innerHTML = '<p style="text-align: center; color: #9ca3af;">暂无服务器配置</p>';
                return;
            }
            
            list.innerHTML = servers.map(server => {
                const isActive = currentStatus && currentStatus.current_server && currentStatus.current_server.name === server.name;
                const latencyClass = server.latency < 100 ? 'good' : server.latency < 300 ? 'medium' : 'bad';
                
                return `
                    <div class="server-item ${isActive ? 'active' : ''}">
                        <div class="server-details">
                            <div class="server-name">${server.name} ${isActive ? '●' : ''}</div>
                            <div class="server-meta">
                                ${server.server}:${server.port} | ${server.cipher}
                                ${server.latency ? `<span class="latency ${latencyClass}">${server.latency}ms</span>` : ''}
                            </div>
                        </div>
                        <div class="server-actions">
                            <button class="btn btn-secondary" onclick="testLatency('${server.name}')">测速</button>
                            <button class="btn btn-primary" onclick="switchServer('${server.name}')">连接</button>
                            <button class="btn btn-danger" onclick="removeServer('${server.name}')">删除</button>
                        </div>
                    </div>
                `;
            }).join('');
        }
        
        // 启动代理
        async function startProxy() {
            try {
                const res = await fetch('/api/proxy/start', {
                    method: 'POST',
                    headers: {'Content-Type': 'application/json'}
                });
                const data = await res.json();
                
                if (data.success) {
                    showToast('代理已启动', 'success');
                    loadStatus();
                } else {
                    showToast(data.error, 'error');
                }
            } catch (err) {
                showToast('启动失败: ' + err.message, 'error');
            }
        }
        
        // 停止代理
        async function stopProxy() {
            try {
                const res = await fetch('/api/proxy/stop', {
                    method: 'POST'
                });
                const data = await res.json();
                
                if (data.success) {
                    showToast('代理已停止', 'success');
                    loadStatus();
                } else {
                    showToast(data.error, 'error');
                }
            } catch (err) {
                showToast('停止失败: ' + err.message, 'error');
            }
        }
        
        // 切换服务器
        async function switchServer(name) {
            try {
                const res = await fetch(`/api/proxy/switch/${encodeURIComponent(name)}`, {
                    method: 'POST'
                });
                const data = await res.json();
                
                if (data.success) {
                    showToast(data.message, 'success');
                    loadStatus();
                    loadServers();
                } else {
                    showToast(data.error, 'error');
                }
            } catch (err) {
                showToast('切换失败: ' + err.message, 'error');
            }
        }
        
        // 测速
        async function testLatency(name) {
            try {
                const res = await fetch(`/api/servers/${encodeURIComponent(name)}/test`, {
                    method: 'POST'
                });
                const data = await res.json();
                
                if (data.success) {
                    showToast(`延迟: ${data.data.latency}ms`, 'success');
                    loadServers();
                } else {
                    showToast(data.error, 'error');
                }
            } catch (err) {
                showToast('测速失败: ' + err.message, 'error');
            }
        }
        
        // 删除服务器
        async function removeServer(name) {
            if (!confirm(`确定要删除服务器 "${name}" 吗？`)) {
                return;
            }
            
            try {
                const res = await fetch(`/api/servers/${encodeURIComponent(name)}`, {
                    method: 'DELETE'
                });
                const data = await res.json();
                
                if (data.success) {
                    showToast('服务器已删除', 'success');
                    loadServers();
                } else {
                    showToast(data.error, 'error');
                }
            } catch (err) {
                showToast('删除失败: ' + err.message, 'error');
            }
        }
        
        // 显示添加服务器模态框
        function showAddServerModal() {
            document.getElementById('addServerModal').classList.add('show');
        }
        
        // 关闭模态框
        function closeModal() {
            document.getElementById('addServerModal').classList.remove('show');
            document.getElementById('addServerForm').reset();
        }
        
        // 添加服务器
        async function addServer(event) {
            event.preventDefault();
            
            const form = event.target;
            const formData = new FormData(form);
            const server = {
                name: formData.get('name'),
                type: 'shadowsocks',
                server: formData.get('server'),
                port: parseInt(formData.get('port')),
                password: formData.get('password'),
                cipher: formData.get('cipher')
            };
            
            try {
                const res = await fetch('/api/servers', {
                    method: 'POST',
                    headers: {'Content-Type': 'application/json'},
                    body: JSON.stringify(server)
                });
                const data = await res.json();
                
                if (data.success) {
                    showToast('服务器已添加', 'success');
                    closeModal();
                    loadServers();
                } else {
                    showToast(data.error, 'error');
                }
            } catch (err) {
                showToast('添加失败: ' + err.message, 'error');
            }
        }
        
        // 导入配置
        async function importConfig() {
            const content = document.getElementById('importContent').value.trim();
            
            if (!content) {
                showToast('请输入配置内容', 'error');
                return;
            }
            
            try {
                const res = await fetch('/api/import', {
                    method: 'POST',
                    headers: {'Content-Type': 'application/json'},
                    body: JSON.stringify({ content })
                });
                const data = await res.json();
                
                if (data.success) {
                    showToast(data.message, 'success');
                    document.getElementById('importContent').value = '';
                    loadServers();
                } else {
                    showToast(data.error, 'error');
                }
            } catch (err) {
                showToast('导入失败: ' + err.message, 'error');
            }
        }
        
        // 测试连接
        async function testConnection() {
            showToast('正在测试连接...', 'success');
            // TODO: 实现连接测试
        }
        
        // 显示提示
        function showToast(message, type = 'success') {
            const toast = document.createElement('div');
            toast.className = `toast ${type}`;
            toast.textContent = message;
            document.body.appendChild(toast);
            
            setTimeout(() => {
                toast.remove();
            }, 3000);
        }
        
        // 点击模态框外部关闭
        document.getElementById('addServerModal').addEventListener('click', function(e) {
            if (e.target === this) {
                closeModal();
            }
        });
    </script>
</body>
</html>
ENDHTML

cat > /etc/systemd/system/auto-proxy.service << 'ENDSERVICE'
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
ENDSERVICE

systemctl daemon-reload
systemctl enable auto-proxy
systemctl restart auto-proxy
sleep 3
systemctl status auto-proxy

exit
