package ant_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
)

// TestUIUXImagePreviewZoomControlsAndTransformMotion：antd rc-image@1.10.0
// Preview/index.js:56-58 默认 scaleStep=.5,minScale=1,maxScale=50；
// useImageTransform.js:55-73 zoomIn 乘1.5、zoomOut 除1.5并夹取范围。
// Footer.js:105-116 在 scale<=minScale 禁用 zoomOut、scale===maxScale 禁用
// zoomIn；image/style/index.js:315-321 disabled 只把 icon color 降25%白，
// :244-250 预览图 transform 走300ms motionEaseOut。本库旧实现zoom是.25..4
// 线性步进、+/-永不禁用、s.Scale/s.Rotate 无过渡。
func TestUIUXImagePreviewZoomControlsAndTransformMotion(t *testing.T) {
	dl := ant.DefaultLocale()
	maxBlue := func(tt *ui.Tester, r ui.Rect) int {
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
	red := func(tt *ui.Tester) (n, x0, x1, y0, y1 int) {
		img := tt.Image()
		x0, y0, x1, y1 = 100000, 100000, -1, -1
		for y := 0; y < img.Bounds().Dy(); y++ {
			for x := 0; x < img.Bounds().Dx(); x++ {
				r, g, b := uiuxRGB(img, x, y)
				if r > 200 && g < 100 && b < 100 {
					n++
					x0, x1 = min(x0, x), max(x1, x)
					y0, y1 = min(y0, y), max(y1, y)
				}
			}
		}
		return
	}
	redCount := func(tt *ui.Tester) int {
		n, _, _, _, _ := red(tt)
		return n
	}
	focusedName := func(tt *ui.Tester) string {
		for _, a := range tt.AccessAll() {
			if a.Focused {
				return a.Name
			}
		}
		return ""
	}
	collectCounts := func(t *testing.T, tt *ui.Tester, initial int) []int {
		t.Helper()
		out := []int{initial}
		for i := 0; i < 40 && tt.FrameRequested(); i++ {
			tt.Advance(16 * time.Millisecond)
			tt.Frame()
			out = append(out, redCount(tt))
		}
		if tt.FrameRequested() {
			t.Fatalf("Image transform/工具颜色300ms过渡超过40帧仍未停稳：counts=%v", out)
		}
		return out
	}

	t.Run("zoom-range-focused-opacity-and-pose", func(t *testing.T) {
		tt := newImagePreviewMotionTester(t)
		defer tt.Close()
		zo, ok := tt.AccessByRole(ui.RoleButton, dl.PreviewZoomOut)
		if !ok {
			t.Fatal("找不到缩小工具")
		}
		zi, ok := tt.AccessByRole(ui.RoleButton, dl.PreviewZoomIn)
		if !ok {
			t.Fatal("找不到放大工具")
		}
		if !zo.Disabled || zi.Disabled {
			t.Fatalf("初始 scale=1：zoomOut.Disabled=%v(应true), zoomIn.Disabled=%v(应false)", zo.Disabled, zi.Disabled)
		}
		if zo.Bounds.W != 32 || zo.Bounds.H != 32 || zi.Bounds.W != 32 || zi.Bounds.H != 32 {
			t.Fatalf("缩放工具尺寸 zoomOut=%+v zoomIn=%+v，want 32×32", zo.Bounds, zi.Bounds)
		}
		outDim, inOn := maxBlue(tt, zo.Bounds), maxBlue(tt, zi.Bounds)
		if outDim > 165 || outDim >= inOn-30 {
			t.Errorf("初始禁用 zoomOut 峰值蓝=%d，启用 zoomIn=%d；禁用应只有25%%白、明显更暗", outDim, inOn)
		}
		// Tab 顺序：关闭 → 启用“下一个” → 跳过禁用 zoomOut → zoomIn。
		tt.Key(0, ui.KeyTab)
		tt.Frame()
		if got := focusedName(tt); got != dl.FindNext {
			t.Fatalf("预览第一次 Tab 焦点=%q，want %q", got, dl.FindNext)
		}
		tt.Key(0, ui.KeyTab)
		tt.Frame()
		if got := focusedName(tt); got != dl.PreviewZoomIn {
			t.Fatalf("第二次 Tab 焦点=%q，want %q（禁用 zoomOut 应被跳过）", got, dl.PreviewZoomIn)
		}

		n0, x0, x1, y0, y1 := red(tt)
		if n0 != 4096 || x1-x0+1 != 64 || y1-y0+1 != 64 {
			t.Fatalf("初始红色64×64图片 n=%d bbox=%d..%d,%d..%d", n0, x0, x1, y0, y1)
		}
		if err := tt.Click(dl.PreviewZoomIn); err != nil {
			t.Fatalf("点击放大失败：%v", err)
		}
		if !tt.FrameRequested() {
			t.Fatal("放大应启动图片300ms transform Pose（与工具 hover 过渡），必须请求帧")
		}
		first := redCount(tt)
		frames := collectCounts(t, tt, first)
		final := frames[len(frames)-1]
		if first <= n0 || first >= final {
			t.Errorf("点击放大首帧红色面积=%d，应在初始%d与终态%d之间", first, n0, final)
		}
		midCount := 0
		for _, v := range frames {
			if v > n0+100 && v < final-100 {
				midCount++
			}
		}
		if midCount < 3 {
			t.Errorf("放大 Pose 应经过多帧中间面积（至少3帧），got mid=%d frames=%v", midCount, frames)
		}
		if want := 9216; final < want-40 || final > want+40 {
			t.Errorf("放大一次后红色面积=%d，want 约%d（64²×1.5²）frames=%v", final, want, frames)
		}
		_, fx0, fx1, fy0, fy1 := red(tt)
		if fx1-fx0+1 < 94 || fx1-fx0+1 > 98 || fy1-fy0+1 < 94 || fy1-fy0+1 > 98 {
			t.Errorf("放大一次终态图片=%d×%d，want 约96×96（64×1.5）", fx1-fx0+1, fy1-fy0+1)
		}
		zo, _ = tt.AccessByRole(ui.RoleButton, dl.PreviewZoomOut)
		if zo.Disabled {
			t.Fatal("scale=1.5 后 zoomOut 应启用")
		}
		if got := maxBlue(tt, zo.Bounds); got <= outDim+15 {
			t.Errorf("zoomOut 启用后图标峰值蓝=%d，应明显高于初始禁用值%d", got, outDim)
		}

		// 缩回1：面积从9216经中间帧回4096；抵达min后禁用并把焦点交给关闭按钮。
		if err := tt.Click(dl.PreviewZoomOut); err != nil {
			t.Fatalf("点击缩小失败：%v", err)
		}
		if !tt.FrameRequested() {
			t.Fatal("缩小回1应启动图片300ms transform Pose过渡")
		}
		beforeBack := redCount(tt)
		backs := collectCounts(t, tt, beforeBack)
		backFinal := backs[len(backs)-1]
		if backFinal < n0-20 || backFinal > n0+20 {
			t.Errorf("缩小回1后红色面积=%d，want 约%d frames=%v", backFinal, n0, backs)
		}
		sawBackMid := false
		for _, v := range backs {
			if v > n0+100 && v < final-100 {
				sawBackMid = true
			}
		}
		if !sawBackMid {
			t.Errorf("缩小回1应经过大于初始小于终态的中间面积：backs=%v", backs)
		}
		zo, _ = tt.AccessByRole(ui.RoleButton, dl.PreviewZoomOut)
		if !zo.Disabled {
			t.Error("缩回 minScale=1 后 zoomOut 应禁用")
		}
		if got := focusedName(tt); got != dl.Close {
			t.Errorf("zoomOut 到达 min 禁用后焦点=%q，want 关闭按钮（留在预览内）", got)
		}
	})

	t.Run("ten-times-reaches-max-50", func(t *testing.T) {
		tt := newImagePreviewMotionTester(t)
		defer tt.Close()
		for i := 1; i <= 10; i++ {
			if err := tt.Click(dl.PreviewZoomIn); err != nil {
				t.Fatalf("第%d次点击放大失败：%v", i, err)
			}
			tt.Advance(320 * time.Millisecond)
			tt.Frame()
			zi, _ := tt.AccessByRole(ui.RoleButton, dl.PreviewZoomIn)
			if i < 10 && zi.Disabled {
				t.Fatalf("第%d次放大后 zoomIn 提前禁用（应到1×1.5^10夹取50的第10次）", i)
			}
			if i == 10 && !zi.Disabled {
				t.Fatalf("第10次放大后 zoomIn 仍启用，未到 maxScale=50")
			}
		}
		zo, _ := tt.AccessByRole(ui.RoleButton, dl.PreviewZoomOut)
		if zo.Disabled {
			t.Error("maxScale=50 时 zoomOut 应启用")
		}
		if got := focusedName(tt); got != dl.Close {
			t.Errorf("zoomIn 到 max 禁用后焦点=%q，want 关闭按钮", got)
		}
		// reset 回 scale1，证明上限是50而非旧线性4；动画结束回到64×64。
		if err := tt.Click(dl.PreviewReset); err != nil {
			t.Fatalf("点击重置失败：%v", err)
		}
		if !tt.FrameRequested() {
			t.Fatal("重置缩放应启动图片300ms transform Pose过渡")
		}
		for i := 0; i < 40 && tt.FrameRequested(); i++ {
			tt.Advance(16 * time.Millisecond)
			tt.Frame()
		}
		if tt.FrameRequested() {
			t.Fatal("重置变换300ms后应停帧")
		}
		zo, _ = tt.AccessByRole(ui.RoleButton, dl.PreviewZoomOut)
		zi, _ := tt.AccessByRole(ui.RoleButton, dl.PreviewZoomIn)
		if !zo.Disabled || zi.Disabled {
			t.Errorf("重置后 zoomOut.Disabled=%v（want true）, zoomIn.Disabled=%v（want false）", zo.Disabled, zi.Disabled)
		}
		n, x0, x1, y0, y1 := red(tt)
		if n < 4096-20 || n > 4096+20 || x1-x0+1 != 64 || y1-y0+1 != 64 {
			t.Errorf("重置后图片回64×64：n=%d bbox=%d..%d,%d..%d", n, x0, x1, y0, y1)
		}
	})

	t.Run("rotate-and-reset-pose", func(t *testing.T) {
		tt := newImagePreviewMotionTester(t)
		defer tt.Close()
		_, x0, x1, y0, y1 := red(tt)
		if w, h := x1-x0+1, y1-y0+1; w != 64 || h != 64 {
			t.Fatalf("旋转前红方块=%d×%d，want64×64", w, h)
		}
		rot := func(t *testing.T, name string) {
			t.Helper()
			if err := tt.Click(name); err != nil {
				t.Fatalf("点击%s失败：%v", name, err)
			}
			if !tt.FrameRequested() {
				t.Fatalf("点击%s应启动图片300ms transform Pose过渡", name)
			}
			widest := 0
			var widths []int
			for i := 0; i < 40 && tt.FrameRequested(); i++ {
				_, a, b, _, _ := red(tt)
				w := b - a + 1
				widths = append(widths, w)
				widest = max(widest, w)
				tt.Advance(16 * time.Millisecond)
				tt.Frame()
			}
			if tt.FrameRequested() {
				t.Fatalf("%s Pose 超过40帧未停稳：widths=%v", name, widths)
			}
			if widest <= 66 {
				t.Errorf("%s 的旋转中段红方块包围盒最大宽=%d，未出现旋转中段的几何放大（widths=%v）", name, widest, widths)
			}
			_, a, b, _, _ := red(tt)
			if w := b - a + 1; w != 64 {
				t.Errorf("%s 停稳后红方块包围盒宽=%d，want64（0°/90°轴对齐）", name, w)
			}
		}
		rot(t, dl.PreviewRotate)
		rot(t, dl.PreviewReset)
	})
}
