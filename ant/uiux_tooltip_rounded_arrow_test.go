package ant_test

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
)

// TestUIUXTooltipRoundedArrow：antd 6.7.2 tooltip/style/index.js:105-107 的
// 箭头走 getArrowStyle(..., arrowShadow:false)，几何来自 style/roundedArrow.js
// 的 getArrowToken/genRoundedArrow：sizePopupArrow=16，左右外弧 radius4、
// 尖端弧 radius2，基线宽16、尖端顶在基线上方5.515px。旧本地是12×5尖三角。
//
// 本地 DrawOver 用 Path 复刻，不占文本布局；气泡顶部/底部分别测向上/向下
// 翻转。按 RGB和<450 的暗部逐行量宽度：圆弧尖端比旧三角更钝（第二行宽4）;
// 向上时可见最宽达10，向下时贴着气泡的可见行宽9并逐行收窄到3，到按钮前停。
func TestUIUXTooltipRoundedArrow(t *testing.T) {
	for _, tc := range []struct {
		name      string
		nearEnd   bool
		pointsUp  bool
		wantWidth []int
	}{
		{"bubble-below-anchor-points-up", false, true, []int{1, 4, 6, 8, 10}},
		{"bubble-above-anchor-points-down", true, false, []int{9, 7, 5, 3}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tt := ui.NewTester(func() {
				ant.Apply(ant.Light())
				col := ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(24))
				if tc.nearEnd {
					col.Style(s.Justify(s.End))
				}
				col.Children(func() {
					ant.Tooltip("删除后不可恢复", func() { ant.Button("删除", ant.Danger()) })
				})
			}, 420, 300)
			defer tt.Close()
			tt.SetLocale("zh-Hans")
			tt.Frame()
			tt.Frame()
			btn, ok := fbuxAccessNamed(tt, "删除")
			if !ok {
				t.Fatal("找不到 Tooltip 锚点")
			}
			tt.MoveTo(btn.Bounds.Center())
			tt.Frame()
			tt.Advance(800 * time.Millisecond)
			tt.Frame()
			tt.Frame()
			text, ok := tt.Find("删除后不可恢复")
			if !ok {
				t.Fatal("Tooltip 未显示")
			}
			cx := int(btn.Bounds.X + btn.Bounds.W/2)
			// 气泡：上下 padding 6；文字顶上方 6 是气泡顶，文字底下方 6 是气泡底。
			tipTop := text.Y - 6
			bubbleBottom := text.Y + text.H + 6
			from, to := int(tipTop)-8, int(tipTop)-1
			if !tc.pointsUp {
				from, to = int(bubbleBottom), int(btn.Bounds.Y)-1
			}
			var widths []int
			for y := from; y <= to; y++ {
				lo, hi, dark := 9999, -1, 0
				for x := cx - 16; x <= cx+16; x++ {
					p := tt.Image().RGBAAt(x, y)
					if int(p.R)+int(p.G)+int(p.B) < 450 {
						dark++
						if x < lo {
							lo = x
						}
						if x > hi {
							hi = x
						}
					}
				}
				if dark == 0 {
					continue
				}
				widths = append(widths, dark)
				mid := float32(lo+hi) / 2
				if mid < float32(cx)-1.5 || mid > float32(cx)+1.5 {
					t.Errorf("箭头行 y=%d 未居中：暗部 x=%d..%d 中心=%.1f，锚点cx=%d", y, lo, hi, mid, cx)
				}
			}
			if len(widths) != len(tc.wantWidth) {
				t.Fatalf("箭头可见暗宽行=%v，want %v", widths, tc.wantWidth)
			}
			for i := range widths {
				if widths[i] != tc.wantWidth[i] {
					t.Fatalf("圆角楔形逐行宽=%v，want %v（旧尖三角不满足圆角尖端/宽楔）", widths, tc.wantWidth)
				}
			}
			if tc.pointsUp {
				// 旧12×5三角在气泡外最宽只约9；新16×5.515圆角楔可达10。
				if widths[len(widths)-1] < 10 {
					t.Fatalf("向上箭头可见最宽=%d，want ≥10（圆角楔形宽16）", widths[len(widths)-1])
				}
			} else {
				// 尖端不得伸到锚点按钮的顶边行上。
				for x := cx - 16; x <= cx+16; x++ {
					p := tt.Image().RGBAAt(x, int(btn.Bounds.Y))
					if int(p.R)+int(p.G)+int(p.B) < 450 {
						t.Fatalf("向下箭头的尖端触到按钮顶边：x=%d pixel=%v", x, p)
					}
				}
			}
		})
	}
}
