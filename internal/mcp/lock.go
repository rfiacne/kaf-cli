package mcp

import (
	"context"
	"hash/fnv"
	"sync"
)

// keyLockShards 是分片数。取 2 的幂方便取模,数量足够大到不同 key 撞片是小概率事件。
const keyLockShards = 32

// keyLocks 是按 key 互斥的锁集合:同一个 key 串行,不同 key 并行。
//
// 两个设计选择值得说明:
//
//   - 用固定分片而不是 map[string]*sync.Mutex,是为了不给长时间运行的服务留下
//     无界增长的表(每本书一个条目,跑几天就是内存泄漏)。代价是不同 key 偶尔
//     撞进同一分片、多等一次,这比泄漏好。
//   - 每个分片是容量 1 的 channel 而不是 sync.Mutex,因为等待方必须能被取消:
//     一次转换可能跑几分钟,客户端断开后不该继续排队。
type keyLocks struct {
	once   sync.Once
	shards [keyLockShards]chan struct{}
}

func (l *keyLocks) init() {
	l.once.Do(func() {
		for i := range l.shards {
			l.shards[i] = make(chan struct{}, 1)
		}
	})
}

// acquire 拿到 key 对应的锁,返回释放函数。ctx 取消时返回 ctx.Err() 且不持锁。
func (l *keyLocks) acquire(ctx context.Context, key string) (func(), error) {
	l.init()
	shard := l.shards[keyShard(key)]
	select {
	case shard <- struct{}{}:
		return func() { <-shard }, nil
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

func keyShard(key string) uint32 {
	h := fnv.New32a()
	_, _ = h.Write([]byte(key))
	return h.Sum32() % keyLockShards
}
