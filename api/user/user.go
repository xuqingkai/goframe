// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package user

import (
	"context"

	"com.xuqingkai.goframe/api/user/v1"
)

type IUserV1 interface {
	Delete(ctx context.Context, req *v1.DeleteReq) (res *v1.DeleteRes, err error)
	Remove(ctx context.Context, req *v1.RemoveReq) (res *v1.RemoveRes, err error)
	Update(ctx context.Context, req *v1.UpdateReq) (res *v1.UpdateRes, err error)
	Modify(ctx context.Context, req *v1.ModifyReq) (res *v1.ModifyRes, err error)
	Insert(ctx context.Context, req *v1.InsertReq) (res *v1.InsertRes, err error)
	Create(ctx context.Context, req *v1.CreateReq) (res *v1.CreateRes, err error)
	Replace(ctx context.Context, req *v1.ReplaceReq) (res *v1.ReplaceRes, err error)
	Save(ctx context.Context, req *v1.SaveReq) (res *v1.SaveRes, err error)
	One(ctx context.Context, req *v1.OneReq) (res *v1.OneRes, err error)
	Read(ctx context.Context, req *v1.ReadReq) (res *v1.ReadRes, err error)
	More(ctx context.Context, req *v1.MoreReq) (res *v1.MoreRes, err error)
	Query(ctx context.Context, req *v1.QueryReq) (res *v1.QueryRes, err error)
}
