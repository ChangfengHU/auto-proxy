package ss

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"
	
	"auto-proxy/internal/config"
	socks5server "github.com/armon/go-socks5"
	"golang.org/x/net/proxy"
)

// ProxyManager Shadowsocks 代理管理器
type ProxyManager struct {
	configMgr *config.Manager
	cmd       *exec.Cmd
	cancel    context.CancelFunc
	listener  net.Listener
	proxyInfo *ProxyInfo
	lastCheck time.Time
	lastError string
}

type ProxyInfo struct {
	IP      string
	City    string
	Country string
}

// NewProxyManager 创建代理管理器
func NewProxyManager(configMgr *config.Manager) *ProxyManager {
	return &ProxyManager{
		configMgr: configMgr,
	}
}

// Start 启动代理
func (pm *ProxyManager) Start(serverName string) error {
	// 检查是否已在运行
	if pm.IsRunning() {
		return fmt.Errorf("代理已在运行")
	}
	
	// 获取服务器配置
	var server *config.ServerConfig
	var err error
	
	if serverName != "" {
		server, err = pm.configMgr.GetServer(serverName)
	} else {
		server, err = pm.configMgr.GetCurrentServer()
	}
	
	if err != nil {
		return fmt.Errorf("获取服务器配置失败: %v", err)
	}

	if err := config.ValidateServer(*server); err != nil {
		return err
	}
	
	switch server.Type {
	case "shadowsocks":
		return pm.startShadowsocks(server)
	case "socks5":
		return pm.startSocks5Relay(server)
	default:
		return fmt.Errorf("暂不支持 %s 协议", server.Type)
	}
}

// startShadowsocks 启动 Shadowsocks 客户端
func (pm *ProxyManager) startShadowsocks(server *config.ServerConfig) error {
	cfg := pm.configMgr.GetConfig()

	bindHost := "127.0.0.1"
	if cfg.AllowLAN {
		bindHost = "0.0.0.0"
	}

	localAddr := fmt.Sprintf("%s:%d", bindHost, cfg.LocalPort)
	testAddr := fmt.Sprintf("127.0.0.1:%d", cfg.LocalPort)
	remoteAddr := fmt.Sprintf("%s:%d", server.Server, server.Port)
	
	log.Printf("启动 Shadowsocks 代理: %s -> %s (方法: %s)", localAddr, remoteAddr, server.Method)
	
	// 创建 context
	ctx, cancel := context.WithCancel(context.Background())
	pm.cancel = cancel
	
	// 使用 shadowsocks-rust 的正确参数格式
	cmd := exec.CommandContext(ctx, "ss-local",
		"--server-addr", remoteAddr,
		"--password", server.Password,
		"--encrypt-method", server.Method,
		"--local-addr", localAddr,
	)
	
	pm.cmd = cmd
	
	// 设置输出
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	
	log.Printf("执行命令: ss-local --server-addr %s --encrypt-method %s --local-addr %s", remoteAddr, server.Method, localAddr)
	
	// 启动命令
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("启动失败: %v", err)
	}
	
	// 等待端口可用
	time.Sleep(2 * time.Second)
	if err := pm.testConnection(testAddr); err != nil {
		pm.Stop()
		return fmt.Errorf("代理启动失败: %v", err)
	}

	info, err := pm.fetchProxyInfo()
	if err != nil {
		pm.Stop()
		return fmt.Errorf("代理出口检测失败: %v", err)
	}
	
	// 更新状态
	pm.configMgr.SetProxyStatus("running", cfg.LocalPort)
	pm.configMgr.SetCurrent(server.Name)
	pm.proxyInfo = info
	pm.lastCheck = time.Now()
	pm.lastError = ""
	
	log.Printf("✓ Shadowsocks 代理已启动: %s, 出口: %s %s %s", localAddr, info.IP, info.Country, info.City)
	
	// 在后台监控进程
	go func() {
		cmd.Wait()
		if ctx.Err() == nil {
			log.Println("代理进程意外退出")
			pm.configMgr.SetProxyStatus("stopped", 0)
		}
	}()
	
	return nil
}

func (pm *ProxyManager) startSocks5Relay(server *config.ServerConfig) error {
	cfg := pm.configMgr.GetConfig()

	bindHost := "127.0.0.1"
	if cfg.AllowLAN {
		bindHost = "0.0.0.0"
	}

	localAddr := fmt.Sprintf("%s:%d", bindHost, cfg.LocalPort)
	testAddr := fmt.Sprintf("127.0.0.1:%d", cfg.LocalPort)
	remoteAddr := fmt.Sprintf("%s:%d", server.Server, server.Port)

	log.Printf("启动 SOCKS5 中转代理: %s -> %s (用户: %s)", localAddr, remoteAddr, server.Username)

	upstreamDialer, err := proxy.SOCKS5("tcp", remoteAddr, &proxy.Auth{
		User:     server.Username,
		Password: server.Password,
	}, proxy.Direct)
	if err != nil {
		return fmt.Errorf("创建上游 SOCKS5 拨号器失败: %v", err)
	}

	srv, err := socks5server.New(&socks5server.Config{
		Dial: func(ctx context.Context, network, addr string) (net.Conn, error) {
			return upstreamDialer.Dial(network, addr)
		},
	})
	if err != nil {
		return fmt.Errorf("创建本地 SOCKS5 服务失败: %v", err)
	}

	listener, err := net.Listen("tcp", localAddr)
	if err != nil {
		return fmt.Errorf("监听本地端口失败: %v", err)
	}

	pm.listener = listener

	go func() {
		if err := srv.Serve(listener); err != nil && !strings.Contains(err.Error(), "use of closed network connection") {
			log.Printf("SOCKS5 中转服务退出: %v", err)
			pm.configMgr.SetProxyStatus("stopped", 0)
		}
	}()

	time.Sleep(300 * time.Millisecond)
	if err := pm.testConnection(testAddr); err != nil {
		pm.Stop()
		return fmt.Errorf("代理启动失败: %v", err)
	}

	info, err := pm.fetchProxyInfo()
	if err != nil {
		pm.Stop()
		return fmt.Errorf("代理出口检测失败: %v", err)
	}

	pm.configMgr.SetProxyStatus("running", cfg.LocalPort)
	pm.configMgr.SetCurrent(server.Name)
	pm.proxyInfo = info
	pm.lastCheck = time.Now()
	pm.lastError = ""

	log.Printf("✓ SOCKS5 中转代理已启动: %s, 出口: %s %s %s", localAddr, info.IP, info.Country, info.City)
	return nil
}

func (pm *ProxyManager) fetchProxyInfo() (*ProxyInfo, error) {
	client, err := pm.newProxyHTTPClient()
	if err != nil {
		return nil, err
	}

	type ipWhoResponse struct {
		Success bool   `json:"success"`
		IP      string `json:"ip"`
		City    string `json:"city"`
		Country string `json:"country"`
		Message string `json:"message"`
	}

	resp, err := client.Get("https://ipwho.is/")
	if err == nil {
		defer resp.Body.Close()
		body, readErr := io.ReadAll(resp.Body)
		if readErr == nil {
			var data ipWhoResponse
			if jsonErr := json.Unmarshal(body, &data); jsonErr == nil && data.IP != "" {
				if data.Success || data.Message == "" {
					return &ProxyInfo{
						IP:      strings.TrimSpace(data.IP),
						City:    strings.TrimSpace(data.City),
						Country: strings.TrimSpace(data.Country),
					}, nil
				}
			}
		}
	}

	type ipInfoResponse struct {
		IP      string `json:"ip"`
		City    string `json:"city"`
		Country string `json:"country"`
	}

	resp, err = client.Get("https://ipinfo.io/json")
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	var data ipInfoResponse
	if err := json.Unmarshal(body, &data); err != nil {
		return nil, err
	}
	if data.IP == "" {
		return nil, fmt.Errorf("未获取到出口 IP")
	}

	return &ProxyInfo{
		IP:      strings.TrimSpace(data.IP),
		City:    strings.TrimSpace(data.City),
		Country: strings.TrimSpace(data.Country),
	}, nil
}

func (pm *ProxyManager) newProxyHTTPClient() (*http.Client, error) {
	localAddr := fmt.Sprintf("127.0.0.1:%d", pm.configMgr.GetConfig().LocalPort)
	dialer, err := proxy.SOCKS5("tcp", localAddr, nil, proxy.Direct)
	if err != nil {
		return nil, fmt.Errorf("创建本地代理客户端失败: %v", err)
	}

	transport := &http.Transport{
		DialContext: func(ctx context.Context, network, addr string) (net.Conn, error) {
			return dialer.Dial(network, addr)
		},
	}

	return &http.Client{
		Transport: transport,
		Timeout:   8 * time.Second,
	}, nil
}

// testConnection 测试连接
func (pm *ProxyManager) testConnection(localAddr string) error {
	conn, err := net.DialTimeout("tcp", localAddr, 2*time.Second)
	if err != nil {
		return err
	}
	conn.Close()
	return nil
}

// Stop 停止代理
func (pm *ProxyManager) Stop() error {
	if !pm.IsRunning() {
		return fmt.Errorf("代理未运行")
	}
	
	// 取消 context
	if pm.cancel != nil {
		pm.cancel()
		pm.cancel = nil
	}
	
	// 停止命令
	if pm.cmd != nil && pm.cmd.Process != nil {
		pm.cmd.Process.Signal(syscall.SIGTERM)
		pm.cmd = nil
	}

	if pm.listener != nil {
		pm.listener.Close()
		pm.listener = nil
	}

	pm.proxyInfo = nil
	pm.lastCheck = time.Time{}
	pm.lastError = ""
	
	// 更新状态
	pm.configMgr.SetProxyStatus("stopped", 0)
	
	log.Println("✓ 代理已停止")
	return nil
}

// IsRunning 检查代理是否运行
func (pm *ProxyManager) IsRunning() bool {
	cfg := pm.configMgr.GetConfig()
	
	if cfg.ProxyStatus == "stopped" {
		return false
	}
	
	// 检查端口是否在监听
	localAddr := fmt.Sprintf("127.0.0.1:%d", cfg.LocalPort)
	conn, err := net.DialTimeout("tcp", localAddr, 500*time.Millisecond)
	if err != nil {
		// 端口不可用，更新状态
		pm.configMgr.SetProxyStatus("stopped", 0)
		return false
	}
	conn.Close()
	
	return true
}

// GetStatus 获取代理状态
func (pm *ProxyManager) GetStatus() map[string]interface{} {
	cfg := pm.configMgr.GetConfig()
	
	status := map[string]interface{}{
		"running":    pm.IsRunning(),
		"local_port": cfg.LocalPort,
		"status":     cfg.ProxyStatus,
	}
	
	if cfg.Current != "" {
		if server, err := pm.configMgr.GetCurrentServer(); err == nil {
			status["current_server"] = server
		}
	}
	
	// 获取本机 IP
	if localIP := pm.GetLocalIP(); localIP != "" {
		status["local_ip"] = localIP
	}
	
	// 如果代理正在运行，获取代理后的 IP
	if pm.IsRunning() {
		if info, err := pm.GetProxyInfo(); err == nil {
			status["proxy_ip"] = info.IP
			status["proxy_city"] = info.City
			status["proxy_country"] = info.Country
		} else if err != nil {
			status["proxy_error"] = err.Error()
		}
	}
	
	return status
}

// GetLocalIP 获取本机 IP
func (pm *ProxyManager) GetLocalIP() string {
	resp, err := http.Get("https://api.ipify.org?format=text")
	if err != nil {
		return ""
	}
	defer resp.Body.Close()
	
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return ""
	}
	
	return strings.TrimSpace(string(body))
}

func (pm *ProxyManager) GetProxyInfo() (*ProxyInfo, error) {
	if pm.proxyInfo != nil && time.Since(pm.lastCheck) < 30*time.Second {
		return pm.proxyInfo, nil
	}

	info, err := pm.fetchProxyInfo()
	if err != nil {
		pm.lastError = err.Error()
		return nil, err
	}

	pm.proxyInfo = info
	pm.lastCheck = time.Now()
	pm.lastError = ""
	return info, nil
}

// TestLatency 测试服务器延迟
func (pm *ProxyManager) TestLatency(serverName string) (int, error) {
	server, err := pm.configMgr.GetServer(serverName)
	if err != nil {
		return 0, err
	}
	
	addr := fmt.Sprintf("%s:%d", server.Server, server.Port)
	start := time.Now()
	
	conn, err := net.DialTimeout("tcp", addr, 5*time.Second)
	if err != nil {
		return 0, err
	}
	defer conn.Close()
	
	latency := time.Since(start).Milliseconds()
	
	// 更新配置中的延迟
	pm.configMgr.UpdateServerLatency(serverName, int64(latency))
	
	return int(latency), nil
}

// ConfigDir 获取配置目录
func ConfigDir() string {
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".auto-proxy")
}
