package ant_test

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
)

// TestUIUXNumberInputControlsOption：antd 6.7.2 InputNumber 的公开 prop
// controls（默认true，可为false）由 InputNumber.js:43,71-76,120 决定是否
// 渲染步进按钮；mergedControls=false（含显式关闭、disabled、readonly）时
// root 加 `without-controls`，suffix 不再预留 handleVisibleWidth。本地新增
// NumberInputControls(bool) 对齐这个公共开关：true/不传保持原 auto 收展，
// false 时完全没有步进列与可访问步进按钮，输入区恢复普通左右内边距并恒宽；
// 但键盘↑/↓步进与 OnChange/信号仍生效（controls 只控制是否显示按钮）。
func TestUIUXNumberInputControlsOption(t *testing.T) {
	for _, tc := range []struct {
		name        string
		opts        []ant.ControlOption
		wantActions bool
		wantIdle    float32
		wantHover   float32
	}{
		{"default", nil, true, 72, 51},
		{"controls-false", []ant.ControlOption{ant.NumberInputControls(false)}, false, 66, 66},
		{"controls-true", []ant.ControlOption{ant.NumberInputControls(true)}, true, 72, 51},
	} {
		t.Run(tc.name, func(t *testing.T) {
			v := ui.NewSignal(3.0)
			tt := ui.NewTester(func() {
				ant.Apply(ant.Light())
				ui.Column().Style(s.Padding(24)).Children(func() {
					opts := []ant.ControlOption{ant.NumberRange(0, 10), ant.NumberStep(1), ant.AriaLabel("数量")}
					opts = append(opts, tc.opts...)
					ant.NumberInput(v, opts...)
				})
			}, 360, 180)
			defer tt.Close()
			tt.SetLocale("zh-Hans")
			tt.Frame()
			tt.Frame()
			input, ok := tt.Find("数量")
			if !ok {
				t.Fatal("找不到 NumberInput 输入区")
			}
			hasActions := func() bool {
				inc, hasInc := tt.AccessByRole(ui.RoleButton, ant.DefaultLocale().NumberIncrease)
				dec, hasDec := tt.AccessByRole(ui.RoleButton, ant.DefaultLocale().NumberDecrease)
				if hasInc || hasDec {
					if !hasInc || !hasDec {
						t.Fatalf("步进按钮应成对出现：inc=%v dec=%v", hasInc, hasDec)
					}
					if inc.Bounds.W != dec.Bounds.W {
						t.Fatalf("上下步进按钮应同宽：inc=%+v dec=%+v", inc.Bounds, dec.Bounds)
					}
					return true
				}
				return false
			}
			if input.W != tc.wantIdle {
				t.Fatalf("初始输入区宽=%.1f，want %.1f", input.W, tc.wantIdle)
			}
			if got := hasActions(); got != tc.wantActions {
				t.Fatalf("初始有步进按钮=%v，want %v", got, tc.wantActions)
			}
			if tt.Animating() || tt.FrameRequested() {
				t.Fatal("初始静态不应请求动画帧")
			}

			tt.MoveTo(input.Center())
			if afterMove, _ := tt.Find("数量"); afterMove.W != tc.wantIdle {
				t.Fatalf("MoveTo 当帧输入区被提前改变：宽=%.1f，want %.1f", afterMove.W, tc.wantIdle)
			}
			tt.Frame()
			tt.Advance(240 * time.Millisecond)
			input, _ = tt.Find("数量")
			if input.W != tc.wantHover {
				t.Fatalf("hover 停稳输入区宽=%.1f，want %.1f", input.W, tc.wantHover)
			}
			if got := hasActions(); got != tc.wantActions {
				t.Fatalf("hover 停稳有步进按钮=%v，want %v", got, tc.wantActions)
			}
			if tt.Animating() || tt.FrameRequested() {
				t.Fatal("hover 停稳后不应继续请求帧")
			}
			if tc.wantActions {
				return
			}

			// controls=false：无按钮且不收展；边框 hover/focus 色仍正常过渡。
			tt.MoveTo(ui.Point{X: 4, Y: 4})
			tt.Advance(400 * time.Millisecond)
			if got := hasActions(); got {
				t.Fatal("controls=false 移出后不应凭空出现步进按钮")
			}
			if err := tt.Focus("数量"); err != nil {
				t.Fatalf("聚焦 NumberInput 失败：%v", err)
			}
			tt.Frame()
			tt.Advance(240 * time.Millisecond)
			input, _ = tt.Find("数量")
			if input.W != tc.wantIdle {
				t.Fatalf("controls=false 聚焦后输入区应恒宽 %.1f，got %.1f", tc.wantIdle, input.W)
			}
			if got := hasActions(); got {
				t.Fatal("controls=false 聚焦后仍不应渲染步进按钮")
			}
			if tt.Animating() || tt.FrameRequested() {
				t.Fatal("controls=false 聚焦色过渡停稳后不应继续请求帧")
			}
			tt.Key(0, ui.KeyUp)
			if v.Get() != 4 {
				t.Fatalf("controls=false 键盘 ↑ 仍应步进 3→4，got %.1f", v.Get())
			}
			tt.Key(0, ui.KeyDown)
			tt.Key(0, ui.KeyDown)
			if v.Get() != 2 {
				t.Fatalf("controls=false 键盘 ↓↓ 仍应步进 4→2，got %.1f", v.Get())
			}
		})
	}
}
