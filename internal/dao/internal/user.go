// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// UserDao is the data access object for the table xqk_user.
type UserDao struct {
	table    string             // table is the underlying table name of the DAO.
	group    string             // group is the database configuration group name of the current DAO.
	columns  UserColumns        // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler // handlers for customized model modification.
}

// UserColumns defines and stores column names for the table xqk_user.
type UserColumns struct {
	Id            string //
	UserKey       string //
	LoginNo       string //
	LoginName     string //
	LoginPassword string //
	Salt          string //
	LoginEmail    string //
	LoginPhone    string //
	RealName      string //
	Gender        string //
	Age           string //
	IdcardCode    string //
	IdcardNo      string //
	IdcardPhoto   string //
	Status        string //
	CreateAt      string //
	UpdateAt      string //
	DeleteAt      string //
	Data          string //
	Remark        string //
}

// userColumns holds the columns for the table xqk_user.
var userColumns = UserColumns{
	Id:            "id",
	UserKey:       "user_key",
	LoginNo:       "login_no",
	LoginName:     "login_name",
	LoginPassword: "login_password",
	Salt:          "salt",
	LoginEmail:    "login_email",
	LoginPhone:    "login_phone",
	RealName:      "real_name",
	Gender:        "gender",
	Age:           "age",
	IdcardCode:    "idcard_code",
	IdcardNo:      "idcard_no",
	IdcardPhoto:   "idcard_photo",
	Status:        "status",
	CreateAt:      "create_at",
	UpdateAt:      "update_at",
	DeleteAt:      "delete_at",
	Data:          "data",
	Remark:        "remark",
}

// NewUserDao creates and returns a new DAO object for table data access.
func NewUserDao(handlers ...gdb.ModelHandler) *UserDao {
	return &UserDao{
		group:    "default",
		table:    "xqk_user",
		columns:  userColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *UserDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *UserDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *UserDao) Columns() UserColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *UserDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *UserDao) Ctx(ctx context.Context) *gdb.Model {
	model := dao.DB().Model(dao.table)
	for _, handler := range dao.handlers {
		model = handler(model)
	}
	return model.Safe().Ctx(ctx)
}

// Transaction wraps the transaction logic using function f.
// It rolls back the transaction and returns the error if function f returns a non-nil error.
// It commits the transaction and returns nil if function f returns nil.
//
// Note: Do not commit or roll back the transaction in function f,
// as it is automatically handled by this function.
func (dao *UserDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
