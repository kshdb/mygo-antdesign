package antmobile

import (
	"math"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// TestUIUXMobileDropdownAnchorPressedOpacity：antd-mobile 5.43.0
// dropdown.css:41-43 的 `.adm-dropdown-item-title:active { opacity:.7 }`，
// 没有 transition，按下即变、松开即回。本地 Dropdown(open, anchor, ...)
// 的 anchor 是调用方提供的内容：旧实现只有透明 Box 包装，按下纯文本
// 锚点采样 (51,51,51) 按住前后与松手都不变、Animating=false。
// 现为 anchorHost 建立 Group，组内一层 Box 用 GroupPressed(Opacity(.7))；
// MyGo 的 GroupPressed 只施加在组内依赖元素上，所以不能写在 Group 自身。
// 交互由 anchor 自身提供（常用 Button）；下面用主色实底 Button 对照同一
// 屏中独立 Button 的 Pressed 色，0.7 透明叠层在白底上应精确合成预测色。
func TestUIUXMobileDropdownAnchorPressedOpacity(t *testing.T) {
	open := ui.NewSignal(false)
	tt := ui.NewTester(func() {
		Apply(Light())
		ui.Column().Style(s.Padding(24), s.Gap(12)).Children(func() {
			Dropdown(open, func() {
				Button("筛选", ButtonColor(ColorPrimary))
			}, DropdownOptions([]string{"全部", "进行中"}))
			Button("独立", ButtonColor(ColorPrimary))
		})
	}, 390, 200)
	defer tt.Close()
	tt.Frame()
	anchor, ok := tt.Find("筛选")
	if !ok {
		t.Fatal("找不到 Dropdown Button 锚点")
	}
	standalone, ok := tt.Find("独立")
	if !ok {
		t.Fatal("找不到独立对照 Button")
	}
	pixel := func(r ui.Rect) [3]int {
		p := tt.Image().RGBAAt(int(r.X)+8, int(r.Y+r.H/2))
		return [3]int{int(p.R), int(p.G), int(p.B)}
	}
	before := pixel(anchor)
	if before != [3]int{22, 119, 255} {
		t.Fatalf("主色 Button 初始应为 (22,119,255)，实际 %v", before)
	}
	if tt.Animating() {
		t.Fatal("静止 Dropdown 锚点不应在过渡")
	}

	tt.PressButton(anchor.Center(), 0, 1)
	if !tt.Animating() {
		t.Fatal("按下锚点应驱动 Button 自身按压过渡")
	}
	tt.Frame() // 与独立 Button 同处按下第2帧
	ap := pixel(anchor)
	ar, ag, ab := ap[0], ap[1], ap[2]
	if ar <= 60 || ag < 140 || ab < 240 {
		t.Fatalf("锚点按下应叠加 .7 透明而变浅，实际 (%d,%d,%d)", ar, ag, ab)
	}
	tt.ReleaseButton(anchor.Center(), 0)
	tt.MoveTo(ui.Point{X: 5, Y: 5})
	tt.Advance(500 * time.Millisecond)
	if got := pixel(anchor); got != before {
		t.Errorf("松开并移开后锚点应恢复主色，实际 %v want %v", got, before)
	}

	tt.PressButton(standalone.Center(), 0, 1)
	tt.Frame() // 同处按下第2帧，取独立 Button 自己的 Pressed 色（无父层 .7）
	sp := pixel(standalone)
	sr, sg, sb := sp[0], sp[1], sp[2]
	tt.ReleaseButton(standalone.Center(), 0)
	if float64(sr) > 100 || float64(sg) < 80 || float64(sb) < 120 {
		t.Fatalf("独立 Button 的 Pressed 对照色异常：(%d,%d,%d)", sr, sg, sb)
	}
	// GroupPressed 的 .7 透明度把已按压的 Button 色与白底合成；逐通道允许
	// 1 级 8-bit 取整误差，明显排除“只有 Button 自身 Pressed、没有父层”.
	for _, tc := range []struct {
		name    string
		got     int
		pressed int
	}{
		{"R", ar, sr},
		{"G", ag, sg},
		{"B", ab, sb},
	} {
		want := int(math.Round(0.7*float64(tc.pressed) + 0.3*255))
		if absInt(tc.got-want) > 1 {
			t.Errorf("锚点按下 %s=%d，want round(.7×独立按下%d + .3×255)=%d", tc.name, tc.got, tc.pressed, want)
		}
	}
}

func absInt(v int) int {
	if v < 0 {
		return -v
	}
	return v
}
