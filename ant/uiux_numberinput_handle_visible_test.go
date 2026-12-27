package ant_test

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
)

// TestUIUXNumberInputHandleVisibleOption：antd 6.7.2 InputNumber 组件 token
// handleVisible 默认 'auto'（style/token.js:4,17-18）：auto 时动作列初始
// handleVisibleWidth=0/handleOpacity=0，hover/focus 后展到 handleWidth=22/
// opacity1；显式 true 时 handleVisibleWidth=handleWidth、handleOpacity=1，
// 即从初始就常显（style/index.js:171-200；disabled/readonly actions display:none）。
// 本地 NumberInputHandleVisible() 对齐 true 分支：标准360×180 下初始输入区
// 51px/动作列宽21右锚x92（未传默认仍72/0）；悬停、移出、聚焦均不收起，
// 步进按钮仍可点击，controls=false 即使同时传仍完全隐藏。
func TestUIUXNumberInputHandleVisibleOption(t *testing.T) {
	loc := ant.DefaultLocale()
	setup := func(t *testing.T, opts ...ant.ControlOption) (*ui.Tester, *ui.Signal[float64], ui.Rect, ui.AccessInfo, ui.AccessInfo) {
		t.Helper()
		v := ui.NewSignal(3.0)
		all := []ant.ControlOption{ant.NumberRange(0, 10), ant.NumberStep(1), ant.AriaLabel("数量")}
		all = append(all, opts...)
		tt := ui.NewTester(func() {
			ant.Apply(ant.Light())
			ui.Column().Style(s.Padding(24)).Children(func() {
				ant.NumberInput(v, all...)
			})
		}, 360, 180)
		tt.SetLocale("zh-Hans")
		tt.Frame()
		tt.Frame()
		input, ok := tt.Find("数量")
		if !ok {
			t.Fatal("找不到 NumberInput 输入区")
		}
		inc, hasInc := tt.AccessByRole(ui.RoleButton, loc.NumberIncrease)
		dec, hasDec := tt.AccessByRole(ui.RoleButton, loc.NumberDecrease)
		if hasInc != hasDec {
			t.Fatalf("步进按钮应成对出现：inc=%v dec=%v", hasInc, hasDec)
		}
		return tt, v, input, inc, dec
	}

	t.Run("default-auto-unchanged", func(t *testing.T) {
		tt, _, input, inc, dec := setup(t)
		defer tt.Close()
		if inc.Name != loc.NumberIncrease || dec.Name != loc.NumberDecrease {
			t.Fatalf("默认 auto 静止时仍应有无障碍步进按钮：inc=%q dec=%q", inc.Name, dec.Name)
		}
		if input.W != 72 || inc.Bounds.W != 0 || dec.Bounds.W != 0 {
			t.Fatalf("默认 auto 初始应隐藏动作列、输入区满72：input=%+v inc=%+v dec=%+v", input, inc.Bounds, dec.Bounds)
		}
		if tt.Animating() || tt.FrameRequested() {
			t.Fatal("默认 auto 初始静态不应请求帧")
		}
		tt.MoveTo(input.Center())
		tt.Frame()
		tt.Advance(240 * time.Millisecond)
		tt.Frame()
		input, _ = tt.Find("数量")
		inc, _ = tt.AccessByRole(ui.RoleButton, loc.NumberIncrease)
		if input.W != 51 || inc.Bounds.W != 21 || inc.Bounds.X != 92 {
			t.Fatalf("未传选项悬停停稳仍应 51/动作列宽21/x92：input=%+v inc=%+v", input, inc.Bounds)
		}
		tt.MoveTo(ui.Point{X: 4, Y: 4})
		tt.Frame()
		tt.Advance(240 * time.Millisecond)
		tt.Frame()
		input, _ = tt.Find("数量")
		inc, _ = tt.AccessByRole(ui.RoleButton, loc.NumberIncrease)
		if input.W != 72 || inc.Bounds.W != 0 {
			t.Fatalf("未传选项移出后应收回72/0：input=%+v inc=%+v", input, inc.Bounds)
		}
	})

	t.Run("always-visible", func(t *testing.T) {
		tt, v, input, inc, dec := setup(t, ant.NumberInputHandleVisible())
		defer tt.Close()
		if inc.Name != loc.NumberIncrease || dec.Name != loc.NumberDecrease {
			t.Fatalf("常显时应有无障碍步进按钮：inc=%q dec=%q", inc.Name, dec.Name)
		}
		if input.W != 51 {
			t.Fatalf("常显初始输入区宽=%.3f，want 51（从初始就让位给动作列）", input.W)
		}
		if inc.Bounds.W != 21 || dec.Bounds.W != 21 || inc.Bounds.X != 92 || dec.Bounds.X != 92 {
			t.Fatalf("常显初始动作列应宽21右锚x92：inc=%+v dec=%+v", inc.Bounds, dec.Bounds)
		}
		upInk := uiuxNumberInputActionsInk(tt.Image(), inc.Bounds)
		downInk := uiuxNumberInputActionsInk(tt.Image(), dec.Bounds)
		if upInk >= 765 || downInk >= 765 {
			t.Fatalf("常显初始动作列应已可辨（非全白）：upInk=%d downInk=%d", upInk, downInk)
		}
		if tt.Animating() || tt.FrameRequested() {
			t.Fatal("handleVisible=true 是静态 token，初始常显不应请求展开动画帧")
		}

		// hover 输入区不应再把列从收拢态展开（它初始已是最终宽/不透明）。
		tt.MoveTo(input.Center())
		tt.Frame()
		tt.Advance(240 * time.Millisecond)
		tt.Frame()
		input, _ = tt.Find("数量")
		inc, _ = tt.AccessByRole(ui.RoleButton, loc.NumberIncrease)
		dec, _ = tt.AccessByRole(ui.RoleButton, loc.NumberDecrease)
		if input.W != 51 || inc.Bounds.W != 21 || dec.Bounds.W != 21 || inc.Bounds.X != 92 || dec.Bounds.X != 92 {
			t.Fatalf("常显 hover 停稳后尺寸应不变：input=%+v inc=%+v dec=%+v", input, inc.Bounds, dec.Bounds)
		}
		if tt.Animating() || tt.FrameRequested() {
			t.Fatalf("常显 hover 停稳后不应继续请求帧")
		}

		// 指针离开：常显不能退回0宽；图标仍完整可见。
		tt.MoveTo(ui.Point{X: 4, Y: 4})
		tt.Frame()
		tt.Advance(240 * time.Millisecond)
		tt.Frame()
		input, _ = tt.Find("数量")
		inc, _ = tt.AccessByRole(ui.RoleButton, loc.NumberIncrease)
		dec, _ = tt.AccessByRole(ui.RoleButton, loc.NumberDecrease)
		if input.W != 51 || inc.Bounds.W != 21 || dec.Bounds.W != 21 || inc.Bounds.X != 92 || dec.Bounds.X != 92 {
			t.Fatalf("常显移出停稳后不应收回：input=%+v inc=%+v dec=%+v", input, inc.Bounds, dec.Bounds)
		}
		if ink := uiuxNumberInputActionsInk(tt.Image(), inc.Bounds); ink >= 765 {
			t.Fatalf("常显移出后增加按钮图标消失：minRGBSum=%d", ink)
		}
		if ink := uiuxNumberInputActionsInk(tt.Image(), dec.Bounds); ink >= 765 {
			t.Fatalf("常显移出后减少按钮图标消失：minRGBSum=%d", ink)
		}
		if tt.Animating() || tt.FrameRequested() {
			t.Fatalf("常显移出停稳后不应继续请求帧")
		}

		// 输入区聚焦（指针仍在外面）：常显不变，键盘仍可步进。
		if err := tt.Focus("数量"); err != nil {
			t.Fatalf("聚焦 NumberInput 失败：%v", err)
		}
		tt.Frame()
		tt.Advance(240 * time.Millisecond)
		tt.Frame()
		input, _ = tt.Find("数量")
		inc, _ = tt.AccessByRole(ui.RoleButton, loc.NumberIncrease)
		if input.W != 51 || inc.Bounds.W != 21 || inc.Bounds.X != 92 {
			t.Fatalf("常显聚焦停稳后尺寸应不变：input=%+v inc=%+v", input, inc.Bounds)
		}
		tt.Key(0, ui.KeyUp)
		tt.Frame()
		if v.Get() != 4 {
			t.Fatalf("常显聚焦后键盘 ↑ 应 3→4，实际 %.1f", v.Get())
		}

		// 常显按钮可直接点击步进（不再依赖先 hover 出列）。
		tt.MoveTo(ui.Point{X: inc.Bounds.X + inc.Bounds.W/2, Y: inc.Bounds.Y + inc.Bounds.H/2})
		tt.Frame()
		tt.Advance(240 * time.Millisecond)
		tt.Frame()
		inc, _ = tt.AccessByRole(ui.RoleButton, loc.NumberIncrease)
		tt.ClickAt(inc.Bounds.Center())
		tt.Frame()
		tt.Advance(240 * time.Millisecond)
		tt.Frame()
		if v.Get() != 5 {
			t.Fatalf("点击常显增加按钮应 4→5，实际 %.1f", v.Get())
		}
	})

	t.Run("controls-false-wins", func(t *testing.T) {
		tt, _, input, _, _ := setup(t, ant.NumberInputHandleVisible(), ant.NumberInputControls(false))
		defer tt.Close()
		if input.W != 66 {
			t.Fatalf("controls=false 同时常显时输入区应满66，got %.1f", input.W)
		}
		if got := ux3AllNamed(tt, loc.NumberIncrease); len(got) != 0 {
			t.Fatalf("controls=false 时 token 常显不应凭空渲染增加按钮：%+v", got)
		}
		if got := ux3AllNamed(tt, loc.NumberDecrease); len(got) != 0 {
			t.Fatalf("controls=false 时 token 常显不应凭空渲染减少按钮：%+v", got)
		}
		if tt.Animating() || tt.FrameRequested() {
			t.Fatal("controls=false 初始静态不应请求帧")
		}
		tt.MoveTo(input.Center())
		tt.Frame()
		tt.Advance(240 * time.Millisecond)
		tt.Frame()
		input, _ = tt.Find("数量")
		if input.W != 66 {
			t.Fatalf("controls=false 悬停后输入区应仍66，got %.1f", input.W)
		}
		if got := ux3AllNamed(tt, loc.NumberIncrease); len(got) != 0 {
			t.Fatalf("controls=false 悬停后不应出现增加按钮：%+v", got)
		}
	})

	t.Run("disabled-readonly-win", func(t *testing.T) {
		for _, tc := range []struct {
			name string
			opt  ant.ControlOption
		}{
			{"disabled", ant.Disabled(true)},
			{"readonly", ant.InputReadOnly()},
		} {
			t.Run(tc.name, func(t *testing.T) {
				tt, _, input, _, _ := setup(t, ant.NumberInputHandleVisible(), tc.opt)
				defer tt.Close()
				if input.W != 66 {
					t.Fatalf("%s + token常显时输入区应满66，got %.1f", tc.name, input.W)
				}
				if got := ux3AllNamed(tt, loc.NumberIncrease); len(got) != 0 {
					t.Fatalf("%s + token常显不应渲染增加按钮：%+v", tc.name, got)
				}
				if got := ux3AllNamed(tt, loc.NumberDecrease); len(got) != 0 {
					t.Fatalf("%s + token常显不应渲染减少按钮：%+v", tc.name, got)
				}
				tt.MoveTo(input.Center())
				tt.Frame()
				tt.Advance(240 * time.Millisecond)
				tt.Frame()
				input, _ = tt.Find("数量")
				if input.W != 66 {
					t.Fatalf("%s + token常显悬停后输入区应仍66，got %.1f", tc.name, input.W)
				}
				if got := ux3AllNamed(tt, loc.NumberIncrease); len(got) != 0 {
					t.Fatalf("%s + token常显悬停后不应出现增加按钮：%+v", tc.name, got)
				}
			})
		}
	})
}
