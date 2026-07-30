package main

import (
	"flag"
	"fmt"
	"net/http"
	"os"

	"shorturl_service/api/internal/config"
	"shorturl_service/api/internal/handler"
	"shorturl_service/api/internal/svc"

	"github.com/zeromicro/go-zero/core/conf"
	"github.com/zeromicro/go-zero/rest"
)

var configFile = flag.String("f", "etc/shorturl-api.yaml", "the config file")

func main() {
	flag.Parse()
	// 解析加载配置
	var c config.Config
	conf.MustLoad(*configFile, &c)
	fmt.Printf("%#v\n", c)

	server := rest.MustNewServer(c.RestConf)
	defer server.Stop()
	server.Use(func(next http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Access-Control-Allow-Origin", "*")
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
			if r.Method == http.MethodOptions {
				w.WriteHeader(http.StatusNoContent)
				return
			}
			next(w, r)
		}
	})
	// 项目用到的路由
	ctx := svc.NewServiceContext(c)
	handler.RegisterHandlers(server, ctx)
	// 首页：返回前端页面（兼容从项目根目录或 api 目录启动）
	server.AddRoutes([]rest.Route{
		{
			Method:  http.MethodGet,
			Path:    "/",
			Handler: func(w http.ResponseWriter, r *http.Request) {
				candidates := []string{
					"api/frontend/index.html",
					"frontend/index.html",
				}
				for _, p := range candidates {
					if _, err := os.Stat(p); err == nil {
						http.ServeFile(w, r, p)
						return
					}
				}
				http.NotFound(w, r)
			},
		},
	})

	fmt.Printf("Starting server at %s:%d...\n", c.Host, c.Port)
	server.Start()
}
