package user

import (
	"context"

	"com.xuqingkai.goframe/api/user/v1"
    "com.xuqingkai.goframe/internal/dao"
    "com.xuqingkai.goframe/internal/model/do"
	"com.xuqingkai.goframe/internal/model/entity"
)

func (c *ControllerV1) Query(ctx context.Context, req *v1.QueryReq) (res *v1.QueryRes, err error) {
	res = &v1.QueryRes{}
	res.List1 = make([]*entity.User1, 0)//防止list为null，保证为[]
    err = dao.User.Ctx(ctx).Where(do.User{
		Id: req.Id,
    }).FieldsEx("login_password, salt").Scan(&res.List1)
	for _, user := range res.List1 {
        user.DataConvert("")
    }
    return
}
