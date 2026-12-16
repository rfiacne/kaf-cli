package mcp

import (
	"context"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
)

type keyLockEntry struct {
	token chan struct{}
	refs  int
}

// keyLocks 是按 key 互斥的锁集合:同一个 key 串行,不同 key 并行。
//
// 两个设计选择值得说明:
//
//   - 表按使用中的 key 精确维护,并在最后一个持有/等待者离开时删除。固定分片
//     虽然不会泄漏,但会让无关输出以 1/N 的概率互相阻塞,真实并发启用后不可接受。
//   - 每个 key 是容量 1 的 channel 而不是 sync.Mutex,因为等待方必须能被取消:
//     一次转换可能跑几分钟,客户端断开后不该继续排队。
type keyLocks struct {
	mu      sync.Mutex
	entries map[string]*keyLockEntry
}

// acquire 拿到 key 对应的锁,返回释放函数。ctx 取消时返回 ctx.Err() 且不持锁。
func (l *keyLocks) acquire(ctx context.Context, key string) (func(), error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	l.mu.Lock()
	if l.entries == nil {
		l.entries = make(map[string]*keyLockEntry)
	}
	entry := l.entries[key]
	if entry == nil {
		entry = &keyLockEntry{token: make(chan struct{}, 1)}
		l.entries[key] = entry
	}
	entry.refs++
	l.mu.Unlock()

	select {
	case entry.token <- struct{}{}:
		return func() {
			<-entry.token
			l.releaseRef(key, entry)
		}, nil
	case <-ctx.Done():
		l.releaseRef(key, entry)
		return nil, ctx.Err()
	}
}

func (l *keyLocks) releaseRef(key string, entry *keyLockEntry) {
	l.mu.Lock()
	defer l.mu.Unlock()
	entry.refs--
	if entry.refs == 0 && l.entries[key] == entry {
		delete(l.entries, key)
	}
}

// outputKey 返回用于串行化的键:输出基名的规范绝对路径。
// Windows 文件系统默认不区分大小写,不同大小写必须落到同一把锁。
func outputKey(bookOut string) string {
	key := bookOut
	if abs, err := filepath.Abs(bookOut); err == nil {
		key = abs
	} else {
		key = filepath.Clean(key)
	}
	if runtime.GOOS == "windows" {
		key = strings.ToLower(key)
	}
	return key
}
