package ant_test

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
)

// TestUIUXDrawerInitialContainerFocus：antd Drawer 基于 @rc-component/drawer@1.4.3：
// es/Drawer.js:12 默认 autoFocus=true；es/hooks/useFocusable.js:9-16 在 open 且
// autoFocus 时聚焦 getContainer()；es/DrawerPopup.js:249-257 的该节点是
// tabIndex=-1 的最外层 `.ant-drawer` 根（fixed inset0），不是关闭按钮。
// antd drawer/style/index.js 只给 :145-183 的 `.ant-drawer-close` 用
// genFocusStyle 画主题环，没有给该外层定义 focus-visible 环。
// 本地旧行为：DialogBase 默认聚焦首个可聚焦控件，键盘打开 Drawer 即聚焦
// 并亮起右上角 36×36 关闭按钮的 3px 环；修后 backdrop 为 tabindex=-1 的
// 初始焦点站且不画自动环，Tab 才进入关闭按钮，Escape 仍关闭并归还触发点焦点。
func TestUIUXDrawerInitialContainerFocus(t *testing.T) {
	view := func(open *ui.Signal[bool]) func() {
		return func() {
			ant.Apply(ant.Light())
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(24), s.Gap(12)).Children(func() {
				ant.Button("打开抽屉", ant.Primary(), ant.OnClick(func() { open.Set(true) }))
				ant.Drawer(open, "抽屉标题", func() { ant.Paragraph("抽屉里的正文") })
			})
		}
	}
	settle := func(t *testing.T, tt *ui.Tester) {
		t.Helper()
		for i := 0; i < 80 && tt.FrameRequested(); i++ {
			tt.Advance(16 * time.Millisecond)
			tt.Frame()
		}
		if tt.FrameRequested() {
			t.Fatal("Drawer 入场或退场超过80帧仍未停稳")
		}
	}
	focusedAccess := func(tt *ui.Tester) (ui.AccessInfo, bool) {
		for _, a := range tt.AccessAll() {
			if a.Focused {
				return a, true
			}
		}
		return ui.AccessInfo{}, false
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
	assertInitialContainer := func(t *testing.T, tt *ui.Tester) {
		t.Helper()
		focused, ok := focusedAccess(tt)
		if !ok {
			t.Fatal("Drawer 打开后没有任何焦点节点")
		}
		// 外层相当于 rc-drawer 固定的 `.ant-drawer` 根，尺寸是整个视口。
		if focused.Name != "" || focused.Bounds != (ui.Rect{X: 0, Y: 0, W: 520, H: 420}) {
			t.Fatalf("Drawer 初始焦点应在外层容器 {0,0,520,420}：%+v", focused)
		}
		dialog, ok := tt.AccessByRole(ui.RoleDialog, "")
		if !ok {
			t.Fatal("找不到 Drawer 的 role=dialog 面板")
		}
		if dialog.Focused || dialog.Bounds != (ui.Rect{X: 142, Y: 0, W: 378, H: 420}) {
			t.Errorf("Drawer 内容面板不应成为初始焦点：%+v", dialog)
		}
		closeBtn, ok := tt.AccessByRole(ui.RoleButton, "关闭")
		if !ok {
			t.Fatal("找不到 Drawer 关闭按钮")
		}
		if closeBtn.Focused {
			t.Errorf("Drawer 打开时不应立即聚焦关闭按钮：%+v", closeBtn)
		}
		if minX, maxX, minY, maxY := ringBBox(tt); maxX >= 0 {
			t.Errorf("Drawer 初始外层焦点不应出现 #91caff 环：bbox=(%d..%d,%d..%d)", minX, maxX, minY, maxY)
		}
	}
	assertCloseFocusedRing := func(t *testing.T, tt *ui.Tester) {
		t.Helper()
		closeBtn, ok := tt.AccessByRole(ui.RoleButton, "关闭")
		if !ok || !closeBtn.Focused {
			t.Fatalf("Tab 后应聚焦关闭按钮：%+v ok=%v", closeBtn, ok)
		}
		if closeBtn.Bounds != (ui.Rect{X: 460, Y: 9.5, W: 36, H: 36}) {
			t.Errorf("关闭按钮 bounds=%+v，want {460,9.5,36,36}", closeBtn.Bounds)
		}
		if minX, maxX, minY, maxY := ringBBox(tt); minX != 456 || maxX != 499 || minY != 6 || maxY != 49 {
			t.Errorf("关闭按钮焦点环 bbox=(%d..%d,%d..%d)，want (456..499,6..49)", minX, maxX, minY, maxY)
		}
	}

	t.Run("keyboard-open-container-focus-then-tab-close", func(t *testing.T) {
		open := ui.NewSignal(false)
		tt := ui.NewTester(view(open), 520, 420)
		defer tt.Close()
		tt.SetLocale("zh-Hans")
		tt.Frame()
		tt.Frame()
		tt.Key(0, ui.KeyTab)
		tt.Frame()
		if !tt.Focused("打开抽屉") {
			t.Fatal("Tab 未聚焦 Drawer 触发按钮")
		}
		tt.Key(0, ui.KeyEnter)
		tt.Frame()
		settle(t, tt)
		assertInitialContainer(t, tt)
		// tabindex=-1 的外层只是初始焦点站，不进 Tab 顺序；第一次 Tab 就进
		// 唯一可聚焦的关闭按钮，此时才显示它原有的主题 3px offset1 环。
		tt.Key(0, ui.KeyTab)
		tt.Frame()
		assertCloseFocusedRing(t, tt)
		// 焦点陷阱仍把 Tab 留在这个唯一焦点上，不能跑到遮罩背后的页面。
		tt.Key(0, ui.KeyTab)
		tt.Frame()
		assertCloseFocusedRing(t, tt)
		// antd rc-drawer 的 focusTriggerAfterClose 默认 true；Escape 关闭时仍应
		// 能离开、退场后返回原触发按钮。
		tt.Key(0, ui.KeyEscape)
		tt.Frame()
		if open.Peek() {
			t.Error("Drawer Escape 关闭后 open 信号仍为 true")
		}
		settle(t, tt)
		if !tt.Focused("打开抽屉") {
			info, ok := focusedAccess(tt)
			t.Errorf("Drawer 关闭后焦点应归还“打开抽屉”：focused=%+v ok=%v", info, ok)
		}
	})

	t.Run("mouse-open-no-visible-ring-then-tab-shows-close-ring", func(t *testing.T) {
		open := ui.NewSignal(false)
		tt := ui.NewTester(view(open), 520, 420)
		defer tt.Close()
		tt.SetLocale("zh-Hans")
		tt.Frame()
		tt.Frame()
		if err := tt.Click("打开抽屉"); err != nil {
			t.Fatalf("点击打开 Drawer 失败：%v", err)
		}
		tt.Frame()
		settle(t, tt)
		// rc-drawer AutoFocus 不管输入模态都聚焦外层；指针打开时 focus-visible
		// 为 false，且本地外层本就 FocusRing(false)，初始帧不应有键盘蓝环。
		assertInitialContainer(t, tt)
		tt.Key(0, ui.KeyTab)
		tt.Frame()
		assertCloseFocusedRing(t, tt)
	})
}
