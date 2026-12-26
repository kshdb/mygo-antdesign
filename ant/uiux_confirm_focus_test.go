package ant_test

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
)

// TestUIUXConfirmDefaultOkFocus：antd 6.7.2 Modal confirm 复用
// ConfirmDialog（es/modal/ConfirmDialog.js:73-76）：未传 autoFocusButton 时默认
// 'ok'；components/ConfirmOkBtn.js:28 对其设 `autoFocus: autoFocusButton==='ok'`。
// 普通 Modal 的初始焦点是 role=dialog 的 tabindex=-1 面板（见 Round134），但
// Confirm 不同，默认聚焦 OK/确定按钮，便于 Enter 确认。
// 本地旧行为：Confirm footer 先创建取消，DialogBase 默认聚焦首个可聚焦控件，
// 所以键盘打开后焦点/焦点环错误地在“取消”上（520×420 Light 旧探针：取消
// {306.48,182.478,64.76,32} focused=true、环bbox x302..374/y178..217；
// 确定 {379.24,...} focused=false、panel focused=false）。
// 修后 Confirm 专用 okBtn.AutoFocus：确定 focused=true、环 bbox x375..447/
// y178..217，Enter 触发 onOk；鼠标打开仍聚焦确定但不展示 focus-visible 环。
func TestUIUXConfirmDefaultOkFocus(t *testing.T) {
	view := func(open *ui.Signal[bool], okc, cancelc *int) func() {
		return func() {
			ant.Apply(ant.Light())
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(24), s.Gap(12)).Children(func() {
				ant.Button("打开确认", ant.Primary(), ant.OnClick(func() { open.Set(true) }))
				ant.Confirm(open, "确定删除？",
					ant.ConfirmContent("此操作不可撤销"),
					ant.ModalOnOk(func() { *okc++ }),
					ant.ModalOnCancel(func() { *cancelc++ }),
				)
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
			t.Fatal("Confirm 入场动画超过60帧仍未停稳")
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
	checkButtons := func(t *testing.T, tt *ui.Tester, wantFocused string) {
		t.Helper()
		dialog, ok := tt.AccessByRole(ui.RoleDialog, "")
		if !ok || dialog.Focused {
			t.Errorf("Confirm panel不应是初始焦点：dialog=%+v ok=%v", dialog, ok)
		}
		center, ok := tt.AccessByRole(ui.RoleButton, "取消")
		if !ok {
			t.Fatal("Confirm 缺取消按钮")
		}
		okBtn, ok := tt.AccessByRole(ui.RoleButton, "确定")
		if !ok {
			t.Fatal("Confirm 缺确定按钮")
		}
		if center.Focused != (wantFocused == "取消") || okBtn.Focused != (wantFocused == "确定") {
			t.Errorf("Confirm 初始焦点错误：cancel.Focused=%v ok.Focused=%v，want %s", center.Focused, okBtn.Focused, wantFocused)
		}
		if okBtn.Bounds.X < 379 || okBtn.Bounds.X > 380 || okBtn.Bounds.Y < 182 || okBtn.Bounds.Y > 183 ||
			okBtn.Bounds.W < 64.7 || okBtn.Bounds.W > 64.8 || okBtn.Bounds.H != 32 {
			t.Errorf("Confirm 确定按钮 bounds=%+v，want 约 {379.24,182.478,64.76,32}", okBtn.Bounds)
		}
	}

	t.Run("keyboard-opens-with-ok-focused", func(t *testing.T) {
		open := ui.NewSignal(false)
		okc, cancelc := 0, 0
		tt := ui.NewTester(view(open, &okc, &cancelc), 520, 420)
		defer tt.Close()
		tt.SetLocale("zh-Hans")
		tt.Frame()
		tt.Frame()
		tt.Key(0, ui.KeyTab)
		tt.Frame()
		if !tt.Focused("打开确认") {
			t.Fatal("Tab 未聚焦打开确认的触发按钮")
		}
		tt.Key(0, ui.KeyEnter)
		tt.Frame()
		settle(t, tt)
		checkButtons(t, tt, "确定")
		if minX, maxX, minY, maxY := ringBBox(tt); minX != 375 || maxX != 447 || minY != 178 || maxY != 217 {
			t.Errorf("Confirm 确定按钮焦点环 bbox=(%d..%d,%d..%d)，want (375..447,178..217)；旧取消环在302..374", minX, maxX, minY, maxY)
		}
		// antd autoFocusButton=ok 的直接收益：打开后 Enter 确认，而不是取消。
		tt.Key(0, ui.KeyEnter)
		tt.Frame()
		if okc != 1 || cancelc != 0 {
			t.Errorf("Enter 应触发默认聚焦的确定：okc=%d cancelc=%d，want1/0", okc, cancelc)
		}
		if open.Peek() {
			t.Error("Enter 确认后 open 信号仍为 true")
		}
	})

	t.Run("mouse-open-focus-without-visible-ring", func(t *testing.T) {
		open := ui.NewSignal(false)
		okc, cancelc := 0, 0
		tt := ui.NewTester(view(open, &okc, &cancelc), 520, 420)
		defer tt.Close()
		tt.SetLocale("zh-Hans")
		tt.Frame()
		tt.Frame()
		if err := tt.Click("打开确认"); err != nil {
			t.Fatalf("点击打开 Confirm 失败：%v", err)
		}
		tt.Frame()
		settle(t, tt)
		checkButtons(t, tt, "确定")
		img := tt.Image()
		okBtn, _ := tt.AccessByRole(ui.RoleButton, "确定")
		b := okBtn.Bounds
		// 指针触发打开时，AutoFocus 的 Focus() 承接 focus-visible=false；
		// 确定按钮仍为活动焦点，但不应出现键盘焦点环。
		for _, q := range []ui.Point{
			{X: b.X + b.W/2, Y: b.Y - 4},
			{X: b.X + b.W/2, Y: b.Y - 2},
			{X: b.X - 4, Y: b.Y + b.H/2},
			{X: b.X + b.W + 2, Y: b.Y + b.H/2},
			{X: b.X + b.W/2, Y: b.Y + b.H + 2},
		} {
			if uiuxBluish(img, q.X, q.Y) {
				t.Errorf("鼠标打开 Confirm 不应显示键盘焦点环：点(%.0f,%.0f)=%06x", q.X, q.Y, uiuxPx(img, q.X, q.Y))
			}
		}
	})
}
