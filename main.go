package main

import (
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	"auto-proxy/internal/api"
	"auto-proxy/internal/config"
	"auto-proxy/internal/ss"

	"github.com/urfave/cli/v2"
)

func main() {
	app := &cli.App{
		Name:    "auto-proxy",
		Version: "2.0.0",
		Usage:   "轻量级代理管理工具",
		Commands: []*cli.Command{
			{
				Name:  "daemon",
				Usage: "启动 Web UI 服务",
				Action: func(c *cli.Context) error {
					return runDaemon()
				},
			},
			{
				Name:  "start",
				Usage: "快速启动代理",
				Flags: []cli.Flag{
					&cli.StringFlag{
						Name:  "config",
						Usage: "配置字符串 (host:port:password:method)",
					},
					&cli.StringFlag{
						Name:  "server",
						Usage: "服务器名称",
					},
				},
				Action: func(c *cli.Context) error {
					return quickStart(c)
				},
			},
			{
				Name:  "stop",
				Usage: "停止代理",
				Action: func(c *cli.Context) error {
					return stopProxy()
				},
			},
			{
				Name:  "status",
				Usage: "查看状态",
				Action: func(c *cli.Context) error {
					return showStatus()
				},
			},
		},
	}

	if err := app.Run(os.Args); err != nil {
		log.Fatal(err)
	}
}

// runDaemon 运行 Web UI 服务
func runDaemon() error {
	// 初始化配置管理器
	configMgr, err := config.NewManager()
	if err != nil {
		return fmt.Errorf("初始化配置管理器失败: %v", err)
	}

	// 初始化代理管理器
	proxyMgr := ss.NewProxyManager(configMgr)

	// 初始化 API 服务器
	apiServer := api.NewServer(configMgr, proxyMgr)

	// 处理退出信号
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)

	go func() {
		<-sigChan
		fmt.Println("\n正在关闭...")
		if proxyMgr.IsRunning() {
			proxyMgr.Stop()
		}
		os.Exit(0)
	}()

	// 启动 API 服务器
	return apiServer.Run()
}

// quickStart 快速启动
func quickStart(c *cli.Context) error {
	configMgr, err := config.NewManager()
	if err != nil {
		return err
	}

	proxyMgr := ss.NewProxyManager(configMgr)

	// 检查是否提供配置字符串
	configStr := c.String("config")
	if configStr != "" {
		// 解析并添加服务器
		servers, err := config.ParseConfig(configStr)
		if err != nil {
			return fmt.Errorf("解析配置失败: %v", err)
		}

		server := servers[0]
		if err := configMgr.AddServer(server); err != nil {
			return err
		}

		fmt.Printf("✓ 服务器已添加: %s\n", server.Name)
		return proxyMgr.Start(server.Name)
	}

	// 使用指定服务器或当前服务器
	serverName := c.String("server")
	return proxyMgr.Start(serverName)
}

// stopProxy 停止代理
func stopProxy() error {
	configMgr, err := config.NewManager()
	if err != nil {
		return err
	}

	proxyMgr := ss.NewProxyManager(configMgr)
	return proxyMgr.Stop()
}

// showStatus 显示状态
func showStatus() error {
	configMgr, err := config.NewManager()
	if err != nil {
		return err
	}

	proxyMgr := ss.NewProxyManager(configMgr)
	status := proxyMgr.GetStatus()

	fmt.Println("=== Auto Proxy 状态 ===")
	fmt.Printf("运行状态: %v\n", status["running"])
	fmt.Printf("本地端口: %v\n", status["local_port"])

	if server, ok := status["current_server"]; ok {
		fmt.Printf("当前服务器: %v\n", server)
	}

	return nil
}
