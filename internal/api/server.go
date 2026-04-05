package api

import (
	"auto-proxy/internal/config"
	"auto-proxy/internal/ss"
	"fmt"
	"net/http"
	
	"github.com/gin-gonic/gin"
)

// Server API 服务器
type Server struct {
	router    *gin.Engine
	configMgr *config.Manager
	proxyMgr  *ss.ProxyManager
}

// NewServer 创建 API 服务器
func NewServer(configMgr *config.Manager, proxyMgr *ss.ProxyManager) *Server {
	gin.SetMode(gin.ReleaseMode)
	
	s := &Server{
		router:    gin.Default(),
		configMgr: configMgr,
		proxyMgr:  proxyMgr,
	}
	
	s.setupRoutes()
	return s
}

// setupRoutes 设置路由
func (s *Server) setupRoutes() {
	// 静态文件服务
	s.router.Static("/static", "./web/static")
	s.router.LoadHTMLGlob("./web/*.html")
	
	// 首页
	s.router.GET("/", func(c *gin.Context) {
		c.HTML(http.StatusOK, "index.html", nil)
	})
	
	// API 路由
	api := s.router.Group("/api")
	{
		// 配置相关
		api.GET("/config", s.getConfig)
		api.POST("/config", s.updateConfig)
		
		// 服务器管理
		api.GET("/servers", s.listServers)
		api.POST("/servers", s.addServer)
		api.DELETE("/servers/:name", s.removeServer)
		api.GET("/servers/:name", s.getServer)
		api.POST("/servers/:name/test", s.testServer)
		
		// 代理控制
		api.POST("/proxy/start", s.startProxy)
		api.POST("/proxy/stop", s.stopProxy)
		api.GET("/proxy/status", s.getProxyStatus)
		api.POST("/proxy/switch/:name", s.switchServer)
		
		// 配置导入
		api.POST("/import", s.importConfig)
	}
}

// getConfig 获取配置
func (s *Server) getConfig(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    s.configMgr.GetConfig(),
	})
}

// updateConfig 更新配置
func (s *Server) updateConfig(c *gin.Context) {
	var req struct {
		LocalPort int  `json:"local_port"`
		WebUIPort int  `json:"webui_port"`
		AllowLAN  bool `json:"allow_lan"`
	}
	
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"error":   err.Error(),
		})
		return
	}
	
	cfg := s.configMgr.GetConfig()
	if req.LocalPort > 0 {
		cfg.LocalPort = req.LocalPort
	}
	if req.WebUIPort > 0 {
		cfg.WebUIPort = req.WebUIPort
	}
	cfg.AllowLAN = req.AllowLAN
	
	if err := s.configMgr.Save(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"error":   err.Error(),
		})
		return
	}
	
	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "配置已更新",
	})
}

// listServers 列出所有服务器
func (s *Server) listServers(c *gin.Context) {
	servers := s.configMgr.ListServers()
	current := s.configMgr.GetConfig().Current
	
	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data": gin.H{
			"servers": servers,
			"current": current,
		},
	})
}

// addServer 添加服务器
func (s *Server) addServer(c *gin.Context) {
	var server config.ServerConfig
	
	if err := c.ShouldBindJSON(&server); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"error":   err.Error(),
		})
		return
	}
	
	// 验证必填字段
	if server.Server == "" || server.Port == 0 {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"error":   "服务器地址和端口不能为空",
		})
		return
	}
	
	// 设置默认值
	if server.Name == "" {
		server.Name = fmt.Sprintf("%s:%d", server.Server, server.Port)
	}
	if server.Type == "" {
		server.Type = "shadowsocks"
	}
	if server.Method == "" {
		server.Method = "aes-256-gcm"
	}
	
	if err := s.configMgr.AddServer(server); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"error":   err.Error(),
		})
		return
	}
	
	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "服务器已添加",
		"data":    server,
	})
}

// removeServer 删除服务器
func (s *Server) removeServer(c *gin.Context) {
	name := c.Param("name")
	
	if err := s.configMgr.RemoveServer(name); err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"success": false,
			"error":   err.Error(),
		})
		return
	}
	
	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "服务器已删除",
	})
}

// getServer 获取服务器信息
func (s *Server) getServer(c *gin.Context) {
	name := c.Param("name")
	
	server, err := s.configMgr.GetServer(name)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"success": false,
			"error":   err.Error(),
		})
		return
	}
	
	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    server,
	})
}

// testServer 测试服务器延迟
func (s *Server) testServer(c *gin.Context) {
	name := c.Param("name")
	
	latency, err := s.proxyMgr.TestLatency(name)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"error":   err.Error(),
		})
		return
	}
	
	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data": gin.H{
			"latency": latency,
		},
	})
}

// startProxy 启动代理
func (s *Server) startProxy(c *gin.Context) {
	var req struct {
		ServerName string `json:"server_name"`
	}
	c.ShouldBindJSON(&req)
	
	if err := s.proxyMgr.Start(req.ServerName); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"error":   err.Error(),
		})
		return
	}
	
	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "代理已启动",
	})
}

// stopProxy 停止代理
func (s *Server) stopProxy(c *gin.Context) {
	if err := s.proxyMgr.Stop(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"error":   err.Error(),
		})
		return
	}
	
	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "代理已停止",
	})
}

// getProxyStatus 获取代理状态
func (s *Server) getProxyStatus(c *gin.Context) {
	status := s.proxyMgr.GetStatus()
	
	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    status,
	})
}

// switchServer 切换服务器
func (s *Server) switchServer(c *gin.Context) {
	name := c.Param("name")
	
	// 先停止当前代理
	if s.proxyMgr.IsRunning() {
		if err := s.proxyMgr.Stop(); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"success": false,
				"error":   fmt.Sprintf("停止当前代理失败: %v", err),
			})
			return
		}
	}
	
	// 设置新服务器为当前
	if err := s.configMgr.SetCurrent(name); err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"success": false,
			"error":   err.Error(),
		})
		return
	}
	
	// 启动新代理
	if err := s.proxyMgr.Start(name); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"error":   fmt.Sprintf("启动新代理失败: %v", err),
		})
		return
	}
	
	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": fmt.Sprintf("已切换到 %s", name),
	})
}

// importConfig 导入配置
func (s *Server) importConfig(c *gin.Context) {
	var req struct {
		Content string `json:"content" binding:"required"`
	}
	
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"error":   "配置内容不能为空",
		})
		return
	}
	
	servers, err := s.configMgr.Import(req.Content)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"error":   err.Error(),
		})
		return
	}
	
	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": fmt.Sprintf("成功导入 %d 个服务器", len(servers)),
		"data":    servers,
	})
}

// Run 运行 API 服务器
func (s *Server) Run() error {
	cfg := s.configMgr.GetConfig()
	addr := fmt.Sprintf(":%d", cfg.WebUIPort)
	
	fmt.Printf("🚀 Web UI 已启动: http://localhost:%d\n", cfg.WebUIPort)
	return s.router.Run(addr)
}
