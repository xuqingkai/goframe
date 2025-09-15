// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
)

// Menu is the golang structure of table xqk_menu for DAO operations like Where/Data.
type Menu struct {
	g.Meta    `orm:"table:xqk_menu, do:true"`
	Id        any //
	MenuKey   any //
	ParentKey any //
	Name      any //
	Sortid    any //
	Url       any //
	IsHide    any //
	Remark    any //
	Data      any //
}
