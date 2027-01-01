package xorm_locks

import (
	"context"
	"fmt"
	"database/sql"
	"github.com/storage-lock/go-storage"
	"xorm.io/xorm"
)

// XormConnectionManager 用来复用xorm（https://github.com/go-xorm/xorm）的数据库连接
//
// 单测见 xorm_coverage_test.go（构造函数/Take/Return/Shutdown 与端到端加解锁）。
type XormConnectionManager struct {
	engine *xorm.Engine
}

var _ storage.ConnectionManager[*sql.DB] = &XormConnectionManager{}

func NewXormConnectionManager(engine *xorm.Engine) *XormConnectionManager {
	return &XormConnectionManager{
		engine: engine,
	}
}

func (x *XormConnectionManager) Name() string {
	return "xorm-connection-manager"
}

func (x *XormConnectionManager) Take(ctx context.Context) (*sql.DB, error) {
	// nil 守卫：engine.DB() 在 nil 接收者 / 空 core 上会 panic；报错比打挂进程好排障。
	if x.engine == nil {
		return nil, fmt.Errorf("xorm connection manager: xorm.Engine is nil")
	}
	return x.engine.DB().DB, nil
}

func (x *XormConnectionManager) Return(ctx context.Context, db *sql.DB) error {
	return nil
}

func (x *XormConnectionManager) Shutdown(ctx context.Context) error {
	return nil
}
