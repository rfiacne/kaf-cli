package main

import (
	"bytes"
	"image"
	_ "image/png"
	"testing"
)

// TestAppIconIsBrandTile 盯的是这次踩到的坑:标题栏/任务栏的图标来自
// resources/icon.png,旧文件是上游的紫色环状 logo,和设计稿品牌位
// (bg-blue-600 圆角方牌 + 白色 book-open,侧栏同款)不是一枚,owner
// 认成「纯蓝占位方块」。这里按像素锁死:1024 方图、底是 blue-600、
// 中心是白色书脊。谁再把 icon.png 换回别的图,这条先红。
func TestAppIconIsBrandTile(t *testing.T) {
	if len(appIconPNG) == 0 {
		t.Fatal("appIconPNG 是空的:resources/icon.png 没打进去")
	}
	cfg, format, err := image.DecodeConfig(bytes.NewReader(appIconPNG))
	if err != nil {
		t.Fatalf("icon.png 解不开:%v", err)
	}
	if format != "png" {
		t.Errorf("icon.png 格式 = %s,想要 png", format)
	}
	if cfg.Width != 1024 || cfg.Height != 1024 {
		t.Errorf("icon.png 尺寸 = %dx%d,想要 1024x1024(设计稿品牌位等比放大)", cfg.Width, cfg.Height)
	}
	img, _, err := image.Decode(bytes.NewReader(appIconPNG))
	if err != nil {
		t.Fatalf("icon.png 解不开:%v", err)
	}
	// (100,512) 在左侧底板上:必须是 blue-600 #2563eb。
	r, g, b, _ := img.At(100, 512).RGBA()
	if rr, gg, bb := r>>8, g>>8, b>>8; rr != 0x25 || gg != 0x63 || bb != 0xeb {
		t.Errorf("底板颜色 = (%d,%d,%d),想要 blue-600 (37,99,235)", rr, gg, bb)
	}
	// (512,512) 在书脊线上:必须是白色笔画。
	r, g, b, _ = img.At(512, 512).RGBA()
	if rr, gg, bb := r>>8, g>>8, b>>8; rr < 0xf0 || gg < 0xf0 || bb < 0xf0 {
		t.Errorf("书脊颜色 = (%d,%d,%d),想要白色笔画", rr, gg, bb)
	}
	// 左上角圆角外:必须是透明,否则标题栏里是个直角方块。
	if _, _, _, a := img.At(4, 4).RGBA(); a != 0 {
		t.Errorf("圆角外 alpha = %d,想要全透明", a>>8)
	}
}
