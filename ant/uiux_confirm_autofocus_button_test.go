package ant_test

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
)

// TestUIUXConfirmAutoFocusButton：antd 6.7.2 Modal.confirm 的 autoFocusButton
// 可传 'ok'（默认）、'cancel' 或 null（ConfirmDialog.js:73-76）。
// ConfirmOkBtn.js:28 / ConfirmCancelBtn.js:26-42 只有值等于自身才 autoFocus 该按钮。
// antd ActionButton.js:31-45 用 effect+setTimeout 对按钮 focus；null 时两个 effect
// 都不跑，于是 rc-dialog1.10 es/Dialog/index.js:58-60,87-90 的 focusDialogContent()
// 仍会在初次可见时把焦点放到 `.ant-modal` 面板（Element 有 tabIndex:-1）。
// 本地在没有该 Option 前：默认/显式都固定给 OK，没有 cancel/null 面。
// 新增三态后：Cancel -> 取消按钮 AutoFocus；None(对应 null) -> panel
// TabStop(false).AutoFocus()，Tab 再从面板进取消/确定；普通 Modal 忽略本选项。
func TestUIUXConfirmAutoFocusButton(t *testing.T) {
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
	newConfirm := func(t *testing.T, opts ...ant.ModalOption) (*ui.Tester, *ui.Signal[bool], *int, *int) {
		t.Helper()
		open := ui.NewSignal(false)
		okc, cancelc := 0, 0
		allOpts := append([]ant.ModalOption{
			ant.ConfirmContent("此操作不可撤销"),
			ant.ModalOnOk(func() { okc++ }),
			ant.ModalOnCancel(func() { cancelc++ }),
		}, opts...)
		tt := ui.NewTester(func() {
			ant.Apply(ant.Light())
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(24), s.Gap(12)).Children(func() {
				ant.Button("打开确认", ant.Primary(), ant.OnClick(func() { open.Set(true) }))
				ant.Confirm(open, "确定删除？", allOpts...)
			})
		}, 520, 420)
		tt.SetLocale("zh-Hans")
		tt.Frame()
		tt.Frame()
		return tt, open, &okc, &cancelc
	}
	openByKeyboard := func(t *testing.T, tt *ui.Tester) {
		t.Helper()
		tt.Key(0, ui.KeyTab)
		tt.Frame()
		if !tt.Focused("打开确认") {
			t.Fatal("Tab 未聚焦打开确认的触发按钮")
		}
		tt.Key(0, ui.KeyEnter)
		tt.Frame()
		settle(t, tt)
	}
	assertOnly := func(t *testing.T, tt *ui.Tester, want string) ui.AccessInfo {
		t.Helper()
		var focused []ui.AccessInfo
		for _, a := range tt.AccessAll() {
			if a.Focused {
				focused = append(focused, a)
			}
		}
		got := ""
		if len(focused) == 1 {
			got = focused[0].Name
		}
		if len(focused) != 1 || got != want {
			t.Fatalf("唯一焦点节点 name=%q（count=%d），want %q", got, len(focused), want)
		}
		return focused[0]
	}

	t.Run("cancel-focuses-cancel-and-enter-cancels", func(t *testing.T) {
		tt, open, okc, cancelc := newConfirm(t, ant.ConfirmAutoFocusButton(ant.ConfirmAutoFocusCancel))
		defer tt.Close()
		openByKeyboard(t, tt)
		cancelBtn := assertOnly(t, tt, "取消")
		if cancelBtn.Bounds != (ui.Rect{X: 306.47998, Y: 182.47754, W: 64.76001, H: 32}) {
			t.Errorf("取消按钮 bounds=%+v，want {约306.48,182.478,约64.76,32}", cancelBtn.Bounds)
		}
		if minX, maxX, minY, maxY := ringBBox(tt); minX != 302 || maxX != 374 || minY != 178 || maxY != 217 {
			t.Errorf("Cancel 焦点环 bbox=(%d..%d,%d..%d)，want (302..374,178..217)", minX, maxX, minY, maxY)
		}
		tt.Key(0, ui.KeyEnter)
		tt.Frame()
		if *cancelc != 1 || *okc != 0 || open.Peek() {
			t.Errorf("Enter 应触发取消：cancel=%d ok=%d open=%v，want 1/0/false", *cancelc, *okc, open.Peek())
		}
	})

	t.Run("none-focuses-panel-then-tab-buttons", func(t *testing.T) {
		tt, _, _, _ := newConfirm(t, ant.ConfirmAutoFocusButton(ant.ConfirmAutoFocusNone))
		defer tt.Close()
		openByKeyboard(t, tt)
		dialog := assertOnly(t, tt, "")
		if dialog.Role != ui.RoleDialog || dialog.Bounds != (ui.Rect{X: 52, Y: 100, W: 416, H: 134.47754}) {
			t.Fatalf("None 应聚焦 role=dialog 面板：%+v", dialog)
		}
		if minX, maxX, minY, maxY := ringBBox(tt); minX != 48 || maxX != 471 || minY != 96 || maxY != 237 {
			t.Errorf("None 整面板焦点环 bbox=(%d..%d,%d..%d)，want (48..471,96..237)", minX, maxX, minY, maxY)
		}
		// rc-dialog 的面板是 tabIndex:-1：它接收初始焦点但不占 Tab 顺序，下一次
		// Tab 先到 footer 首个可聚焦按钮（取消），再到确定，环随焦点移动。
		tt.Key(0, ui.KeyTab)
		tt.Frame()
		assertOnly(t, tt, "取消")
		if minX, maxX, minY, maxY := ringBBox(tt); minX != 302 || maxX != 374 || minY != 178 || maxY != 217 {
			t.Errorf("None 后第一次 Tab 取消环 bbox=(%d..%d,%d..%d)，want (302..374,178..217)", minX, maxX, minY, maxY)
		}
		tt.Key(0, ui.KeyTab)
		tt.Frame()
		assertOnly(t, tt, "确定")
		if minX, maxX, minY, maxY := ringBBox(tt); minX != 375 || maxX != 447 || minY != 178 || maxY != 217 {
			t.Errorf("None 后第二次 Tab 确定环 bbox=(%d..%d,%d..%d)，want (375..447,178..217)", minX, maxX, minY, maxY)
		}
	})

	t.Run("explicit-ok-keeps-enter-confirm", func(t *testing.T) {
		tt, open, okc, cancelc := newConfirm(t, ant.ConfirmAutoFocusButton(ant.ConfirmAutoFocusOk))
		defer tt.Close()
		openByKeyboard(t, tt)
		assertOnly(t, tt, "确定")
		if minX, maxX, minY, maxY := ringBBox(tt); minX != 375 || maxX != 447 || minY != 178 || maxY != 217 {
			t.Errorf("Ok 焦点环 bbox=(%d..%d,%d..%d)，want (375..447,178..217)", minX, maxX, minY, maxY)
		}
		tt.Key(0, ui.KeyEnter)
		tt.Frame()
		if *okc != 1 || *cancelc != 0 || open.Peek() {
			t.Errorf("Enter 应触发确定：ok=%d cancel=%d open=%v，want 1/0/false", *okc, *cancelc, open.Peek())
		}
	})

	t.Run("ordinary-modal-ignores-confirm-option", func(t *testing.T) {
		open := ui.NewSignal(false)
		tt := ui.NewTester(func() {
			ant.Apply(ant.Light())
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(24), s.Gap(12)).Children(func() {
				ant.Button("打开对话框", ant.Primary(), ant.OnClick(func() { open.Set(true) }))
				ant.Modal(open, "普通弹窗", func() { ant.Paragraph("正文") },
					ant.ConfirmAutoFocusButton(ant.ConfirmAutoFocusCancel))
			})
		}, 520, 420)
		defer tt.Close()
		tt.SetLocale("zh-Hans")
		tt.Frame()
		tt.Frame()
		tt.Key(0, ui.KeyTab)
		tt.Frame()
		tt.Key(0, ui.KeyEnter)
		tt.Frame()
		settle(t, tt)
		dialog := assertOnly(t, tt, "")
		if dialog.Role != ui.RoleDialog || dialog.Bounds != (ui.Rect{X: 16, Y: 100, W: 488, H: 138.001}) {
			t.Fatalf("普通 Modal 应忽略 ConfirmAutoFocusButton(Cancel) 并聚焦自身面板：%+v", dialog)
		}
		if minX, maxX, minY, maxY := ringBBox(tt); minX != 12 || maxX != 507 || minY != 96 || maxY != 241 {
			t.Errorf("普通 Modal 面板环 bbox=(%d..%d,%d..%d)，want (12..507,96..241)", minX, maxX, minY, maxY)
		}
	})

	t.Run("cancel-target-missing-falls-back-to-panel", func(t *testing.T) {
		tt, open, okc, cancelc := newConfirm(t,
			ant.ModalShowCancel(false),
			ant.ConfirmAutoFocusButton(ant.ConfirmAutoFocusCancel))
		defer tt.Close()
		openByKeyboard(t, tt)
		dialog := assertOnly(t, tt, "")
		if dialog.Role != ui.RoleDialog || dialog.Bounds != (ui.Rect{X: 52, Y: 100, W: 416, H: 134.47754}) {
			t.Fatalf("Cancel 目标不存在时应退回 role=dialog 面板：%+v", dialog)
		}
		if minX, maxX, minY, maxY := ringBBox(tt); minX != 48 || maxX != 471 || minY != 96 || maxY != 237 {
			t.Errorf("Cancel 目标不存在时整面板焦点环 bbox=(%d..%d,%d..%d)，want (48..471,96..237)", minX, maxX, minY, maxY)
		}
		if _, ok := tt.AccessByRole(ui.RoleButton, "取消"); ok {
			t.Error("ModalShowCancel(false) 不应渲染取消按钮")
		}
		// 面板 tabindex=-1 不占 Tab 顺序；取消按钮不存在，所以第一次 Tab
		// 直接到唯一按钮“确定”，Enter 仍按确定走。
		tt.Key(0, ui.KeyTab)
		tt.Frame()
		assertOnly(t, tt, "确定")
		if minX, maxX, minY, maxY := ringBBox(tt); minX != 375 || maxX != 447 || minY != 178 || maxY != 217 {
			t.Errorf("退回面板后 Tab 确定环 bbox=(%d..%d,%d..%d)，want (375..447,178..217)", minX, maxX, minY, maxY)
		}
		tt.Key(0, ui.KeyEnter)
		tt.Frame()
		if *okc != 1 || *cancelc != 0 || open.Peek() {
			t.Errorf("Tab 后 Enter 应触发确定：ok=%d cancel=%d open=%v，want 1/0/false", *okc, *cancelc, open.Peek())
		}
	})

	t.Run("mouse-open-keeps-focus-without-visible-ring", func(t *testing.T) {
		for _, tc := range []struct {
			name string
			opt  ant.ModalOption
			want string
		}{
			{"cancel", ant.ConfirmAutoFocusButton(ant.ConfirmAutoFocusCancel), "取消"},
			{"none", ant.ConfirmAutoFocusButton(ant.ConfirmAutoFocusNone), ""},
		} {
			t.Run(tc.name, func(t *testing.T) {
				tt, _, _, _ := newConfirm(t, tc.opt)
				defer tt.Close()
				if err := tt.Click("打开确认"); err != nil {
					t.Fatalf("点击打开 Confirm 失败：%v", err)
				}
				tt.Frame()
				settle(t, tt)
				assertOnly(t, tt, tc.want)
				// 指针触发打开时 AutoFocus 继承 focus-visible=false：Cancel 仍
				// 聚焦按钮、None 仍聚焦面板，但都不画键盘 #91caff 环。
				if minX, maxX, minY, maxY := ringBBox(tt); maxX >= 0 {
					t.Errorf("鼠标打开 Confirm(%s) 不应有键盘焦点环：bbox=(%d..%d,%d..%d)", tc.name, minX, maxX, minY, maxY)
				}
			})
		}
	})
}
