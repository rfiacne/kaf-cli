package main

import "testing"

// TestClassifyLogLine 逐条断言归类函数:owner 截图里的那一段日志是主用例,
// 顺序优先级(警告/失败先于完成)单独各给一条,防止将来把 switch 调序。
func TestClassifyLogLine(t *testing.T) {
	cases := []struct {
		line string
		want logLevel
	}{
		// owner 截图的原始日志:除了汇总行,全部同色——现在逐类分开。
		{"加入 1 本。", logSummary},
		{"加入 2 本,跳过 1 个(不是 txt / 不存在 / 已在队列)。", logSummary},
		{"正在读取txt文件...", logInfo},
		{"段章节：2450", logInfo},
		{"匹配章节: 2450", logInfo},
		{"正在生成epub", logInfo},
		{"正在生成电子书...", logInfo},
		{"读取文件耗时: 771.8555ms", logMetric},
		{"生成EPUB电子书耗时: 1.5746782s", logMetric},
		{"转换为mobi格式耗时: 12.3s", logMetric},
		{"转换完成! 总耗时: 1.5799769s", logOK},
		{"kindlegen 转换完成,但存在警告", logWarn}, // 有警告就不能算完成
		{"转换为mobi格式失败: exit status 2", logError},
		{"复制命令失败:clipboard 不可用", logError},
		{"清理封面临时目录失败: 拒绝访问", logError},
		{"ERROR: cannot open file", logError}, // 英文关键词也要接住
		{"Warning: something is off", logWarn},
		{"转换成功", logOK},
		{"没选中文件。", logInfo},
		{"kaf-cli GUI 已就绪 (Go + kindlegen)。", logInfo}, // 稿子 334 行的示例行
		{"", logInfo},
	}
	for _, c := range cases {
		if got := classifyLogLine(c.line); got != c.want {
			t.Errorf("classifyLogLine(%q) = %v,想要 %v", c.line, got, c.want)
		}
	}
}

// TestLogLevelTag 确认级别名:稿子的 log() 只写 INFO/OK,WARN/ERR 是扩展,
// metric/summary 不是独立级别,行首照写 INFO。
func TestLogLevelTag(t *testing.T) {
	cases := map[logLevel]string{
		logInfo: "INFO", logOK: "OK", logMetric: "INFO",
		logSummary: "INFO", logWarn: "WARN", logError: "ERR",
	}
	for lv, want := range cases {
		if got := lv.tag(); got != want {
			t.Errorf("tag(%v) = %q,想要 %q", lv, got, want)
		}
	}
}

// TestLogPrefix 钉住行首前缀的形状:稿子的 log() 连时间戳一起进方括号
// (kaf_cli.html:419,示例行 334 行「[10:55:00] [INFO] kaf-cli GUI 已就绪」)。
// 这一条以前没人管,渲染过「16:20:31 [INFO]」——时间戳裸着,与稿子不同形。
func TestLogPrefix(t *testing.T) {
	cases := []struct {
		ts   string
		lv   logLevel
		want string
	}{
		{"10:55:00", logInfo, "[10:55:00] [INFO] "},
		{"09:07:03", logOK, "[09:07:03] [OK] "},
		{"23:59:59", logWarn, "[23:59:59] [WARN] "},
		{"00:00:00", logError, "[00:00:00] [ERR] "},
		// metric 与 summary 不是独立级别,行首仍写 INFO(见 tag 的注释)。
		{"16:20:31", logMetric, "[16:20:31] [INFO] "},
		{"16:20:31", logSummary, "[16:20:31] [INFO] "},
	}
	for _, c := range cases {
		if got := logPrefix(c.ts, c.lv); got != c.want {
			t.Errorf("logPrefix(%q, %v) = %q,想要 %q", c.ts, c.lv, got, c.want)
		}
	}
}
