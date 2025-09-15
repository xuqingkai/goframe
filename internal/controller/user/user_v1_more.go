package user

import (
	"context"

	"com.xuqingkai.goframe/api/user/v1"
    "com.xuqingkai.goframe/internal/dao"
    "com.xuqingkai.goframe/internal/model/do"
)

func (c *ControllerV1) More(ctx context.Context, req *v1.MoreReq) (res *v1.MoreRes, err error) {
	res = &v1.MoreRes{}
    err = dao.User.Ctx(ctx).Where(do.User{
        Age:    req.Age,
        Status: req.Status,
    }).Scan(&res.List)
    return
}
