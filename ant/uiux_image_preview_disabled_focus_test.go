package ant_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
)

// TestUIUXImagePreviewBoundarySwitchDisabledFocus：antd Image preview 的
// rc-image@1.10.0 es/Preview/PrevNext.js:19-32 把首张“上一个”/末张“下一个”
// 渲染为原生 <button disabled>，浏览器不把它放进 Tab 顺序。antd
// image/style/index.js:269-274 的 disabled 样式只把 icon color 设为
// previewOperationColorDisabled（#fff 25%）并令 background transparent，不把
// 整个按钮设 opacity，因此它既不是焦点站也不存在被淡化的焦点环。
// 本地此前在边界按钮上 s.Opacity(.25)（整盒）且仍 Focusable：旧探针打完
// preview 后 Tab1 落到首张“上一个”，焦点环被整体淡化到 #8d9ca9 而非法定
// #91caff；切到末张后“下一个”同样可聚焦。修后边界按钮 Disabled，
// 只淡图标、透明底，正常侧箭头获得完整主题环。
func TestUIUXImagePreviewBoundarySwitchDisabledFocus(t *testing.T) {
	dl := ant.DefaultLocale()
	const (
		enabledBg  = uint32(0x858585)
		transBg    = uint32(0x8c8c8c)
		disabledAt = 168
		enabledAt  = 254
	)
	maxIn := func(tt *ui.Tester, r ui.Rect) int {
		img := tt.Image()
		best := 0
		for y := int(r.Y); y < int(r.Y+r.H); y++ {
			for x := int(r.X); x < int(r.X+r.W); x++ {
				_, _, v := uiuxRGB(img, x, y)
				if int(v) > best {
					best = int(v)
				}
			}
		}
		return best
	}
	settle := func(t *testing.T, tt *ui.Tester) {
		t.Helper()
		for i := 0; i < 40 && tt.FrameRequested(); i++ {
			tt.Advance(16 * time.Millisecond)
			tt.Frame()
		}
		if tt.FrameRequested() {
			t.Fatal("Image preview 边界切换的300ms过渡超过预期帧仍未停稳")
		}
	}
	focusedName := func(tt *ui.Tester) string {
		for _, a := range tt.AccessAll() {
			if a.Focused {
				return a.Name
			}
		}
		return ""
	}
	assertSwitch := func(t *testing.T, tt *ui.Tester, prevEnabled bool) {
		t.Helper()
		prev, ok := tt.AccessByRole(ui.RoleButton, dl.FindPrevious)
		if !ok {
			t.Fatal("找不到预览「上一个」")
		}
		next, ok := tt.AccessByRole(ui.RoleButton, dl.FindNext)
		if !ok {
			t.Fatal("找不到预览「下一个」")
		}
		if prev.Disabled != !prevEnabled || next.Disabled != prevEnabled {
			t.Errorf("边界禁用反转：prevEnabled=%v prev.Disabled=%v next.Disabled=%v", prevEnabled, prev.Disabled, next.Disabled)
		}
		if prev.Bounds != (ui.Rect{X: 12, Y: 160, W: 40, H: 40}) ||
			next.Bounds != (ui.Rect{X: 428, Y: 160, W: 40, H: 40}) {
			t.Fatalf("预览切换 bounds prev=%+v next=%+v，want 12,160,40,40 / 428,160,40,40", prev.Bounds, next.Bounds)
		}
		img := tt.Image()
		px := func(b ui.Rect, dx int) uint32 {
			return uiuxPx(img, float32(b.X)+float32(dx), b.Y+b.H/2)
		}
		prevIn, prevOut := px(prev.Bounds, 5), px(prev.Bounds, -1)
		nextIn := px(next.Bounds, 5)
		if prevEnabled {
			if prevIn != enabledBg {
				t.Errorf("末张启用「上一个」底色=%06x，want #858585", prevIn)
			}
			if nextIn != prevOut || nextIn != transBg {
				t.Errorf("末张禁用「下一个」底色= %06x，外部遮罩=%06x，want 透明同底 #8c8c8c", nextIn, prevOut)
			}
			if got := maxIn(tt, prev.Bounds); got < enabledAt-2 {
				t.Errorf("末张启用「上一个」图标峰值=%d，want 约254", got)
			}
			if got := maxIn(tt, next.Bounds); got > disabledAt+4 {
				t.Errorf("末张禁用「下一个」图标峰值=%d，want 约168（25%%白）", got)
			}
		} else {
			if nextIn != enabledBg {
				t.Errorf("首张启用「下一个」底色=%06x，want #858585", nextIn)
			}
			if prevIn != prevOut || prevIn != transBg {
				t.Errorf("首张禁用「上一个」底色=%06x，外部遮罩=%06x，want 透明同底 #8c8c8c", prevIn, prevOut)
			}
			if got := maxIn(tt, next.Bounds); got < enabledAt-2 {
				t.Errorf("首张启用「下一个」图标峰值=%d，want 约254", got)
			}
			if got := maxIn(tt, prev.Bounds); got > disabledAt+4 {
				t.Errorf("首张禁用「上一个」图标峰值=%d，want 约168（25%%白）", got)
			}
		}
	}

	t.Run("first-skips-disabled-prev", func(t *testing.T) {
		tt := newImagePreviewMotionTester(t)
		defer tt.Close()
		assertSwitch(t, tt, false)
		// 即使指针移到禁用“上一个”上，也不出现 hover 底色；仅图标保持淡色。
		prev, _ := tt.AccessByRole(ui.RoleButton, dl.FindPrevious)
		tt.MoveTo(ui.Point{X: prev.Bounds.X + 20, Y: prev.Bounds.Y + 20})
		tt.Advance(320 * time.Millisecond)
		tt.Frame()
		img := tt.Image()
		if got, out := uiuxPx(img, prev.Bounds.X+5, prev.Bounds.Y+20), uiuxPx(img, prev.Bounds.X-1, prev.Bounds.Y+20); got != out || got != transBg {
			t.Errorf("禁用「上一个」hover 后底色=%06x，外部=%06x，want 保持透明同底 #8c8c8c", got, out)
		}
		// 打开后焦点在关闭按钮；下一次 Tab 必须跳到启用的“下一个”而不是禁用“上一个”。
		tt.Key(0, ui.KeyTab)
		tt.Frame()
		if got := focusedName(tt); got != dl.FindNext {
			t.Fatalf("首张预览第一次 Tab 焦点=%q，want %q（应跳过禁用上一个）", got, dl.FindNext)
		}
		next, _ := tt.AccessByRole(ui.RoleButton, dl.FindNext)
		if !next.Focused || next.Disabled {
			t.Fatalf("首张预览应聚焦启用的下一个：%+v", next)
		}
		b := next.Bounds
		cx := int(b.X + b.W/2)
		for _, off := range []int{-4, -3, -2} {
			if got := uiuxPx(tt.Image(), float32(cx), float32(int(b.Y)+off)); !uiuxBluish(tt.Image(), float32(cx), float32(int(b.Y)+off)) {
				t.Errorf("启用下一个顶部焦点环 y%+d=%06x，应为主题 #91caff bluish（不能整体淡化）", off, got)
			}
		}
	})

	t.Run("last-skips-disabled-next", func(t *testing.T) {
		tt := newImagePreviewMotionTester(t)
		defer tt.Close()
		tt.Key(0, ui.KeyRight)
		tt.Frame()
		if !tt.FrameRequested() {
			t.Fatal("预览切换到末张后边界按钮状态应启动300ms颜色/opacity过渡")
		}
		settle(t, tt)
		assertSwitch(t, tt, true)
		if got := focusedName(tt); got != dl.Close {
			// 右方向键只切图，焦点应留在打开时的关闭按钮，不从已禁用按钮上丢到背景。
			t.Fatalf("末张右方向键切图后焦点=%q，want %q", got, dl.Close)
		}
		tt.Key(0, ui.KeyTab)
		tt.Frame()
		if got := focusedName(tt); got != dl.FindPrevious {
			t.Fatalf("末张预览 Tab 焦点=%q，want %q（应跳过禁用下一个）", got, dl.FindPrevious)
		}
		prev, _ := tt.AccessByRole(ui.RoleButton, dl.FindPrevious)
		if !prev.Focused || prev.Disabled {
			t.Fatalf("末张预览应聚焦启用的上一个：%+v", prev)
		}
		b := prev.Bounds
		cx := int(b.X + b.W/2)
		for _, off := range []int{-4, -3, -2} {
			if got := uiuxPx(tt.Image(), float32(cx), float32(int(b.Y)+off)); !uiuxBluish(tt.Image(), float32(cx), float32(int(b.Y)+off)) {
				t.Errorf("末张启用上一个顶部焦点环 y%+d=%06x，应为主题 #91caff bluish（不能整体淡化）", off, got)
			}
		}
	})

	t.Run("focused-arrow-boundary-keeps-keyboard", func(t *testing.T) {
		tt := newImagePreviewMotionTester(t)
		defer tt.Close()
		tt.Key(0, ui.KeyTab)
		tt.Frame()
		if got := focusedName(tt); got != dl.FindNext {
			t.Fatalf("首张 Tab 焦点=%q，want 启用的下一个", got)
		}
		// 聚焦“下一个”时按 → 到末张：该按钮成为 disabled，焦点应转移至预览内
		// 稳定的关闭按钮而不是丢失到背景，后续 ← 仍由 backdrop.OnKey 收到。
		tt.Key(0, ui.KeyRight)
		tt.Frame()
		settle(t, tt)
		assertSwitch(t, tt, true)
		if got := focusedName(tt); got != dl.Close {
			t.Fatalf("聚焦箭头按→到末张后焦点=%q，want 预览关闭按钮（键盘仍留在预览内）", got)
		}
		tt.Key(0, ui.KeyLeft)
		tt.Frame()
		settle(t, tt)
		assertSwitch(t, tt, false)
		if got := focusedName(tt); got != dl.Close {
			t.Fatalf("关闭按钮聚焦时按←回首张后焦点=%q，want 关闭按钮", got)
		}
	})
}
