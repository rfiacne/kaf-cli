module github.com/ystyle/kaf-cli/gui

go 1.27.4

// mygo 作为 go tool mygo 使用(dev 热重载 / build 打包)。
tool github.com/egoist/mygo/cmd/mygo

require (
	github.com/egoist/mygo v1.0.0-beta.13
	github.com/ystyle/kaf-cli v1.3.16
)

require (
	github.com/766b/mobi v0.0.0-20200528201125-c87aa9e3c890 // indirect
	github.com/ProtonMail/go-crypto v1.4.1 // indirect
	github.com/cloudflare/circl v1.6.2 // indirect
	github.com/ebitengine/purego v0.11.1 // indirect
	github.com/gabriel-vasile/mimetype v1.4.9 // indirect
	github.com/go-shiori/go-epub v1.2.1 // indirect
	github.com/go-text/typesetting v0.3.5 // indirect
	github.com/gofrs/uuid/v5 v5.3.2 // indirect
	github.com/klauspost/compress v1.18.6 // indirect
	github.com/leotaku/mobi v0.5.0 // indirect
	github.com/ulikunitz/xz v0.5.15 // indirect
	github.com/vincent-petithory/dataurl v1.0.0 // indirect
	go.digitalxero.dev/rpm v0.3.4 // indirect
	golang.org/x/crypto v0.57.0 // indirect
	golang.org/x/image v0.46.0 // indirect
	golang.org/x/net v0.59.0 // indirect
	golang.org/x/sys v0.50.0 // indirect
	golang.org/x/text v0.43.0 // indirect
)

// GUI 与 CLI 用同一份 kaf-cli 库,源码目录直连,不需要发版。
replace github.com/ystyle/kaf-cli => ../

// 必须与根 go.mod 一致:replace 只在声明它的 module 内生效,
// 上游 go-shiori/go-epub 已归档,这里同样固定到 ystyle 的 fork。
replace github.com/go-shiori/go-epub v1.2.1 => github.com/ystyle/go-epub v0.0.0-20250425133851-dba4e6a949ec
