// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

// Role is the golang structure for table role.
type Role struct {
	Id             int    `json:"id"              orm:"id"              description:""` //
	RoleKey        string `json:"role_key"        orm:"role_key"        description:""` //
	ParentKey      string `json:"parent_key"      orm:"parent_key"      description:""` //
	Name           string `json:"name"            orm:"name"            description:""` //
	Sortid         int    `json:"sortid"          orm:"sortid"          description:""` //
	MenuKeys       string `json:"menu_keys"       orm:"menu_keys"       description:""` //
	Remark         string `json:"remark"          orm:"remark"          description:""` //
	DisabledStatus int    `json:"disabled_status" orm:"disabled_status" description:""` //
}
