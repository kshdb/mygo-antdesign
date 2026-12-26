package ant_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
)

// TestUIUXImagePreviewFocusAndReturn：antd Image preview 基于 @rc-image 1.10.0。
// es/Preview/index.js:242-256 在打开前记下触发元素，关闭退场后
// (onVisibleChanged(!nextVisible), :224-233) 调用 triggerRef.current.focus()。
// 它没有显式初始 focus；但同级 useLockFocus(:256) 的 @rc-component/util
// Dom/focus.js:105-124 syncFocus 会把容器外焦点拉到 getFocusNodeList 的首项。
// Preview DOM（:313-325）中 CloseBtn 是首个可聚焦元素，CloseBtn.js 返回原生
// <button>，所以打开后初始焦点就是右上关闭按钮；image/style/index.js:197-209
// 给 `.ant-image-preview-close` 自绘3px聚焦环（offset1）。本地 DialogBase
// 默认聚焦首个子控件关闭按钮，ButtonBase 自动主题环与之同向。
// 本轮未改生产源码；回归固化“打开焦点/环、Escape 与鼠标关闭后归还缩略图焦点”。
func TestUIUXImagePreviewFocusAndReturn(t *testing.T) {
	dl := ant.DefaultLocale()
	view := func() {
		ant.Apply(ant.Light())
		ant.ImageGroup([]ui.ImageSource{
			display2SolidBitmap(255, 0, 0),
			display2SolidBitmap(0, 0, 255),
		}, ant.ImageWidth(8))
	}
	settle := func(t *testing.T, tt *ui.Tester) {
		t.Helper()
		for i := 0; i < 80 && tt.FrameRequested(); i++ {
			tt.Advance(16 * time.Millisecond)
			tt.Frame()
		}
		if tt.FrameRequested() {
			t.Fatal("Image preview 300ms 入场或退场超过80帧仍未停稳")
		}
	}
	ringBBox := func(tt *ui.Tester) (int, int, int, int) {
		img := tt.Image()
		minX, minY, maxX, maxY := 100000, 100000, -1, -1
		for y := 0; y < img.Bounds().Dy(); y++ {
			for x := 0; x < img.Bounds().Dx(); x++ {
				if uiuxPx(img, float32(x), float32(y)) == 0x91caff {
					minX, maxX = min(minX, x), max(maxX, x)
					minY, maxY = min(minY, y), max(maxY, y)
				}
			}
		}
		return minX, maxX, minY, maxY
	}
	assertOpen := func(t *testing.T, tt *ui.Tester) {
		t.Helper()
		closeBtn, ok := tt.AccessByRole(ui.RoleButton, dl.Close)
		if !ok || !closeBtn.Focused {
			t.Fatalf("Image preview 打开后应聚焦关闭按钮：%+v ok=%v", closeBtn, ok)
		}
		if closeBtn.Bounds != (ui.Rect{X: 436, Y: 12, W: 32, H: 32}) {
			t.Errorf("关闭按钮 bounds=%+v，want {436,12,32,32}", closeBtn.Bounds)
		}
		dialog, ok := tt.AccessByRole(ui.RoleDialog, "")
		if !ok {
			t.Fatal("找不到 Image preview 的 role=dialog")
		}
		if dialog.Focused || dialog.Bounds != (ui.Rect{X: 208, Y: 148, W: 64, H: 64}) {
			t.Errorf("Image preview 内容面板不应成为初始焦点：%+v", dialog)
		}
	}
	assertClosedAtThumb := func(t *testing.T, tt *ui.Tester) {
		t.Helper()
		if _, ok := tt.AccessByRole(ui.RoleDialog, ""); ok {
			t.Fatal("Image preview 退场停稳后 role=dialog 仍存在")
		}
		if !tt.Focused(dl.PreviewLabel) {
			t.Error("Image preview 关闭后焦点应回到打开它的缩略图")
		}
	}

	t.Run("keyboard-open-close-ring-and-escape-return", func(t *testing.T) {
		tt := ui.NewTester(view, 480, 360)
		defer tt.Close()
		tt.SetLocale("zh-Hans")
		tt.Frame()
		tt.Frame()
		tt.Key(0, ui.KeyTab)
		tt.Frame()
		if !tt.Focused(dl.PreviewLabel) {
			t.Fatal("Tab 未聚焦 Image preview 缩略图")
		}
		tt.Key(0, ui.KeyEnter)
		tt.Frame()
		settle(t, tt)
		assertOpen(t, tt)
		if minX, maxX, minY, maxY := ringBBox(tt); minX != 433 || maxX != 470 || minY != 9 || maxY != 46 {
			t.Errorf("Image preview 关闭按钮焦点环 bbox=(%d..%d,%d..%d)，want (433..470,9..46)", minX, maxX, minY, maxY)
		}
		tt.Key(0, ui.KeyEscape)
		tt.Frame()
		settle(t, tt)
		assertClosedAtThumb(t, tt)
	})

	t.Run("mouse-open-no-keyboard-ring-and-close-return", func(t *testing.T) {
		tt := ui.NewTester(view, 480, 360)
		defer tt.Close()
		tt.SetLocale("zh-Hans")
		tt.Frame()
		tt.Frame()
		if err := tt.Click(dl.PreviewLabel); err != nil {
			t.Fatalf("点击 Image preview 缩略图失败：%v", err)
		}
		tt.Frame()
		settle(t, tt)
		assertOpen(t, tt)
		// rc-image 的 useLockFocus 在指针打开时也由脚本 .focus() 到关闭按钮，
		// 但焦点可见性承接指针输入，不得显示键盘 #91caff 环。
		if minX, maxX, minY, maxY := ringBBox(tt); maxX >= 0 {
			t.Errorf("鼠标打开 Image preview 不应有键盘焦点环：bbox=(%d..%d,%d..%d)", minX, maxX, minY, maxY)
		}
		if err := tt.Click(dl.Close); err != nil {
			t.Fatalf("点击 Image preview 关闭按钮失败：%v", err)
		}
		tt.Frame()
		settle(t, tt)
		assertClosedAtThumb(t, tt)
	})
}
