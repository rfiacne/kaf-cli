package main

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// TestQueueCountersReactToAddedBook 盯的是实测踩到的那个坑:书加进队列以后,
// 页头的「队列 N 本」不动、开始转换一直点不了。原因是 items 是普通切片,
// MyGo 跟踪不到它的变化,光断言 Go 侧的 a.count() 看不出这个毛病。
func TestQueueCountersReactToAddedBook(t *testing.T) {
	a := newApp()
	tt := ui.NewTester(a.view, 1180, 760)
	if !tt.HasText("队列 0 本") {
		t.Fatalf("起始页头没写「队列 0 本」,实际:%s", strings.Join(tt.Texts(), " | "))
	}

	a.addPaths(context.Background(), []string{writeTXT(t, "react.txt")})

	if !waitText(tt, "队列 1 本", 3*time.Second) {
		t.Errorf("加了一本书,页头的本数没跟着变,实际:%s", strings.Join(tt.Texts(), " | "))
	}
	if !waitText(tt, "就绪 1 本", 3*time.Second) {
		t.Errorf("加了一本书,就绪数没跟着变,实际:%s", strings.Join(tt.Texts(), " | "))
	}
}

// TestStartButtonFollowsQueue 是同一条链的另一半:队列为空时不能开始,
// 有书之后要能开始。
func TestStartButtonFollowsQueue(t *testing.T) {
	a := newApp()
	if a.readyToStart() {
		t.Fatal("空队列不该可以开始转换")
	}
	tt := ui.NewTester(a.view, 1180, 760)
	a.addPaths(context.Background(), []string{writeTXT(t, "按钮.txt")})
	if !waitText(tt, "队列 1 本", 3*time.Second) {
		t.Errorf("加了书以后页头还是旧数字,实际:%s", strings.Join(tt.Texts(), " | "))
	}
	if !a.readyToStart() {
		t.Error("队列里有书了,readyToStart 仍然说不能开始")
	}
}

// waitText 给界面一点重画的时间。
func waitText(tt *ui.Tester, want string, within time.Duration) bool {
	deadline := time.Now().Add(within)
	for {
		if tt.HasText(want) {
			return true
		}
		if time.Now().After(deadline) {
			return false
		}
		tt.Advance(20 * time.Millisecond)
	}
}
