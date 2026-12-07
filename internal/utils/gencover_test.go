package utils

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// GenCover 是唯一会联网生成封面的路径,用 httptest 服务离线验证
// 请求参数、异常状态、空响应、超大响应和取消行为。

// useOrlyServer 把封面服务地址指向 httptest 服务,结束时恢复。
// 改的是包级变量,因此这些用例不能并行。
func useOrlyServer(t *testing.T, handler http.HandlerFunc) {
	t.Helper()
	srv := httptest.NewServer(handler)
	oldEndpoint, oldClient := orlyEndpoint, coverClient
	orlyEndpoint = srv.URL + "/api/generate"
	coverClient = srv.Client()
	t.Cleanup(func() {
		orlyEndpoint, coverClient = oldEndpoint, oldClient
		srv.Close()
	})
}

func TestGenCoverSuccess(t *testing.T) {
	var query url.Values
	want := []byte("fake-jpeg-bytes")
	useOrlyServer(t, func(w http.ResponseWriter, r *http.Request) {
		query = r.URL.Query()
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(want)
	})

	coverPath, dir, err := GenCover(context.Background(), "《希灵帝国》", "远瞳", "3", 7)
	if err != nil {
		t.Fatalf("GenCover 失败: %v", err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(dir) })

	if dir == "" {
		t.Fatal("必须返回临时目录,调用方要靠它做清理")
	}
	bs, err := os.ReadFile(coverPath)
	if err != nil {
		t.Fatalf("封面文件未落盘: %v", err)
	}
	if !bytes.Equal(bs, want) {
		t.Errorf("封面内容 = %q", bs)
	}
	if filepath.Dir(coverPath) != dir {
		t.Errorf("封面应写在返回的临时目录里: %q vs %q", coverPath, dir)
	}
	if query.Get("title") != "《希灵帝国》" || query.Get("author") != "远瞳" {
		t.Errorf("书名作者未透传: %v", query)
	}
	if got := query.Get("img_id"); got != "7" {
		t.Errorf("img_id = %q, 期望 7", got)
	}
	if got := query.Get("color"); strings.HasPrefix(got, "#") {
		t.Errorf("orly 需要的 color 不带 #, 实际 %q", got)
	}
}

// 随机序号必须落在 orly 提供的模板范围内,否则服务端返回错误页。
func TestGenCoverRandomImageIndexInRange(t *testing.T) {
	for _, idx := range []int{-1, 42, 9999} {
		var got string
		useOrlyServer(t, func(w http.ResponseWriter, r *http.Request) {
			got = r.URL.Query().Get("img_id")
			_, _ = w.Write([]byte("x"))
		})

		coverPath, dir, err := GenCover(context.Background(), "书名", "作者", "", idx)
		if err != nil {
			t.Fatalf("GenCover(idx=%d) 失败: %v", idx, err)
		}
		_ = os.RemoveAll(dir)
		n, err := strconv.Atoi(got)
		if err != nil || n < 0 || n > maxOrlyImageIdx {
			t.Errorf("idx=%d 时随机 img_id = %q, 期望 0-%d", idx, got, maxOrlyImageIdx)
		}
		_ = coverPath
	}
}

func TestGenCoverErrorStatus(t *testing.T) {
	useOrlyServer(t, func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, "down", http.StatusBadGateway)
	})

	if _, _, err := GenCover(context.Background(), "书名", "作者", "", 1); err == nil {
		t.Fatal("封面服务返回 5xx 时必须报错")
	}
}

func TestGenCoverEmptyBody(t *testing.T) {
	useOrlyServer(t, func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	if _, _, err := GenCover(context.Background(), "书名", "作者", "", 1); err == nil {
		t.Fatal("空响应不能存成一张 0 字节的封面")
	}
}

// 超限响应必须报错,而不是悄悄截断成一张坏图。
func TestGenCoverRejectsOversizedResponse(t *testing.T) {
	useOrlyServer(t, func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write(bytes.Repeat([]byte{'a'}, maxCoverBytes+1))
	})

	_, _, err := GenCover(context.Background(), "书名", "作者", "", 1)
	if err == nil {
		t.Fatal("超过体积上限的响应必须报错")
	}
	if !strings.Contains(err.Error(), "上限") {
		t.Errorf("错误信息应说明超限: %v", err)
	}
}

func TestGenCoverRespectsCancellation(t *testing.T) {
	var hits int
	useOrlyServer(t, func(w http.ResponseWriter, _ *http.Request) {
		hits++
		_, _ = w.Write([]byte("x"))
	})

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	if _, _, err := GenCover(ctx, "书名", "作者", "", 1); err == nil {
		t.Fatal("context 已取消时应返回错误")
	}
	if hits != 0 {
		t.Errorf("已取消的请求不应发出网络调用, 实际命中 %d 次", hits)
	}
}
