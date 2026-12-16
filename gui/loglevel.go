package main

import "strings"

// logLevel 是「运行日志」面板的一行归到哪一档颜色。设计稿
// (G:/Projects/kaf-cli/kaf_cli.html) 的 log() 只分两级:普通行 slate-300、
// level === 'OK' 的行 emerald-400(稿子 414-423 行)。GUI 的日志是 kaf-cli
// 的原始输出,没有现成的级别字段,所以按内容归类,并把档位收窄成下面六档:
// 前两档(logInfo/logOK)是稿子明写的,其余四档(logMetric/logSummary/
// logWarn/logError)是按 owner「按日志类型上色」的要求做的扩展,不是稿子内容。
type logLevel int

const (
	logInfo    logLevel = iota // 进度类:正在读取 / 正在生成 / 匹配章节 — 稿子默认色 slate-300
	logOK                      // 完成/成功 — 稿子的 emerald-400
	logMetric                  // 耗时/统计 — 扩展:弱化一档,不抢眼睛
	logSummary                 // 「加入 N 本。」这类汇总 — 扩展:提亮加粗
	logWarn                    // 警告类 — 扩展:amber-400
	logError                   // 失败/错误 — 扩展:red-400
)

// classifyLogLine 按内容给一行日志定级。规则是查关键词,顺序即优先级:
// 先判「警告」再判「完成」,不然「kindlegen 转换完成,但存在警告」会被染成
// 完成绿;先判「失败/错误」再判「完成」,不然「转换完成!但 1 本失败」这类
// 也会被染绿。归类是纯函数,单测逐条断言(loglevel_test.go)。
func classifyLogLine(line string) logLevel {
	low := strings.ToLower(line)
	switch {
	case containsAny(low, "警告", "warn"):
		return logWarn
	case containsAny(low, "失败", "错误", "error", "fail", "couldn't", "can't"):
		return logError
	case containsAny(low, "完成", "成功", "finished", "succeeded"):
		return logOK
	case strings.HasPrefix(line, "加入 "), strings.HasPrefix(line, "Added "):
		return logSummary
	case strings.Contains(line, "耗时"):
		return logMetric
	default:
		return logInfo
	}
}

// tag 是行首方括号里的级别名。设计稿的 log() 只写 INFO 与 OK 两种
// (稿子 414-419 行);WARN/ERR 是扩展档位同名直译,metric/summary 不是
// 独立级别,只是 INFO 行的读法强调不同,所以照写 INFO。
func (lv logLevel) tag() string {
	switch lv {
	case logOK:
		return "OK"
	case logWarn:
		return "WARN"
	case logError:
		return "ERR"
	default:
		return "INFO"
	}
}

// logPrefix 是一条日志行开头的方括号前缀,形状照稿子的 log()
// (kaf_cli.html:419 `'[' + ts + '] [' + (level || 'INFO') + '] '`,示例见 334 行
// 「[10:55:00] [INFO] kaf-cli GUI 已就绪」):时间戳也要进方括号。
// 拆成纯函数是为了能被单测钉住形状——它曾经是「16:20:31 [INFO]」这种
// 时间戳没括号的样子,与稿子不一样。
func logPrefix(ts string, lv logLevel) string {
	return "[" + ts + "] [" + lv.tag() + "] "
}

// containsAny  reports whether s holds any of the needles.
func containsAny(s string, needles ...string) bool {
	for _, n := range needles {
		if strings.Contains(s, n) {
			return true
		}
	}
	return false
}
