module github.com/ystyle/kaf-cli

require (
	github.com/766b/mobi v0.0.0-20200528201125-c87aa9e3c890
	github.com/go-shiori/go-epub v1.2.1
	github.com/leotaku/mobi v0.5.0
	github.com/mark3labs/mcp-go v0.48.0
	golang.org/x/net v0.39.0
	golang.org/x/text v0.24.0
)

require (
	github.com/gabriel-vasile/mimetype v1.4.9 // indirect
	github.com/gofrs/uuid/v5 v5.3.2 // indirect
	github.com/google/jsonschema-go v0.4.2 // indirect
	github.com/google/uuid v1.6.0 // indirect
	github.com/spf13/cast v1.7.1 // indirect
	github.com/vincent-petithory/dataurl v1.0.0 // indirect
	github.com/yosida95/uritemplate/v3 v3.0.2 // indirect
)

// 有意为之，不是误提交：上游 go-shiori/go-epub 已归档不再维护，
// 这里固定到作者自己的 fork（修正了章节写入和字体嵌入）。
// 去掉这一行会退回停更的上游版本，行为与已发布的产物不一致。
replace github.com/go-shiori/go-epub v1.2.1 => github.com/ystyle/go-epub v0.0.0-20250425133851-dba4e6a949ec

go 1.23.1
