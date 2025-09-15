// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

// Log is the golang structure for table log.
type Log struct {
	Id       int    `json:"id"        orm:"id"        description:""` //
	LogType  string `json:"log_type"  orm:"log_type"  description:""` //
	UserKey  string `json:"user_key"  orm:"user_key"  description:""` //
	UserInfo string `json:"user_info" orm:"user_info" description:""` //
	Title    string `json:"title"     orm:"title"     description:""` //
	Summary  string `json:"summary"   orm:"summary"   description:""` //
	Ip       string `json:"ip"        orm:"ip"        description:""` //
	CreateAt int    `json:"create_at" orm:"create_at" description:""` //
	UpdateAt int    `json:"update_at" orm:"update_at" description:""` //
	DeleteAt int    `json:"delete_at" orm:"delete_at" description:""` //
}
