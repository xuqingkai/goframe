package user

import (
	"context"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"

	"com.xuqingkai.goframe/api/user/v1"
)

func (c *ControllerV1) Modify(ctx context.Context, req *v1.ModifyReq) (res *v1.ModifyRes, err error) {
	return nil, gerror.NewCode(gcode.CodeNotImplemented)
}
