// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// LogDao is the data access object for the table xqk_log.
type LogDao struct {
	table    string             // table is the underlying table name of the DAO.
	group    string             // group is the database configuration group name of the current DAO.
	columns  LogColumns         // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler // handlers for customized model modification.
}

// LogColumns defines and stores column names for the table xqk_log.
type LogColumns struct {
	Id       string //
	LogType  string //
	UserKey  string //
	UserInfo string //
	Title    string //
	Summary  string //
	Ip       string //
	CreateAt string //
	UpdateAt string //
	DeleteAt string //
}

// logColumns holds the columns for the table xqk_log.
var logColumns = LogColumns{
	Id:       "id",
	LogType:  "log_type",
	UserKey:  "user_key",
	UserInfo: "user_info",
	Title:    "title",
	Summary:  "summary",
	Ip:       "ip",
	CreateAt: "create_at",
	UpdateAt: "update_at",
	DeleteAt: "delete_at",
}

// NewLogDao creates and returns a new DAO object for table data access.
func NewLogDao(handlers ...gdb.ModelHandler) *LogDao {
	return &LogDao{
		group:    "default",
		table:    "xqk_log",
		columns:  logColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *LogDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *LogDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *LogDao) Columns() LogColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *LogDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *LogDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *LogDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
