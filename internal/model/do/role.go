// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
)

// Role is the golang structure of table xqk_role for DAO operations like Where/Data.
type Role struct {
	g.Meta         `orm:"table:xqk_role, do:true"`
	Id             any //
	RoleKey        any //
	ParentKey      any //
	Name           any //
	Sortid         any //
	MenuKeys       any //
	Remark         any //
	DisabledStatus any //
}
