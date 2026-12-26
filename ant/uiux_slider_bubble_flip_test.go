package ant_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
)

// TestUIUXSliderValueBubbleFlipsAtWindowTop：antd 的 Slider 值气泡走
// SliderTooltip/Tooltip，默认 placement=top 但允许自动上溢调整（autoAdjustOverflow）。
// 本地值气泡由 DrawOver 直接画在手柄上方，原实现未做边界检测：Slider 位于
// 窗口顶部时（示例探针 root rect {0,0,360,20}）键盘 FocusVisible 后气泡顶边
// 越过窗口被完全裁掉（旧探针 above=0 below=0），用户看不到当前值。
// 修后 sliderValueBubble 拿到手柄上下缘的窗口坐标：上置气泡 top<0 时像 Tooltip
// 一样翻到手柄下方（bottom+gap），普通有足够空间时仍留在上方（既有 padding10
// 气泡测试覆盖）。单/双柄 draw 回调都传同样的上下缘，故 RangeSlider 同样修复。
func TestUIUXSliderValueBubbleFlipsAtWindowTop(t *testing.T) {
	newTester := func(t *testing.T, kind string) (*ui.Tester, ui.Rect) {
		t.Helper()
		val := ui.NewSignal(30.0)
		lo, hi := ui.NewSignal(20.0), ui.NewSignal(60.0)
		tt := ui.NewTester(func() {
			ant.Apply(ant.Light())
			ui.Column().Style(s.Width(s.Fill)).Children(func() {
				if kind == "range" {
					ant.RangeSlider(lo, hi, ant.AriaLabel("范围")).Style(s.Width(400))
				} else {
					ant.Slider(val, ant.AriaLabel("音量")).Style(s.Width(360))
				}
			})
		}, 480, 140)
		tt.SetLocale("zh-Hans")
		tt.Frame()
		name := "音量"
		if kind == "range" {
			name = "范围"
		}
		r, ok := tt.Find(name)
		if !ok {
			tt.Close()
			t.Fatalf("找不到 %s Slider rect", kind)
		}
		return tt, r
	}
	darkBelow := func(tt *ui.Tester, cx, rBottom int) int {
		return btnUXDarkPixels(btnUXSnap(tt), cx-40, rBottom+9, cx+40, rBottom+55)
	}

	t.Run("single-slider-at-window-top", func(t *testing.T) {
		tt, r := newTester(t, "single")
		defer tt.Close()
		cx := int(r.X + 5 + (r.W-10)*0.3) // 值30的活动柄中心
		if got := darkBelow(tt, cx, int(r.Y+r.H)); got != 0 {
			t.Fatalf("聚焦前不应气泡，below=%d", got)
		}
		tt.Key(0, ui.KeyTab)
		btnUXSettle(tt)
		if !tt.Focused("音量") {
			t.Fatal("Tab 未聚焦 Slider 根")
		}
		if got := darkBelow(tt, cx, int(r.Y+r.H)); got < 300 {
			t.Errorf("窗口顶部 Slider 聚焦后气泡应翻到手柄下方：below=%d，want≥300（旧态0=被窗口顶部裁掉）", got)
		}
	})

	t.Run("range-slider-at-window-top", func(t *testing.T) {
		tt, r := newTester(t, "range")
		defer tt.Close()
		tt.Key(0, ui.KeyTab)
		btnUXSettle(tt)
		focusX := -1
		for _, a := range tt.AccessAll() {
			if a.Focused {
				focusX = int(a.Bounds.X + a.Bounds.W/2)
				break
			}
		}
		if focusX < 0 {
			t.Fatal("Tab 未聚焦 RangeSlider 的低值手柄")
		}
		if got := darkBelow(tt, focusX, int(r.Y+r.H)); got < 300 {
			t.Errorf("窗口顶部 RangeSlider 聚焦低柄后气泡应翻到下方：below=%d，want≥300（旧态0=被裁掉）", got)
		}
	})
}
