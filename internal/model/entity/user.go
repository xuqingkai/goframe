// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

// User is the golang structure for table user.
type User struct {
	Id            int    `json:"id"             orm:"id"             description:""` //
	UserKey       string `json:"user_key"       orm:"user_key"       description:""` //
	LoginNo       int    `json:"login_no"       orm:"login_no"       description:""` //
	LoginName     string `json:"login_name"     orm:"login_name"     description:""` //
	LoginPassword string `json:"login_password" orm:"login_password" description:""` //
	Salt          string `json:"salt"           orm:"salt"           description:""` //
	LoginEmail    string `json:"login_email"    orm:"login_email"    description:""` //
	LoginPhone    string `json:"login_phone"    orm:"login_phone"    description:""` //
	RealName      string `json:"real_name"      orm:"real_name"      description:""` //
	Gender        string `json:"gender"         orm:"gender"         description:""` //
	Age           string `json:"age"            orm:"age"            description:""` //
	IdcardCode    string `json:"idcard_code"    orm:"idcard_code"    description:""` //
	IdcardNo      string `json:"idcard_no"      orm:"idcard_no"      description:""` //
	IdcardPhoto   string `json:"idcard_photo"   orm:"idcard_photo"   description:""` //
	Status        int    `json:"status"         orm:"status"         description:""` //
	CreateAt      int    `json:"create_at"      orm:"create_at"      description:""` //
	UpdateAt      int    `json:"update_at"      orm:"update_at"      description:""` //
	DeleteAt      int    `json:"delete_at"      orm:"delete_at"      description:""` //
	Data          string `json:"data"           orm:"data"           description:""` //
	Remark        string `json:"remark"         orm:"remark"         description:""` //
}
