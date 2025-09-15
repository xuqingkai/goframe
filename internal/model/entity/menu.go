// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

// Menu is the golang structure for table menu.
type Menu struct {
	Id        int    `json:"id"         orm:"id"         description:""` //
	MenuKey   string `json:"menu_key"   orm:"menu_key"   description:""` //
	ParentKey string `json:"parent_key" orm:"parent_key" description:""` //
	Name      string `json:"name"       orm:"name"       description:""` //
	Sortid    int    `json:"sortid"     orm:"sortid"     description:""` //
	Url       string `json:"url"        orm:"url"        description:""` //
	IsHide    int    `json:"is_hide"    orm:"is_hide"    description:""` //
	Remark    string `json:"remark"     orm:"remark"     description:""` //
	Data      string `json:"data"       orm:"data"       description:""` //
}
