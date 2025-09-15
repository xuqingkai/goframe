package entity
import (
	"strings"
	"github.com/gogf/gf/v2/os/gtime"
)

type User1 struct {
    User
	CreateDatetime string `json:"create_datetime"`
	UpdateDatetime string `json:"update_datetime"`
	DeleteDatetime string `json:"delete_datetime"`
    Data UserData `json:"data"`
	Remark []UserData `json:"remark"`
}
type UserData struct {
    Name string `json:"name"`
	Code string `json:"code"`
}
func (u *User1) DataConvert(fields string) {
	if fields == "" || strings.Contains(fields, "idcard_no"){
		if u.IdcardCode == "cn.idcard" {
			if len(u.IdcardNo) == 18 {
				u.IdcardNo = u.IdcardNo[:6] + "********" + u.IdcardNo[14:]
			}
		}else{
			if len(u.IdcardNo) > 0 {
				u.IdcardNo = u.IdcardNo[:1] + "********" + u.IdcardNo[len(u.IdcardNo)-1:]
			}
		}
	}
	if fields == "" || strings.Contains(fields, "login_phone"){
		if !strings.HasPrefix(u.LoginPhone,"+") {
			if strings.HasPrefix(u.LoginPhone,"1") {
				if len(u.LoginPhone) == 11 {
					u.LoginPhone = u.LoginPhone[:3] + "****" + u.LoginPhone[7:]
				}
			}else if strings.HasPrefix(u.LoginPhone,"0") {
				if len(u.LoginPhone) == 11 || len(u.LoginPhone) == 12 {
					u.LoginPhone = u.LoginPhone[:4] + "****" + u.LoginPhone[8:]
				}
			}else{
				if len(u.LoginPhone) == 7 || len(u.LoginPhone) == 8 {
					u.LoginPhone = "****" + u.LoginPhone[4:]
				}
			}
			
		}else if strings.HasPrefix(u.LoginPhone,"+86") {
			if strings.HasPrefix(u.LoginPhone,"+861") {
				if len(u.LoginPhone) == 14 {
					u.LoginPhone = u.LoginPhone[0:6] + "****" + u.LoginPhone[10:]
				}
			}else{
				if len(u.LoginPhone) == 14 || len(u.LoginPhone) == 15 {
					u.LoginPhone = u.LoginPhone[0:7] + "****" + u.LoginPhone[11:]
				}
			}
		}else{
			if len(u.LoginPhone) > 4 {
				u.LoginPhone = u.LoginPhone[:2] + "********" + u.LoginPhone[len(u.LoginPhone)-2:]
			}
		}
	}
    if u.CreateAt > 0 {
        u.CreateDatetime = gtime.New(u.CreateAt).Format("Y-m-d H:i:s")
    }else{
		u.CreateDatetime = ""
	}
	if u.UpdateAt > 0 {
        u.UpdateDatetime = gtime.New(u.UpdateAt).Format("Y-m-d H:i:s")
    }else{
		u.UpdateDatetime = ""
	}
	if u.DeleteAt > 0 {
        u.DeleteDatetime = gtime.New(u.DeleteAt).Format("Y-m-d H:i:s")
    }else{
		u.DeleteDatetime = ""
	}
}
