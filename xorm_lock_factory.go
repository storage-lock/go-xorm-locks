package xorm_locks

import (
	"context"
	"database/sql"
	"fmt"
	sqldb_storage "github.com/storage-lock/go-sqldb-storage"
	"github.com/storage-lock/go-storage"
	storage_lock_factory "github.com/storage-lock/go-storage-lock-factory"
	"xorm.io/xorm"
)

type XormLockFactory struct {
	engine *xorm.Engine
	*storage_lock_factory.StorageLockFactory[*sql.DB]
}

func NewXormLockFactory(engine *xorm.Engine) (*XormLockFactory, error) {
	return NewXormLockFactoryWithOptions(context.Background(), engine, nil)
}

// NewXormLockFactoryWithOptions 与 NewXormLockFactory 相同，额外透传底层 Storage
// 的可选参数。
//
// T4 底座审查：本包装结构体只有 *xorm.Engine，没有地方放 TimeProvider，于是经由
// sqldb_storage 建出来的 Storage 只能用数据库服务端时钟。需要换 NTP
// （多机/容器时钟漂移）或想统一时间口径时用本入口。
// storageOptions 可为 nil（等价于 NewXormLockFactory）。
func NewXormLockFactoryWithOptions(ctx context.Context, engine *xorm.Engine, storageOptions *sqldb_storage.SqlDbStorageOptions) (*XormLockFactory, error) {
	if engine == nil {
		return nil, fmt.Errorf("engine can not nil")
	}

	connectionManager := NewXormConnectionManager(engine)

	s, err := CreateStorageForXormWithOptions(ctx, engine, connectionManager, storageOptions)
	if err != nil {
		return nil, err
	}

	factory := storage_lock_factory.NewStorageLockFactory[*sql.DB](s, connectionManager)

	return &XormLockFactory{
		engine:             engine,
		StorageLockFactory: factory,
	}, nil
}

// CreateStorageForXorm 尝试从xorm创建Storage
func CreateStorageForXorm(engine *xorm.Engine, connectionManager storage.ConnectionManager[*sql.DB]) (storage.Storage, error) {
	return CreateStorageForXormWithOptions(context.Background(), engine, connectionManager, nil)
}

// CreateStorageForXormWithOptions 同 CreateStorageForXorm，可透传 Storage 可选参数。
func CreateStorageForXormWithOptions(ctx context.Context, engine *xorm.Engine, connectionManager storage.ConnectionManager[*sql.DB], storageOptions *sqldb_storage.SqlDbStorageOptions) (storage.Storage, error) {
	// 导出入口：调用方可能直接传 nil（本函数会用 db.Name()/db.DB 等字段，nil 时 panic）
	if engine == nil {
		return nil, fmt.Errorf("engine can not nil")
	}

	// 先尝试根据驱动名称创建
	s, err := sqldb_storage.NewStorageByDriverNameWithOptions(ctx, engine.DriverName(), connectionManager, storageOptions)
	if s != nil && err == nil {
		return s, nil
	}

	// 再然后根据识别出来的名称创建
	return sqldb_storage.NewStorageBySqlDbWithOptions(ctx, engine.DB().DB, connectionManager, storageOptions)
}
