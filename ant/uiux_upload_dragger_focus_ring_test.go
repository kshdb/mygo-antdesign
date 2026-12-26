package ant_test

import (
	"slices"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
)

// TestUIUXUploadDraggerFocusRingFlushToBorder：antd 6.7.2 upload/style/dragger.js:22-31
// 的 focus-visible 在 `.ant-upload-btn`（@rc-component/upload@1.1.1 AjaxUploader 渲染的
// 内层 role=button），不是外层 `.ant-upload-drag` 框：该内层按钮 border box 缩进
// 外层1px，只写 `outline: 3px solid colorPrimaryBorder`（没有 genFocusOutline 的
// offset1，CSS 默认 outline-offset:0）。本地此前面向外层 ButtonBase 使用主题自动环
// offset1：800×420 探针中 zone bounds `{24,24,652,127.117}`，旧 `91caff` 环顶
// y20-22 / 左 x20-22 / 右 x677-679 / 底 y152-154，环与边框之间有1px白缝。
// 现 upload.go 对内缩1px的内层按钮盒用 offset0 自绘3px环：顶 y22-24、左 x22-24、
// 右 x675-677、底 y150-152，bbox x22..677/y22..152，贴住并覆盖1px外边框线。
func TestUIUXUploadDraggerFocusRingFlushToBorder(t *testing.T) {
	dl := ant.DefaultLocale()
	empty := ui.NewSignalFunc([]ant.UploadFile(nil), slices.Equal)
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Padding(24), s.Width(700)).Children(func() {
			ant.Upload(empty)
		})
	}, 800, 420)
	defer tt.Close()
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()
	before, ok := tt.AccessByRole(ui.RoleButton, dl.UploadHint)
	if !ok || before.Focused {
		t.Fatalf("Tab 前拖放区应存在且未聚焦：%+v ok=%v", before, ok)
	}
	const ring = uint32(0x91caff)
	px := func(x, y int) uint32 { return uiuxPx(tt.Image(), float32(x), float32(y)) }
	if got := px(int(before.Bounds.X)-2, int(before.Bounds.Y+before.Bounds.H/2)); got == ring {
		t.Fatalf("Tab 前不应有焦点环：%06x", got)
	}

	tt.Key(0, ui.KeyTab)
	tt.Frame()
	tt.Frame()
	zone, ok := tt.AccessByRole(ui.RoleButton, dl.UploadHint)
	if !ok || !zone.Focused {
		t.Fatalf("Tab 后拖放区应获得焦点：%+v ok=%v", zone, ok)
	}
	b := zone.Bounds
	if b.X != 24 || b.Y != 24 || b.W != 652 || b.H < 127 || b.H > 128 {
		t.Fatalf("Dragger zone bounds=%+v，want {24,24,652,约127.117}", b)
	}
	// 四边中点向内是 #fafafa 上传区底色，外侧白底；只用边界外 2px 内的环，
	// 原先主题自动环的外侧两格(Y-4/Y-3 等)必须不再有环。
	cx, cy := int(b.X+b.W/2), int(b.Y+b.H/2)
	top, left := int(b.Y), int(b.X)
	right, bottom := int(b.X+b.W), int(b.Y+b.H)
	for _, y := range []int{top - 2, top - 1, top} {
		if got := px(cx, y); got != ring {
			t.Errorf("Dragger 顶部贴边焦点环 (%d,%d)=%06x，want 91caff", cx, y, got)
		}
	}
	for _, y := range []int{top - 4, top - 3} {
		if got := px(cx, y); got != 0xffffff {
			t.Errorf("Dragger 顶部环外旧外扩位 (%d,%d)=%06x，want 白底", cx, y, got)
		}
	}
	for _, x := range []int{left - 2, left - 1, left} {
		if got := px(x, cy); got != ring {
			t.Errorf("Dragger 左侧贴边焦点环 (%d,%d)=%06x，want 91caff", x, cy, got)
		}
	}
	for _, x := range []int{left - 4, left - 3} {
		if got := px(x, cy); got != 0xffffff {
			t.Errorf("Dragger 左侧环外旧外扩位 (%d,%d)=%06x，want 白底", x, cy, got)
		}
	}
	for _, x := range []int{right - 1, right, right + 1} {
		if got := px(x, cy); got != ring {
			t.Errorf("Dragger 右侧贴边焦点环 (%d,%d)=%06x，want 91caff", x, cy, got)
		}
	}
	for _, x := range []int{right + 2, right + 3} {
		if got := px(x, cy); got != 0xffffff {
			t.Errorf("Dragger 右侧环外旧外扩位 (%d,%d)=%06x，want 白底", x, cy, got)
		}
	}
	for _, y := range []int{bottom - 1, bottom, bottom + 1} {
		if got := px(cx, y); got != ring {
			t.Errorf("Dragger 底部贴边焦点环 (%d,%d)=%06x，want 91caff", cx, y, got)
		}
	}
	for _, y := range []int{bottom + 2, bottom + 3} {
		if got := px(cx, y); got != 0xffffff {
			t.Errorf("Dragger 底部环外旧外扩位 (%d,%d)=%06x，want 白底", cx, y, got)
		}
	}
	// 环不再和边框之间有白缝：贴着边框内缘的内部底色从 Y+1 / X+1 起。
	if got := px(cx, top+1); got != 0xfafafa {
		t.Errorf("Dragger 顶部环内 (%d,%d)=%06x，want #fafafa 上传区底", cx, top+1, got)
	}
	if got := px(left+1, cy); got != 0xfafafa {
		t.Errorf("Dragger 左侧环内 (%d,%d)=%06x，want #fafafa", left+1, cy, got)
	}

	img := tt.Image()
	minX, minY, maxX, maxY := 100000, 100000, -1, -1
	for y := 0; y < img.Bounds().Dy(); y++ {
		for x := 0; x < img.Bounds().Dx(); x++ {
			if uiuxPx(img, float32(x), float32(y)) == ring {
				if x < minX {
					minX = x
				}
				if y < minY {
					minY = y
				}
				if x > maxX {
					maxX = x
				}
				if y > maxY {
					maxY = y
				}
			}
		}
	}
	if minX != 22 || maxX != 677 || minY != 22 || maxY != 152 {
		t.Errorf("Dragger 焦点环 bbox=(%d..%d,%d..%d)，want (22..677,22..152)", minX, maxX, minY, maxY)
	}
}
