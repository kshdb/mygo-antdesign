package ant_test

import (
	"bytes"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
)

// TestUIUXConfirmShowIcon：antd 6.7.2 modal/ConfirmDialog.js:53-70 允许 icon
// 显式传 null/false 隐藏默认图标（hasIcon=false，body 加 -no-icon）；确认框
// 正文 body 为 flex，无 icon 时 paragraph 占满剩余宽度（modal/style/confirm.js
// :56-58 maxWidth:100%）。本地原来无条件画22px badge(+12px gap)。新增
// ConfirmShowIcon(false) 隐藏 badge，标题/正文因此向左恢复 icon22+gap12=34px，
// footer 按钮/焦点/危险色/类型色不变；默认 ConfirmShowIcon(true) 保持原样。
func TestUIUXConfirmShowIcon(t *testing.T) {
	render := func(t *testing.T, opts ...ant.ModalOption) *ui.Tester {
		t.Helper()
		open := ui.NewSignal(true)
		allOpts := append([]ant.ModalOption{ant.ConfirmContent("此操作不可撤销，是否继续？")}, opts...)
		tt := ui.NewTester(func() {
			ant.Apply(ant.Light())
			ant.Confirm(open, "删除项目", allOpts...)
		}, 900, 600)
		tt.SetLocale("zh-Hans")
		tt.Frame()
		tt.Frame()
		fbuxSettle(tt, 500*time.Millisecond)
		return tt
	}
	plain := render(t)
	defer plain.Close()
	plainTitle := fbuxRect(t, plain, "删除项目")
	plainDesc := fbuxRect(t, plain, "此操作不可撤销，是否继续？")
	plainOK := fbuxRect(t, plain, "确定")
	plainPix := append([]byte(nil), plain.Image().Pix...)
	if plainTitle.X < 294 || plainTitle.X > 306 {
		t.Fatalf("默认 Confirm 标题 x=%.1f，期望≈300（图标22+gap12）", plainTitle.X)
	}

	t.Run("explicit-true-equals-default", func(t *testing.T) {
		tt := render(t, ant.ConfirmShowIcon(true))
		defer tt.Close()
		if !bytes.Equal(tt.Image().Pix, plainPix) {
			t.Error("ConfirmShowIcon(true) 应与默认 Confirm 逐字节一致")
		}
	})

	t.Run("false-removes-icon-and-reclaims-icon-gap", func(t *testing.T) {
		tt := render(t, ant.ConfirmShowIcon(false))
		defer tt.Close()
		title := fbuxRect(t, tt, "删除项目")
		desc := fbuxRect(t, tt, "此操作不可撤销，是否继续？")
		if shift := plainTitle.X - title.X; fbuxAbs(shift-34) > 0.5 {
			t.Errorf("隐藏图标后标题 x=%.2f，默认=%.2f；应左移 icon22+gap12=34，实际%.2f", title.X, plainTitle.X, shift)
		}
		if fbuxAbs(desc.X-title.X) > 1 {
			t.Errorf("隐藏图标后标题/正文应仍左对齐：title.x=%.1f desc.x=%.1f", title.X, desc.X)
		}
		if fbuxAbs(title.Y-plainTitle.Y) > 0.5 || fbuxAbs(desc.Y-plainDesc.Y) > 0.5 {
			t.Errorf("隐藏图标不应改变标题/正文纵向位置：title %.1f→%.1f desc %.1f→%.1f", plainTitle.Y, title.Y, plainDesc.Y, desc.Y)
		}
		// 原 badge 区域的图标采样点不再是 Warning 色（图标确实消失，而非变透明）。
		want := ant.Light().Warning
		r, g, b := fbuxPixel(tt, plainTitle.X-29, plainTitle.Y+plainTitle.H/2)
		if fbuxNearRGB(r, g, b, want, 14) {
			t.Errorf("ConfirmShowIcon(false) 原图标区域仍残留 warning 色 rgb(%d,%d,%d)", r, g, b)
		}
		okR := fbuxRect(t, tt, "确定")
		if okR != plainOK {
			t.Errorf("隐藏图标不应改变确定按钮位置：%+v，默认 %+v", okR, plainOK)
		}
		if bytes.Equal(tt.Image().Pix, plainPix) {
			t.Error("ConfirmShowIcon(false) 截图不应与默认相同")
		}
		if !tt.Focused("确定") {
			t.Error("隐藏图标不应改变默认 OK 初始焦点")
		}
	})
}
