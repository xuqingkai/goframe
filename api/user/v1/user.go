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
