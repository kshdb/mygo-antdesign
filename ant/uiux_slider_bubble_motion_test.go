package ant_test

import (
	"image"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
	"github.com/lishuangquan1987/mygo-antdesign/v2/internal"
)

// sliderBubbleSample 读取采样区的最暗 R 通道、RGB<120 暗部横向 bbox 和暗像素数。
// Light 主题背景为255、稳态反色气泡填充为31，灰度渐变的 R 可直接换算透明度
// 进度；首帧半透明时部分边缘像素会高于120，bbox 同时可用于确认整体等比缩放。
func sliderBubbleSample(img *image.RGBA, x0, y0, x1, y1 int) (minR, lo, hi, dark int) {
	minR, lo, hi = 255, 1<<30, -1
	for y := y0; y < y1; y++ {
		for x := x0; x < x1; x++ {
			px := img.RGBAAt(x, y)
			minR = min(minR, int(px.R))
			if px.R < 120 && px.G < 120 && px.B < 120 {
				lo, hi = min(lo, x), max(hi, x)
				dark++
			}
		}
	}
	return minR, lo, hi, dark
}

func checkSliderBubbleCurve(t *testing.T, label string, got, want float64) {
	t.Helper()
	if fbuxAbs(float32(got-want)) > 0.06 {
		t.Errorf("%s 进度=%.3f，want antd %.3f（±.06）", label, got, want)
	}
}

// TestUIUXSliderValueBubbleZoomFastMotion：antd Tooltip 的 zoom-big-fast 为
// 100ms（theme seed motionDurationFast）；zoomBigIn/Out 同步做 scale .8→1 /
// 1→.8 与 opacity 0→1 / 1→0，initZoomMotion 指定入场 motionEaseOutCirc
// (.08,.82,.17,1)、退场 motionEaseInOutCirc (.78,.14,.15,.86)。SliderTooltip
// 直接复用 Tooltip，故值气泡也应如此。旧实现在条件成立/失效的同一帧硬显隐：
// 探针悬停首帧已达稳态暗像素669、移出首帧立即归零。
// 现在由 sliderBubbleProgress 分别驱动两向曲线；Tester.MoveTo/Key 自带一帧
// （+16ms），再显式 Frame 即+32ms。按 Light 灰度换算（背景255、稳态31）：
// 入场 +16ms/.16 →92，对齐 .728；+32ms/.32→56，对齐 .889；首帧暗部 bbox
// 30px 小于稳态32px。退场 +16ms 剩41（余量 .955），逐帧回升到255；只有
// 手柄200ms过渡还在请求帧，故最终以区域归零和 Animating=false 判退场完成。
func TestUIUXSliderValueBubbleZoomFastMotion(t *testing.T) {
	t.Run("single-enter-scales-and-fades-then-leave-reverses", func(t *testing.T) {
		val := ui.NewSignal(30.0)
		tt := ui.NewTester(func() {
			ant.Apply(ant.Light())
			c := ui.Current()
			ui.Column().Style(s.Padding(c.Theme().Space(10)), s.Width(s.Fill)).Children(func() {
				ant.Slider(val, ant.AriaLabel("音量")).Style(s.Width(360))
			})
		}, 480, 190)
		defer tt.Close()
		tt.SetLocale("zh-Hans")
		tt.Frame()
		r, _ := tt.Find("音量")
		cx := int(r.X + 5 + (r.W-10)*0.3)
		cy := r.Y + r.H/2
		x0, y0, x1, y1 := cx-30, int(r.Y-40), cx+30, int(r.Y-10)
		sample := func() (int, int, int, int) {
			return sliderBubbleSample(btnUXSnap(tt), x0, y0, x1, y1)
		}
		beforeR, _, _, beforeDark := sample()
		if beforeDark != 0 || beforeR < 250 {
			t.Fatalf("悬停前采样区应为背景：minR=%d dark=%d", beforeR, beforeDark)
		}
		tt.MoveTo(ui.Point{X: float32(cx), Y: cy}) // 自带+16ms帧
		mid16R, lo16, hi16, _ := sample()
		if !tt.Animating() {
			t.Fatal("悬停首帧应启动气泡100ms过渡")
		}
		tt.Frame() // +32ms
		mid32R, _, _, _ := sample()
		btnUXSettle(tt)
		finalR, loFinal, hiFinal, _ := sample()
		if tt.Animating() || finalR > 100 || finalR >= beforeR-100 {
			t.Fatalf("稳态异常：finalR=%d before=%d Animating=%v", finalR, beforeR, tt.Animating())
		}
		if mid16R <= finalR+20 || mid16R >= beforeR-20 {
			t.Errorf("入场+16ms 应为中间灰，实际 minR=%d（背景%d、稳态%d）", mid16R, beforeR, finalR)
		}
		if mid32R <= finalR {
			t.Errorf("入场+32ms 仍应比稳态浅：mid=%d final=%d", mid32R, finalR)
		}
		checkSliderBubbleCurve(t, "入场+16ms EaseOutCirc(.16)", float64(beforeR-mid16R)/float64(beforeR-finalR), float64(internal.EaseOutCirc(0.16)))
		checkSliderBubbleCurve(t, "入场+32ms EaseOutCirc(.32)", float64(beforeR-mid32R)/float64(beforeR-finalR), float64(internal.EaseOutCirc(0.32)))
		if w16, wf := hi16-lo16+1, hiFinal-loFinal+1; w16 >= wf {
			t.Errorf("入场首帧气泡暗部宽=%d，稳态=%d；未随 zoom-big-fast 从 scale .8 放大", w16, wf)
		}
		tt.MoveTo(ui.Point{X: 5, Y: 5}) // 自带+16ms帧
		exit16R, _, _, _ := sample()
		if !tt.Animating() {
			t.Fatal("移出后应开始气泡退场")
		}
		if exit16R <= finalR+5 || exit16R >= beforeR-20 {
			t.Errorf("退场+16ms 应仍可见中间灰，实际 minR=%d", exit16R)
		}
		checkSliderBubbleCurve(t, "退场+16ms 余量 1−EaseInOutCirc(.16)", float64(beforeR-exit16R)/float64(beforeR-finalR), 1-float64(internal.EaseInOutCirc(0.16)))
		prev := exit16R
		gone := false
		for i := 0; i < 8; i++ { // 到+144ms；退场应在100ms左右结束
			tt.Frame()
			cur, _, _, dark := sample()
			if cur+2 < prev {
				t.Errorf("退场R通道应逐帧回升（越来越浅），上一帧=%d 当前=%d", prev, cur)
			}
			prev = cur
			if cur == beforeR && dark == 0 {
				gone = true
				break
			}
		}
		if !gone {
			t.Errorf("退场在+144ms内未回到纯背景：末采样 minR=%d", prev)
		}
		btnUXSettle(tt)
		settledR, _, _, settledDark := sample()
		if settledR != beforeR || settledDark != 0 || tt.Animating() {
			t.Errorf("退场停稳后应无气泡残留：minR=%d dark=%d Animating=%v", settledR, settledDark, tt.Animating())
		}
	})

	t.Run("range-low-enters-then-crossfades-to-high-knob", func(t *testing.T) {
		loVal, hiVal := ui.NewSignal(20.0), ui.NewSignal(60.0)
		tt := ui.NewTester(func() {
			ant.Apply(ant.Light())
			c := ui.Current()
			ui.Column().Style(s.Padding(c.Theme().Space(10)), s.Width(s.Fill)).Children(func() {
				ant.RangeSlider(loVal, hiVal, ant.AriaLabel("范围")).Style(s.Width(400))
			})
		}, 600, 190)
		defer tt.Close()
		tt.SetLocale("zh-Hans")
		tt.Frame()
		r, _ := tt.Find("范围")
		lowX := int(r.X+5+(r.W-10)*0.2) - 13
		highX := int(r.X+5+(r.W-10)*0.61) - 13 // Right 后高柄值60→61，中心右移
		y := int(r.Y - 20)
		red := func(x int) int { return int(btnUXSnap(tt).RGBAAt(x, y).R) }
		beforeLow, beforeHigh := red(lowX), red(highX)
		if beforeLow < 250 || beforeHigh < 250 {
			t.Fatalf("初始两柄上方应为背景：low=%d high=%d", beforeLow, beforeHigh)
		}
		tt.Key(0, ui.KeyTab) // 自带+16ms帧；低柄进入
		low16 := red(lowX)
		if !tt.Animating() {
			t.Fatal("Tab 聚焦低柄应启动气泡入场")
		}
		tt.Frame() // +32ms
		low32 := red(lowX)
		if highNow := red(highX); highNow != beforeHigh {
			t.Errorf("仅低柄入场时高柄区域不应出现气泡：%d → %d", beforeHigh, highNow)
		}
		btnUXSettle(tt)
		lowFinal := red(lowX)
		if tt.Animating() || lowFinal > 100 {
			t.Fatalf("低柄稳态异常：lowFinal=%d Animating=%v", lowFinal, tt.Animating())
		}
		checkSliderBubbleCurve(t, "Range低柄入场+16ms", float64(beforeLow-low16)/float64(beforeLow-lowFinal), float64(internal.EaseOutCirc(0.16)))
		checkSliderBubbleCurve(t, "Range低柄入场+32ms", float64(beforeLow-low32)/float64(beforeLow-lowFinal), float64(internal.EaseOutCirc(0.32)))
		tt.Key(0, ui.KeyTab) // low→high 子柄；不改值则活动柄仍为 low（既有 Tab-only 限制）
		btnUXSettle(tt)
		tt.Key(0, ui.KeyRight) // 高柄60→61，活动柄切换，自带+16ms帧
		lowExit16, highEnter16 := red(lowX), red(highX)
		if !tt.Animating() {
			t.Fatal("切换活动柄应启动低柄退场与高柄入场")
		}
		btnUXSettle(tt)
		highFinal := red(highX)
		afterLow := red(lowX)
		if tt.Animating() || afterLow != beforeLow || highFinal > 100 {
			t.Fatalf("切换停稳后应只剩高柄气泡：low=%d bg=%d high=%d Animating=%v", afterLow, beforeLow, highFinal, tt.Animating())
		}
		if lowExit16 <= lowFinal+5 || lowExit16 >= beforeLow-20 {
			t.Errorf("切换首帧低柄应为退场中间灰，实际=%d", lowExit16)
		}
		if highEnter16 <= highFinal+20 || highEnter16 >= beforeHigh-20 {
			t.Errorf("切换首帧高柄应为入场中间灰，实际=%d", highEnter16)
		}
		checkSliderBubbleCurve(t, "Range低柄退场+16ms 余量", float64(beforeLow-lowExit16)/float64(beforeLow-lowFinal), 1-float64(internal.EaseInOutCirc(0.16)))
		checkSliderBubbleCurve(t, "Range高柄入场+16ms", float64(beforeHigh-highEnter16)/float64(beforeHigh-highFinal), float64(internal.EaseOutCirc(0.16)))
	})

	t.Run("reduce-motion-shows-and-hides-bubble-immediately", func(t *testing.T) {
		val := ui.NewSignal(30.0)
		tt := ui.NewTester(func() {
			ant.Apply(ant.Light())
			c := ui.Current()
			ui.Column().Style(s.Padding(c.Theme().Space(10)), s.Width(s.Fill)).Children(func() {
				ant.Slider(val, ant.AriaLabel("音量")).Style(s.Width(360))
			})
		}, 480, 190)
		defer tt.Close()
		tt.SetReduceMotion(true)
		tt.SetLocale("zh-Hans")
		tt.Frame()
		r, _ := tt.Find("音量")
		cx := int(r.X + 5 + (r.W-10)*0.3)
		cy := r.Y + r.H/2
		x0, y0, x1, y1 := cx-30, int(r.Y-40), cx+30, int(r.Y-10)
		sample := func() (int, int) {
			minR, _, _, dark := sliderBubbleSample(btnUXSnap(tt), x0, y0, x1, y1)
			return minR, dark
		}
		tt.MoveTo(ui.Point{X: float32(cx), Y: cy})
		shownR, shownDark := sample()
		if shownDark == 0 || shownR > 100 {
			t.Fatalf("ReduceMotion 悬停首帧应立即显示稳态气泡：minR=%d dark=%d", shownR, shownDark)
		}
		tt.Frame()
		nextR, nextDark := sample()
		if nextR != shownR || nextDark != shownDark {
			t.Errorf("ReduceMotion 气泡不应继续补间：首帧(%d,%d) 下一帧(%d,%d)", shownR, shownDark, nextR, nextDark)
		}
		tt.MoveTo(ui.Point{X: 5, Y: 5})
		if goneR, goneDark := sample(); goneR < 250 || goneDark != 0 {
			t.Errorf("ReduceMotion 移出首帧应立即隐藏气泡：minR=%d dark=%d", goneR, goneDark)
		}
	})
}
