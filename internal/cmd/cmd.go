package cmd

import (
	"context"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/gogf/gf/v2/os/gcmd"
	"github.com/gogf/gf/v2/os/gtime"
	
	"com.xuqingkai.goframe/internal/controller/hello"
	"com.xuqingkai.goframe/internal/controller/user"
)
type Response struct {
    Id int      `json:"id" dc:"消息号"`
    Code string      `json:"code" dc:"消息码"`
    Message string      `json:"message" dc:"消息内容"`
	DateTime string `json:"datetime" dc:"消息时间"`
	IP string  `json:"ip" dc:"客户端IP"`
    Data    interface{} `json:"data"    dc:"执行结果"`
}
func ResponseMiddleware(r *ghttp.Request) {
	r.Middleware.Next()

	var (
		id int
		code string
		msg string
		datatime = gtime.Datetime()
		ip = r.GetRemoteIp()
		res = r.GetHandlerResponse()
		err = r.GetError()
	)
	if err != nil {
		id = 1
		code = "FAIL"
		msg = err.Error()
	} else {
		id = 0
		code = "SUCCESS"
		msg = "请求成功"
	}
	r.Response.WriteJson(Response{
		Id: id,
		Code: code,
		DateTime: datatime,
		IP: ip,
		Message: msg,
		Data:    res,
	})
}
var (
	Main = gcmd.Command{
		Name:  "main",
		Usage: "main",
		Brief: "start http server",
		Func: func(ctx context.Context, parser *gcmd.Parser) (err error) {
			s := g.Server()
			s.BindHandler("/template", func(r *ghttp.Request) {
				r.Response.WriteTpl("index.tpl", g.Map{
					"id":   123,
					"name": "john",
				})
			})
			s.Group("/", func(group *ghttp.RouterGroup) {
				group.Middleware(ResponseMiddleware)
				group.Bind(
					hello.NewV1(),
					user.NewV1(),
				)
			})
			s.Run()
			return nil
		},
	}
)
