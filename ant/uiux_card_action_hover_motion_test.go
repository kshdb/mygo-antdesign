package ant_test

import (
	"image"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
	"github.com/lishuangquan1987/mygo-antdesign/v2/internal"
)

// cardActionCoreRGB 取动作区域内 R+G+B 最小的像素，即文字/图标笔画核心色。
// Light 下它避开抗锯齿边缘的 subpixel 色偏，可用于量出颜色补间进度。
func cardActionCoreRGB(img *image.RGBA, r ui.Rect) (red, green, blue int) {
	best := 1 << 30
	for y := int(r.Y); y < int(r.Y+r.H); y++ {
		for x := int(r.X); x < int(r.X+r.W); x++ {
			px := img.RGBAAt(x, y)
			sum := int(px.R) + int(px.G) + int(px.B)
			if sum < best {
				best = sum
				red, green, blue = int(px.R), int(px.G), int(px.B)
			}
		}
	}
	return red, green, blue
}

// TestUIUXCardActionsEachHoverColorCSSEase：antd 6.7.2 card/style/index.js:81-123
// 给 Card actions 的 li 声明默认 colorTextDescription；li 内文本 hover 变
// colorPrimary、transition color 200ms（缺省 timing-function → CSS ease），
// a:not(.ant-btn) 与直接 icon 子项同样 color200ms、hover colorPrimary。
// 本地 CardActionsEach 的每格原先没有文本色/hover/过渡：旧探针纯文本动作从
// 初态到 hover/96ms/停稳均为同一抗锯齿核心色，Animating=false。
// 现给可逐项包裹的每格加基础 TextTertiary、hover Palette.Accent 与 cardHoverMotion
// (200ms EaseCSS Colors)；Text/Icon 默认继承文本色，显式着色的 Button/图标不受影响。
// 旧 CardActions(单个闭包) 无法逐项判断 hover，不整体变色，保留为边界。
func TestUIUXCardActionsEachHoverColorCSSEase(t *testing.T) {
	var iconEl ui.Element
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Padding(24), s.Width(s.Fill)).Children(func() {
			ant.Card("操作", func() {
				ui.Text("内容")
			}, ant.CardActionsEach(
				func() { ui.Text("编辑") },
				func() { iconEl = ant.Icon(ant.Setting, ant.IconSizeDIP(16)) },
			)).Style(s.Width(360))
		})
	}, 480, 240)
	defer tt.Close()
	tt.SetLocale("zh-Hans")
	tt.Frame()
	textRect, ok := tt.Find("编辑")
	if !ok {
		t.Fatal("找不到纯文本 Card 动作")
	}
	iconRect := iconEl.Bounds()
	if iconRect.W <= 0 || iconRect.H <= 0 {
		t.Fatal("找不到图标 Card 动作")
	}
	core := func(r ui.Rect) (int, int, int) {
		return cardActionCoreRGB(btnUXSnap(tt), r)
	}
	baseR, baseG, baseB := core(textRect)
	if baseR < 100 || baseR > 190 || fbuxAbs(float32(baseR-baseG)) > 2 || fbuxAbs(float32(baseR-baseB)) > 2 {
		t.Fatalf("纯文本动作基础色应为中性 colorTextDescription：(%d,%d,%d)", baseR, baseG, baseB)
	}
	baseIconR, baseIconG, baseIconB := core(iconRect)
	if baseIconR < 100 || baseIconR > 190 {
		t.Fatalf("图标动作基础色应继承描述灰，实际 R=%d", baseIconR)
	}

	tt.MoveTo(textRect.Center()) // MoveTo 自带+16ms帧
	mid16R, _, _ := core(textRect)
	if !tt.Animating() {
		t.Fatal("悬停动作应启动200ms颜色过渡")
	}
	tt.Frame() // +32ms
	mid32R, _, _ := core(textRect)
	iconDuringText, _, iconDuringTextB := core(iconRect)
	if iconDuringText < 100 || iconDuringTextB-iconDuringText > 20 {
		t.Errorf("只悬停文本动作时图标不应一同变主色：(%d,%d,%d)", iconDuringText, iconDuringText, iconDuringTextB)
	}
	btnUXSettle(tt)
	finalTextR, finalTextG, finalTextB := core(textRect)
	if tt.Animating() || finalTextR > 60 || finalTextG < 100 || finalTextG > 140 || finalTextB < 230 {
		t.Fatalf("停稳后纯文本动作应为 Light colorPrimary：(%d,%d,%d) Animating=%v", finalTextR, finalTextG, finalTextB, tt.Animating())
	}
	progress16 := float64(baseR-mid16R) / float64(baseR-finalTextR)
	progress32 := float64(baseR-mid32R) / float64(baseR-finalTextR)
	for _, tc := range []struct {
		name      string
		got, want float64
	}{
		{"文本hover +16ms CSS ease(.08)", progress16, float64(internal.EaseCSS(0.08))},
		{"文本hover +32ms CSS ease(.16)", progress32, float64(internal.EaseCSS(0.16))},
	} {
		if fbuxAbs(float32(tc.got-tc.want)) > 0.06 {
			t.Errorf("%s 进度=%.3f，want %.3f（±.06）", tc.name, tc.got, tc.want)
		}
	}

	tt.MoveTo(ui.Point{X: 5, Y: 5}) // 自带+16ms帧；离场回灰
	leaveMidR, _, _ := core(textRect)
	if !tt.Animating() {
		t.Fatal("移出动作应启动颜色回程")
	}
	btnUXSettle(tt)
	backR, backG, backB := core(textRect)
	if backR != baseR || backG != baseG || backB != baseB || tt.Animating() {
		t.Errorf("移出后动作色未回到描述灰：base=(%d,%d,%d) now=(%d,%d,%d) Animating=%v", baseR, baseG, baseB, backR, backG, backB, tt.Animating())
	}
	leaveProgress := float64(leaveMidR-finalTextR) / float64(backR-finalTextR)
	if fbuxAbs(float32(leaveProgress-float64(internal.EaseCSS(0.08)))) > 0.06 {
		t.Errorf("文本移出+16ms 朝描述灰进度=%.3f，want CSS ease(.08)=%.3f", leaveProgress, internal.EaseCSS(0.08))
	}
	if px, _, _ := core(iconRect); px != baseIconR {
		t.Errorf("移出文本后图标应保持描述灰：base=%d now=%d", baseIconR, px)
	}

	tt.MoveTo(iconRect.Center()) // 自带+16ms帧；图标独立过渡
	iconMidR, iconMidG, iconMidB := core(iconRect)
	if !tt.Animating() || iconMidB-iconMidR <= 10 {
		t.Fatalf("悬停图标动作应启动蓝向过渡：(%d,_,%d) Animating=%v", iconMidR, iconMidB, tt.Animating())
	}
	if textDuringIcon, _, _ := core(textRect); textDuringIcon != baseR {
		t.Errorf("只悬停图标动作时文本应保持描述灰：base=%d now=%d", baseR, textDuringIcon)
	}
	btnUXSettle(tt)
	iconFinalR, _, iconFinalB := core(iconRect)
	if tt.Animating() || iconFinalR > 60 || iconFinalB < 230 {
		t.Errorf("图标 hover 停稳后应为 colorPrimary：(%d,_,%d) Animating=%v", iconFinalR, iconFinalB, tt.Animating())
	}
	iconProgress := float64(iconMidB-baseIconB) / float64(iconFinalB-baseIconB)
	if fbuxAbs(float32(iconProgress-float64(internal.EaseCSS(0.08)))) > 0.06 {
		t.Errorf("图标 hover+16ms 进度=%.3f（base=(%d,%d,%d) mid=(%d,%d,%d) finalB=%d），want CSS ease(.08)=%.3f",
			iconProgress, baseIconR, baseIconG, baseIconB, iconMidR, iconMidG, iconMidB, iconFinalB, internal.EaseCSS(0.08))
	}
}
