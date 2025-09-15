package user

import (
	"context"

	"com.xuqingkai.goframe/api/user/v1"
	"com.xuqingkai.goframe/internal/dao"
    "com.xuqingkai.goframe/internal/model/do"
)

func (c *ControllerV1) Read(ctx context.Context, req *v1.ReadReq) (res *v1.ReadRes, err error) {
	res = &v1.ReadRes{}
    err = dao.User.Ctx(ctx).Where(do.User{
		Id: req.Id,
		UserKey: req.Key,
    }).FieldsEx("login_password, salt").Scan(&res.User1)
	if res.User1 != nil{
		res.User1.DataConvert("")
	}else{
		res = nil
	}
	
    return
}
