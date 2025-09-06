package main

import (
	"filestore/db/mysql"
	"filestore/db/redis"
	"filestore/handler"
	"filestore/middleware"
	"filestore/utils"
	"fmt"
	"net/http"
)

var MiddlewareCnf middleware.Middleware

func GetURLRouter() map[string]http.HandlerFunc {
	return map[string]http.HandlerFunc{
		"/":                     handler.HtmlHandler.GetIndex,
		"/register":             handler.HtmlHandler.GetRegister,
		"/login":                handler.HtmlHandler.GetLogin,
		"/upload":               handler.HtmlHandler.GetUpload,
		"/api/file/upload":      MiddlewareCnf.Wrap(http.MethodPost, handler.FileHandler.Upload),
		"/api/file/fast_upload": MiddlewareCnf.Wrap(http.MethodPost, handler.FileHandler.FastUpload),
		"/api/file/list":        MiddlewareCnf.Wrap(http.MethodPost, handler.FileHandler.ListMeta),
		"/api/file/download":    MiddlewareCnf.Wrap(http.MethodGet, handler.FileHandler.Download),
		"/api/file/rename":      MiddlewareCnf.Wrap(http.MethodPost, handler.FileHandler.Rename),
		"/api/file/delete":      MiddlewareCnf.Wrap(http.MethodPost, handler.FileHandler.Delete),
		"/api/user/info":        MiddlewareCnf.Wrap(http.MethodGet, handler.UserHandler.Info),
		"/api/user/login":       handler.UserHandler.Login,
		"/api/user/register":    handler.UserHandler.Register,
	}
}

func registerHandlers(r map[string]http.HandlerFunc) *http.ServeMux {
	mux := http.NewServeMux()
	for k, v := range r {
		mux.HandleFunc(k, v)
	}

	// 添加静态资源服务
	mux.Handle("/assets/", http.StripPrefix("/assets/", http.FileServer(http.Dir("./static/assets/"))))

	return mux
}

func main() {
	defer mysql.CloseDB()
	defer redis.CloseDB()
	MiddlewareCnf.Use(middleware.AuthJWT)
	URLRouter := GetURLRouter()
	mux := registerHandlers(URLRouter)
	fmt.Println("listen and serve on 8080")
	err := http.ListenAndServe(":8080", mux)
	utils.PanicErr(err)
}
