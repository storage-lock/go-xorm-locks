package xorm_locks

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// 连接管理器语义：Take 交出 xorm 引擎共享的池句柄；Return/Shutdown 是 no-op，
// 池的生命周期归应用（详见 xorm_connection_manager.go 注释）。
func TestXormConnectionManager_SharePoolContract(t *testing.T) {
	engine := testXormEngine(t)
	cm := NewXormConnectionManager(engine)
	ctx := context.Background()

	first, err := cm.Take(ctx)
	require.NoError(t, err)
	require.NotNil(t, first)
	second, err := cm.Take(ctx)
	require.NoError(t, err)
	assert.Same(t, first, second, "Take 必须返回同一个共享池句柄")

	require.NoError(t, cm.Return(ctx, first))
	require.NoError(t, first.PingContext(ctx))

	require.NoError(t, cm.Shutdown(ctx))
	require.NoError(t, first.PingContext(ctx), "Shutdown 后池仍归应用，应继续可用")
}

// nil 引擎必须报错而不是 panic（旧实现 nil 接收者解引用会打挂进程）。
func TestXormConnectionManager_NilEngine(t *testing.T) {
	cm := NewXormConnectionManager(nil)
	got, err := cm.Take(context.Background())
	require.Error(t, err)
	assert.Nil(t, got)
}
