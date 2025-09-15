# GoFrame Template For SingleRepo

Quick Start: 
- https://goframe.org/quick


### 生成项目，
gf init com.com.xuqingkai.goframe.test

### sqlite数据库，测试：hac/confog.yaml，正式：manifest/config/confog.yaml
link: "sqlite::123456@file(xqk.db)"

### 加载数据库驱动：main.go
```
_ "github.com/gogf/gf/contrib/drivers/sqlite/v2"
_ "github.com/gogf/gf/contrib/drivers/mysql/v2"
```

### 设计表
create_at,update_at,delete_at字段可以为整数，时间

### 初始化model（根据数据库）
gf gen dao

### 注意
修改对象只需要：internal/dao/xxxx.go，无需要修改internal/dao/internal/xxxx.go


### 创建api，以下代码兼容了RESTFUL和普通post
- api/user/v1/user.go
```
package v1

import (
	"github.com/gogf/gf/v2/frame/g"
    "com.xuqingkai.goframe/internal/model/entity"
)
type DeleteBase struct {
    Id     int64 `v:"required" dc:"user id"`
}
type DeleteReq struct {
    g.Meta `path:"/user/delete/{id}" method:"get,post" tags:"User" summary:"Delete user"`
    DeleteBase
}
type DeleteRes struct{}

type RemoveReq struct {
    g.Meta `path:"/user/{id}" method:"delete" tags:"User" summary:"Delete user"`
    DeleteBase
}
type RemoveRes struct{
    DeleteRes
}



type Status int
const (
    StatusOK       Status = 0 // User is OK.
    StatusDisabled Status = 1 // User is disabled.
)
type UpdateBase struct {
    Id     int64   `v:"required" dc:"user id"`
    LoginName   *string `v:"length:3,10" dc:"user login_name"`
    LoginPassword   *string `v:"length:6,20" dc:"user login_password"`
    Age    *uint   `v:"between:18,200" dc:"user age"`
    Status *Status `v:"in:0,1" dc:"user status"`
}
type UpdateReq struct {
    g.Meta `path:"/user/update/{id}" method:"post" tags:"User" summary:"Update user"`
    UpdateBase
}
type UpdateRes struct{

}
type ModifyReq struct {
    g.Meta `path:"/user/{id}" method:"put" tags:"User" summary:"Update user"`
    UpdateBase
}
type ModifyRes struct{
    UpdateRes
}



type InsertBase struct {
    LoginName   string `v:"required|length:3,10" dc:"user login_name"`
    LoginPassword   string `v:"required|length:6,20" dc:"user login_password"`
    Age    uint   `v:"required|between:18,200" dc:"user age"`
}
type InsertReq struct {
    g.Meta `path:"/user" method:"post" tags:"User" summary:"Create user"`
    InsertBase
}
type InsertRes struct {
    InsertBase
}
type CreateReq struct {
    g.Meta `path:"/user/create" method:"post" tags:"User" summary:"Create user"`
    InsertBase
}
type CreateRes struct {
    InsertRes
}


type ReplaceBase struct {
    LoginName   string `v:"required|length:3,10" dc:"user login_name"`
    LoginPassword   string `v:"required|length:6,20" dc:"user login_password"`
    Age    uint   `v:"required|between:18,200" dc:"user age"`
}
type ReplaceReq struct {
    g.Meta `path:"/user/replace" method:"post" tags:"User" summary:"Create user"`
    ReplaceBase
}
type ReplaceRes struct {
    Id int64 `json:"id" dc:"user id"`
}
type SaveReq struct {
    g.Meta `path:"/user/save" method:"post" tags:"User" summary:"Create user"`
    ReplaceBase
}
type SaveRes struct {
    ReplaceRes
}



type OneBase struct {
    Id     *int64 `dc:"user id"`
    Key     *string `dc:"user key"`
}
type OneReq struct {
    g.Meta `path:"/user/{key}" method:"get" tags:"User" summary:"Get one user"`
    OneBase
}
type OneRes struct {
    User *entity.User `dc:"user"`
    User1 *entity.User1 `dc:"user"`
}
type ReadReq struct {
    g.Meta `path:"/user/read" method:"get" tags:"User" summary:"Get one user"`
    OneBase
}
type ReadRes struct {
    OneRes
}


type MoreBase struct {
    Id    *int   `v:"between:1,200" dc:"user age"`
    Age    *uint   `v:"between:18,200" dc:"user age"`
    Status *Status `v:"in:0,1" dc:"user status"`
}
type MoreReq struct {
    g.Meta `path:"/user" method:"get" tags:"User" summary:"Get users"`
    MoreBase
}
type MoreRes struct {
    List []*entity.User `json:"list" dc:"user list"`
    List1 []*entity.User1 `json:"list1" dc:"user list1"`
}
type QueryReq struct {
    g.Meta `path:"/user/query" method:"get" tags:"User" summary:"Get users"`
    MoreBase
}
type QueryRes struct {
    MoreRes
}

```

### 初始化controller
gf gen ctrl

### 修改上一步生成的文件，业务逻辑
- internal/controller/user/*.go
- 删除代码 `return nil, gerror.NewCode(gcode.CodeNotImplemented)`
- 改为return

### 添加到路由
- internal/cmd/cmd.go
```
s.Group("/", func(group *ghttp.RouterGroup) {
    group.Middleware(ghttp.MiddlewareHandlerResponse)
    group.Bind(
        hello.NewV1(),
        user.NewV1(),
    )
})
```

### 改写响应格式
- internal/cmd/cmd.go
```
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
```
```
s.Group("/", func(group *ghttp.RouterGroup) {
    group.Middleware(ResponseMiddleware)
    group.Bind(
        hello.NewV1(),
        user.NewV1(),
    )
})
```

### 绑定页面模板
- internal/cmd/cmd.go
```
s := g.Server()
s.BindHandler("/template", func(r *ghttp.Request) {
    r.Response.WriteTpl("index.tpl", g.Map{
        "id":   123,
        "name": "john",
    })
})
```

###　整理依赖。go.mod
- go的版本改为1.20，支持win7的最后一个版本
- gf的版本改为2.8.3，支持go的1.20的最后一个版本
- 如有必要，删除最后一个require，即删除其引入的所有依赖
- go mod tidy

### 热启动
gf run 

### 更换项目包名
替换文件夹所有文件的com.xuqingkai.goframe为cn.demo.test