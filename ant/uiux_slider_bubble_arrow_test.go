package ant_test

import (
	"image"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
)

type sliderArrowRow struct {
	y, lo, hi, n int
}

// sliderArrowDarkRows 按行统计整窗 RGB 三通道都 <120 的暗像素；与既有气泡
// 像素断言同一阈值，用来识别反色气泡本体与伸出的箭头。
func sliderArrowDarkRows(img *image.RGBA) []sliderArrowRow {
	rows := make([]sliderArrowRow, img.Bounds().Dy())
	for y := range rows {
		row := sliderArrowRow{y: y, lo: 1 << 30, hi: -1}
		for x := 0; x < img.Bounds().Dx(); x++ {
			p := img.RGBAAt(x, y)
			if p.R < 120 && p.G < 120 && p.B < 120 {
				row.lo, row.hi = min(row.lo, x), max(row.hi, x)
				row.n++
			}
		}
		rows[y] = row
	}
	return rows
}

// checkSliderArrowTail 检查圆角16px楔形箭头的可见尾部：朝下为4行等差2
// （9,7,5,3 或因亚像素位置 10,8,6,4），朝上为4行 3,5,7,9。旧的12×5尖三角
// 朝下只有 8,6,3,1 一类非等差剖面、朝上5行，不能满足此圆弧规范。
func checkSliderArrowTail(t *testing.T, tail []sliderArrowRow, pointsUp bool) {
	t.Helper()
	if len(tail) != 4 {
		t.Fatalf("圆角楔形箭头可见尾部应为4个像素行，实际%d行：%+v", len(tail), tail)
	}
	for i := 1; i < len(tail); i++ {
		prev, cur := tail[i-1].n, tail[i].n
		if pointsUp {
			if cur < prev {
				t.Errorf("朝上箭头从上到下宽度应递增：第%d行 %d → 第%d行 %d", i-1, prev, i, cur)
			}
		} else if cur > prev {
			t.Errorf("朝下箭头从上到下宽度应递减：第%d行 %d → 第%d行 %d", i-1, prev, i, cur)
		}
		delta := prev - cur
		if pointsUp {
			delta = -delta
		}
		if delta != 2 {
			t.Errorf("圆角楔形逐行宽应等差2：第%d行 %d → 第%d行 %d，samples=%+v", i-1, prev, i, cur, tail)
		}
	}
	if pointsUp {
		if tail[0].n < 3 || tail[0].n > 4 || tail[len(tail)-1].n < 9 || tail[len(tail)-1].n > 10 {
			t.Errorf("朝上圆角楔形宽度应约3→9/10：%+v", tail)
		}
	} else {
		if tail[0].n < 9 || tail[0].n > 10 || tail[len(tail)-1].n < 3 || tail[len(tail)-1].n > 4 {
			t.Errorf("朝下圆角楔形宽度应约9/10→3/4：%+v", tail)
		}
	}
}

func checkSliderArrowCentered(t *testing.T, tail []sliderArrowRow, cx int) {
	t.Helper()
	for _, row := range tail {
		mid := float32(row.lo+row.hi) / 2
		if fbuxAbs(mid-float32(cx)) > 1.5 {
			t.Errorf("箭头行 y=%d 中心 %.1f 偏离手柄中心 %d：暗部 x=%d..%d", row.y, mid, cx, row.lo, row.hi)
		}
	}
}

// TestUIUXSliderValueBubbleArrow：antd Tooltip 的 useMergedArrow 默认 show=true
// （ant/tooltip 默认提供箭头），SliderTooltip 直接渲染 Tooltip 且未关闭箭头。
// 本地气泡在 DrawOver 中无箭头，旧探针 480×140 Light / PaddingTop40 / Slider
// 满宽480 / 值54：气泡暗部到 y35，手柄从 y44 起，之间 y36..43 完全空白。
// 修后沿用仓库 Tooltip 的 antd 圆角16px楔形（外弧4/尖弧2），反色填充且不占
// 文本布局；正常态朝下，窗口顶部翻转到下方时朝上，并在气泡被左右夹取后仍把
// 箭头夹在气泡边缘内。
func TestUIUXSliderValueBubbleArrow(t *testing.T) {
	const windowW = 480
	rowsBelowBody := func(t *testing.T, rows []sliderArrowRow, rootY, maxN int) []sliderArrowRow {
		t.Helper()
		bodyEnd := -1
		for y := 0; y < rootY; y++ {
			if rows[y].n*2 >= maxN {
				bodyEnd = y
			}
		}
		if bodyEnd < 0 {
			t.Fatal("找不到气泡本体末行")
		}
		var tail []sliderArrowRow
		for y := bodyEnd + 1; y < rootY; y++ {
			if rows[y].n == 0 {
				break
			}
			tail = append(tail, rows[y])
		}
		return tail
	}
	maxDark := func(rows []sliderArrowRow) int {
		m := 0
		for _, row := range rows {
			m = max(m, row.n)
		}
		return m
	}

	t.Run("single-slider-arrow-points-down-at-handle", func(t *testing.T) {
		val := ui.NewSignal(54.0)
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
		rows := sliderArrowDarkRows(btnUXSnap(tt))
		tail := rowsBelowBody(t, rows, int(r.Y), maxDark(rows))
		checkSliderArrowTail(t, tail, false)
		cx := int(r.X + 5 + (r.W-10)*(54-10)/(99-10))
		checkSliderArrowCentered(t, tail, cx)
	})

	t.Run("range-slider-clamped-edges-keep-down-arrows-inside-bubble", func(t *testing.T) {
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
		for _, which := range []string{"low-edge-10", "high-edge-99"} {
			t.Run(which, func(t *testing.T) {
				tt.Key(0, ui.KeyTab)
				btnUXSettle(tt)
				rows := sliderArrowDarkRows(btnUXSnap(tt))
				maxN := maxDark(rows)
				tail := rowsBelowBody(t, rows, int(r.Y), maxN)
				checkSliderArrowTail(t, tail, false)
				bodyLo, bodyHi := 1<<30, -1
				for y := 0; y < int(r.Y); y++ {
					if rows[y].n*2 >= maxN {
						bodyLo, bodyHi = min(bodyLo, rows[y].lo), max(bodyHi, rows[y].hi)
					}
				}
				for _, row := range tail {
					if row.lo < bodyLo || row.hi > bodyHi {
						t.Errorf("边缘夹取后箭头 y=%d 暗部 x=%d..%d 越出气泡 x=%d..%d", row.y, row.lo, row.hi, bodyLo, bodyHi)
					}
				}
			})
		}
	})

	t.Run("flipped-bubble-at-window-top-arrow-points-up", func(t *testing.T) {
		val := ui.NewSignal(54.0)
		tt := ui.NewTester(func() {
			ant.Apply(ant.Light())
			ui.Column().Style(s.Width(s.Fill)).Children(func() {
				ant.Slider(val, ant.NumberRange(10, 99), ant.AriaLabel("音量")).Style(s.Width(s.Fill))
			})
		}, windowW, 140)
		defer tt.Close()
		tt.SetLocale("zh-Hans")
		tt.Frame()
		r, _ := tt.Find("音量")
		tt.Key(0, ui.KeyTab)
		btnUXSettle(tt)
		rows := sliderArrowDarkRows(btnUXSnap(tt))
		maxN := maxDark(rows)
		bodyStart := -1
		for y, row := range rows {
			if row.n*2 >= maxN {
				bodyStart = y
				break
			}
		}
		if bodyStart < 0 {
			t.Fatal("找不到翻转后的气泡本体首行")
		}
		var tail []sliderArrowRow
		for y := bodyStart - 1; y >= 0; y-- {
			if rows[y].n == 0 {
				break
			}
			tail = append(tail, rows[y])
		}
		// 上面是自下而上收集，反转为画面从上到下，宽度应逐行递增到气泡底边。
		for i, j := 0, len(tail)-1; i < j; i, j = i+1, j-1 {
			tail[i], tail[j] = tail[j], tail[i]
		}
		checkSliderArrowTail(t, tail, true)
		cx := int(r.X + 5 + (r.W-10)*(54-10)/(99-10))
		checkSliderArrowCentered(t, tail, cx)
	})
}
