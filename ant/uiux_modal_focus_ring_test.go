package ant_test

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
)

// TestUIUXModalPanelFocusRing：antd Modal 基于 @rc-component/dialog@1.10.0：
// es/Dialog/index.js:58-60,87-90 在可见打开时 contentRef.focus()；
// es/Dialog/Content/Panel.js:111-127 的该节点 role=dialog、class=ant-modal、
// tabIndex=-1。键盘打开命中 modal/style/index.js:107-110 的
// `.ant-modal:focus-visible { borderRadius: borderRadiusLG; genFocusOutline(token) }`
// ——3px #91caff、offset1、圆角8 的环围整块面板（不是关闭按钮）。
// 本地旧行为：DialogBase 自动聚焦“关闭”按钮，键盘打开后 role=dialog 非焦点，
// 面板外没有环，环只围32×32关闭按钮。修后普通 Modal 的 panel
// TabStop(false).AutoFocus()：它是不进 Tab 的 tabindex=-1 初始焦点站，
// 自动主题环围整面板；Confirm 不用此变更（antd Confirm 默认 autoFocusButton ok）。
func TestUIUXModalPanelFocusRing(t *testing.T) {
	view := func(open *ui.Signal[bool]) func() {
		return func() {
			ant.Apply(ant.Light())
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(24), s.Gap(12)).Children(func() {
				ant.Button("打开对话框", ant.Primary(), ant.OnClick(func() { open.Set(true) }))
				ant.Modal(open, "确认操作", func() { ant.Paragraph("此操作不可撤销，是否继续？") })
			})
		}
	}
	settle := func(t *testing.T, tt *ui.Tester) {
		t.Helper()
		for i := 0; i < 60 && tt.FrameRequested(); i++ {
			tt.Advance(16 * time.Millisecond)
			tt.Frame()
		}
		if tt.FrameRequested() {
			t.Fatal("Modal 入场动画超过60帧仍未停稳")
		}
	}
	focusedName := func(tt *ui.Tester) string {
		for _, a := range tt.AccessAll() {
			if a.Focused {
				return a.Name
			}
		}
		return ""
	}
	assertPanelRing := func(t *testing.T, tt *ui.Tester, b ui.Rect) {
		t.Helper()
		img := tt.Image()
		const ring = uint32(0x91caff)
		// 面板本身圆角8，取远离四角的四边中点验证3px环与外侧1px gap。
		cx, cy := int(b.X+b.W/2), int(b.Y+b.H/2)
		for _, y := range []int{int(b.Y) - 4, int(b.Y) - 3, int(b.Y) - 2} {
			if got := uiuxPx(img, float32(cx), float32(y)); got != ring {
				t.Errorf("Modal 面板顶部焦点环 y=%d=%06x，want 91caff", y, got)
			}
		}
		for _, y := range []int{int(b.Y+b.H) + 1, int(b.Y+b.H) + 2, int(b.Y+b.H) + 3} {
			if got := uiuxPx(img, float32(cx), float32(y)); got != ring {
				t.Errorf("Modal 面板底部焦点环 y=%d=%06x，want 91caff", y, got)
			}
		}
		for _, x := range []int{int(b.X) - 4, int(b.X) - 3, int(b.X) - 2} {
			if got := uiuxPx(img, float32(x), float32(cy)); got != ring {
				t.Errorf("Modal 面板左侧焦点环 x=%d=%06x，want 91caff", x, got)
			}
		}
		for _, x := range []int{int(b.X+b.W) + 1, int(b.X+b.W) + 2, int(b.X+b.W) + 3} {
			if got := uiuxPx(img, float32(x), float32(cy)); got != ring {
				t.Errorf("Modal 面板右侧焦点环 x=%d=%06x，want 91caff", x, got)
			}
		}
		for _, q := range []ui.Point{
			{X: float32(cx), Y: float32(int(b.Y) - 5)},
			{X: float32(cx), Y: float32(int(b.Y) - 1)},
			{X: float32(cx), Y: float32(int(b.Y+b.H) + 4)},
			{X: float32(int(b.X) - 5), Y: float32(cy)},
			{X: float32(int(b.X) - 1), Y: float32(cy)},
			{X: float32(int(b.X+b.W) + 4), Y: float32(cy)},
		} {
			if got := uiuxPx(img, q.X, q.Y); got == ring {
				t.Errorf("Modal 面板环不应溢出到 (%.0f,%.0f)=%06x", q.X, q.Y, got)
			}
		}
	}

	t.Run("keyboard-open-panel-focus", func(t *testing.T) {
		open := ui.NewSignal(false)
		tt := ui.NewTester(view(open), 520, 420)
		defer tt.Close()
		tt.SetLocale("zh-Hans")
		tt.Frame()
		tt.Frame()
		tt.Key(0, ui.KeyTab)
		tt.Frame()
		if !tt.Focused("打开对话框") {
			t.Fatal("Tab 未聚焦触发按钮")
		}
		tt.Key(0, ui.KeyEnter)
		tt.Frame()
		settle(t, tt)
		dialog, ok := tt.AccessByRole(ui.RoleDialog, "")
		if !ok || !dialog.Focused {
			t.Fatalf("键盘 Enter 打开 Modal 后面板应为初始焦点：dialog=%+v ok=%v", dialog, ok)
		}
		b := dialog.Bounds
		if b.X != 16 || b.Y != 100 || b.W != 488 || b.H < 137.5 || b.H > 138.5 {
			t.Fatalf("Modal dialog bounds=%+v，want {16,100,488,约138.001}", b)
		}
		if got := focusedName(tt); got != "" {
			t.Fatalf("面板获焦点时不应同时聚焦 %q", got)
		}
		assertPanelRing(t, tt, b)
		// 整面板环外沿 bbox：X16-4=12..X+W+3=507，Y100-4=96..约238+3=241。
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
		if minX != 12 || maxX != 507 || minY != 96 || maxY != 241 {
			t.Errorf("整面板焦点环 bbox=(%d..%d,%d..%d)，want (12..507,96..241)", minX, maxX, minY, maxY)
		}
		// panel 是 tabindex=-1，不进 Tab 顺序：Tab 应直接进入关闭按钮，然后
		// 回到本地原有 取消/确定 控件；移走后旧整面板位置不再有环。
		for i, want := range []string{"关闭", "取消", "确定"} {
			tt.Key(0, ui.KeyTab)
			tt.Frame()
			if got := focusedName(tt); got != want {
				t.Fatalf("第%d次 Tab 焦点=%q，want %q", i+1, got, want)
			}
		}
		if got := uiuxPx(tt.Image(), float32(b.X+b.W/2), float32(b.Y)-3); got == 0x91caff {
			t.Errorf("焦点移出面板后旧面板环仍残留：%06x", got)
		}
	})

	t.Run("mouse-open-no-focus-visible-ring", func(t *testing.T) {
		open := ui.NewSignal(false)
		tt := ui.NewTester(view(open), 520, 420)
		defer tt.Close()
		tt.SetLocale("zh-Hans")
		tt.Frame()
		tt.Frame()
		if err := tt.Click("打开对话框"); err != nil {
			t.Fatalf("点击打开 Modal 失败：%v", err)
		}
		tt.Frame()
		settle(t, tt)
		dialog, ok := tt.AccessByRole(ui.RoleDialog, "")
		if !ok || !dialog.Focused {
			t.Fatalf("鼠标打开 Modal 后 rc-dialog 等价的面板仍应接收焦点：dialog=%+v ok=%v", dialog, ok)
		}
		img := tt.Image()
		b := dialog.Bounds
		// 焦点由 pointer 触发；Focus() 承接上次输入的可见性语义 -> 面板虽
		// Focused 但 focus-visible=false，不应出现键盘面板环。
		for _, q := range []ui.Point{
			{X: b.X + 20, Y: b.Y - 4},
			{X: b.X + 20, Y: b.Y - 2},
			{X: b.X - 4, Y: b.Y + b.H/2},
			{X: b.X - 2, Y: b.Y + b.H/2},
			{X: b.X + b.W + 2, Y: b.Y + b.H/2},
			{X: b.X + b.W/2, Y: b.Y + b.H + 2},
		} {
			if got := uiuxPx(img, q.X, q.Y); uiuxBluish(img, q.X, q.Y) {
				t.Errorf("鼠标打开 Modal 不应显示键盘焦点环：点(%.0f,%.0f)=%06x", q.X, q.Y, got)
			}
		}
	})
}
