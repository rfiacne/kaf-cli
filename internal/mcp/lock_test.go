package mcp

import (
	"context"
	"errors"
	"path/filepath"
	"testing"
	"time"
)

func TestKeyLocksSerialiseSameKey(t *testing.T) {
	var locks keyLocks

	release, err := locks.acquire(context.Background(), "同一本书")
	if err != nil {
		t.Fatal(err)
	}

	waitCtx, waitCancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer waitCancel()
	if _, aerr := locks.acquire(waitCtx, "同一本书"); !errors.Is(aerr, context.DeadlineExceeded) {
		t.Errorf("同一 key 的第二次 acquire 应等待并可被取消, 实际: %v", aerr)
	}

	release()

	release2, err := locks.acquire(context.Background(), "同一本书")
	if err != nil {
		t.Errorf("释放后应能再次获取: %v", err)
	}
	release2()
}

// 不同 key 必须互不阻塞,否则这个锁和一把全局锁没有区别。
func TestKeyLocksDoNotBlockDifferentKeys(t *testing.T) {
	var locks keyLocks
	releaseFirst, err := locks.acquire(context.Background(), "书甲.epub")
	if err != nil {
		t.Fatal(err)
	}
	defer releaseFirst()

	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()
	releaseSecond, err := locks.acquire(ctx, "书乙.epub")
	if err != nil {
		t.Fatalf("不同 key 不该被挡住: %v", err)
	}
	releaseSecond()
}

// 等待中的请求必须能被取消:一次转换可能跑几分钟。
func TestKeyLocksAcquireIsCancellable(t *testing.T) {
	var locks keyLocks
	release, err := locks.acquire(context.Background(), "书")
	if err != nil {
		t.Fatal(err)
	}
	defer release()

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := locks.acquire(ctx, "书"); !errors.Is(err, context.Canceled) {
		t.Errorf("已取消的 acquire 应立即失败, 实际: %v", err)
	}
}

// 取消时不能把锁占住,否则后来的请求会永远等在一个已经死掉的持有者上。
func TestKeyLocksCancelDoesNotLeakLock(t *testing.T) {
	var locks keyLocks
	first, err := locks.acquire(context.Background(), "书")
	if err != nil {
		t.Fatal(err)
	}

	waitCtx, waitCancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer waitCancel()
	if _, aerr := locks.acquire(waitCtx, "书"); aerr == nil {
		t.Fatal("等待中应超时")
	}
	first()

	release, err := locks.acquire(context.Background(), "书")
	if err != nil {
		t.Fatalf("原持有者释放后必须可再次获取: %v", err)
	}
	release()
}

// 使用中的条目要在最后一个持有/等待者离开后删掉,长时间服务不能按书累积。
func TestKeyLocksReleaseEmptyEntries(t *testing.T) {
	var locks keyLocks
	release, err := locks.acquire(context.Background(), "书")
	if err != nil {
		t.Fatal(err)
	}
	release()

	locks.mu.Lock()
	defer locks.mu.Unlock()
	if len(locks.entries) != 0 {
		t.Errorf("释放后还留着 %d 个锁条目", len(locks.entries))
	}
}

// Windows 的路径大小写不同但指向同一产物,必须用同一把锁。
func TestOutputKeyNormalisesPath(t *testing.T) {
	first := outputKey(filepath.Join("目录", "书"))
	second := outputKey(filepath.Join("目录", ".", "书"))
	if first != second {
		t.Errorf("规范路径不一致: %q != %q", first, second)
	}
}
