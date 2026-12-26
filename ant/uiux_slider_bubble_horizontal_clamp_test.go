package ant_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
)

// TestUIUXSliderValueBubbleClampsHorizontally：antd Tooltip 默认
// autoAdjustOverflow=true（tooltip/index.js:39-43）；_util/placements.js:13-35
// 的 top 溢出让 rc-trigger 用数值 shiftX 水平避让并 adjustY；rc-trigger
// @rc-component/trigger 3.10.1 useAlign.js:414-428 会把弹出的左右缘夹进
// 可视区。SliderTooltip 复用该 Tooltip。
// Round142 只补了垂直翻转，窗口左右边缘仍会裁气泡：旧探针 480×140 Light，
// 顶部留白40，Slider 满宽480，数值0/100 时暗部 bbox 触边宽度分别仅17/24；
// 改为两位数值 10/54/99 后，居中气泡宽31，左右端被裁到约21而变窄。
// 修后 sliderValueBubble 拿到窗口内容宽度，把 b.X 夹在 [0, viewport-bw]，
// 左/中/右同宽文字的气泡暗部 bbox 应等宽并完整留在窗口内；RangeSlider 的
// 低/高柄气泡同样完整。像素阈值/采样与既有 btnUXDarkPixels 一致（<120）。
func TestUIUXSliderValueBubbleClampsHorizontally(t *testing.T) {
	const windowW = 480
	darkX := func(tt *ui.Tester, r ui.Rect) (int, int) {
		img := btnUXSnap(tt)
		minX, maxX := 100000, -1
		// 顶部留白40，气泡在滑轨上方；限制 y<元素顶边可排除手柄/焦点环。
		for y := 0; y < int(r.Y); y++ {
			for x := 0; x < img.Bounds().Dx(); x++ {
				p := img.RGBAAt(x, y)
				if p.R < 120 && p.G < 120 && p.B < 120 {
					minX, maxX = min(minX, x), max(maxX, x)
				}
			}
		}
		return minX, maxX
	}
	singleWidth := func(t *testing.T, v float64) (int, int, int) {
		t.Helper()
		val := ui.NewSignal(v)
		tt := ui.NewTester(func() {
			ant.Apply(ant.Light())
			ui.Column().Style(s.Width(s.Fill), s.Padding(40, 0, 0, 0)).Children(func() {
				ant.Slider(val, ant.NumberRange(10, 99), ant.AriaLabel("音量")).Style(s.Width(s.Fill))
			})
		}, windowW, 140)
		defer tt.Close()
		tt.SetLocale("zh-Hans")
		tt.Frame()
		r, _ := tt.Find("音量")
		tt.Key(0, ui.KeyTab)
		btnUXSettle(tt)
		if !tt.Focused("音量") {
			t.Fatal("Tab 未聚焦 Slider")
		}
		lo, hi := darkX(tt, r)
		return lo, hi, hi - lo + 1
	}

	centerLo, centerHi, centerW := singleWidth(t, 54)
	if centerLo < 2 || centerHi > windowW-3 {
		t.Fatalf("居中值54气泡应完整位于窗口内部：%d..%d", centerLo, centerHi)
	}
	if centerW < 20 {
		t.Fatalf("居中气泡宽=%d，异常不足以比较", centerW)
	}
	for _, tc := range []struct {
		name string
		v    float64
	}{
		{"left-edge-value-10", 10},
		{"right-edge-value-99", 99},
	} {
		t.Run(tc.name, func(t *testing.T) {
			lo, hi, w := singleWidth(t, tc.v)
			if lo < 0 || hi >= windowW {
				t.Errorf("value %.0f 气泡 bbox=%d..%d 越出窗口 0..%d", tc.v, lo, hi, windowW-1)
			}
			// 10/54/99 同为两位数；修复后气泡宽度应相同，边缘被裁会显著变窄。
			if fbuxAbs(float32(w-centerW)) > 2 {
				t.Errorf("value %.0f 气泡暗部宽=%d，居中基准=%d；应等宽（旧态被窗口边缘裁窄）", tc.v, w, centerW)
			}
		})
	}

	t.Run("range-slider-both-handles-inside-window", func(t *testing.T) {
		loVal, hiVal := ui.NewSignal(10.0), ui.NewSignal(99.0)
		tt := ui.NewTester(func() {
			ant.Apply(ant.Light())
			ui.Column().Style(s.Width(s.Fill), s.Padding(40, 0, 0, 0)).Children(func() {
				ant.RangeSlider(loVal, hiVal, ant.NumberRange(10, 99), ant.AriaLabel("范围")).Style(s.Width(s.Fill))
			})
		}, windowW, 140)
		defer tt.Close()
		tt.SetLocale("zh-Hans")
		tt.Frame()
		r, _ := tt.Find("范围")
		tt.Key(0, ui.KeyTab)
		btnUXSettle(tt)
		lo, hi := darkX(tt, r)
		if w := hi - lo + 1; fbuxAbs(float32(w-centerW)) > 2 {
			t.Errorf("RangeSlider 低柄(10)气泡宽=%d，基准=%d；左缘被裁", w, centerW)
		}
		tt.Key(0, ui.KeyTab)
		btnUXSettle(tt)
		lo, hi = darkX(tt, r)
		if w := hi - lo + 1; fbuxAbs(float32(w-centerW)) > 2 {
			t.Errorf("RangeSlider 高柄(99)气泡宽=%d，基准=%d；右缘被裁", w, centerW)
		}
	})

	t.Run("resize-reclamps-bubble-to-new-window", func(t *testing.T) {
		val := ui.NewSignal(99.0)
		tt := ui.NewTester(func() {
			ant.Apply(ant.Light())
			ui.Column().Style(s.Width(s.Fill), s.Padding(40, 0, 0, 0)).Children(func() {
				ant.Slider(val, ant.NumberRange(10, 99), ant.AriaLabel("音量")).Style(s.Width(s.Fill))
			})
		}, windowW, 140)
		defer tt.Close()
		tt.SetLocale("zh-Hans")
		tt.Frame()
		tt.Key(0, ui.KeyTab)
		btnUXSettle(tt)
		tt.Resize(420, 140)
		tt.Frame()
		btnUXSettle(tt)
		r, ok := tt.Find("音量")
		if !ok {
			t.Fatal("缩窗后找不到 Slider")
		}
		lo, hi := darkX(tt, r)
		if lo < 0 || hi >= 420 {
			t.Errorf("缩窗到420后气泡 bbox=%d..%d 越出窗口", lo, hi)
		}
		if w := hi - lo + 1; fbuxAbs(float32(w-centerW)) > 2 {
			t.Errorf("缩窗到420后气泡宽=%d，完整基准=%d；未按新窗口宽度重新夹取", w, centerW)
		}
	})
}
