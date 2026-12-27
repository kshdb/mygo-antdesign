package antmobile

import (
	"bytes"
	"image"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func uiuxCopyLoadingImage(img *image.RGBA) *image.RGBA {
	out := image.NewRGBA(img.Rect)
	copy(out.Pix, img.Pix)
	return out
}

// TestUIUXMobileLoadingMotionCycles 固化 ant-mobile 两种加载指示的真实动效：
// SpinLoading 是 SVG 整体0.8s linear旋转 + react-spring dashoffset 80↔30
// 1.2s reverse（Painter.RepaintAfter绘制）；两周期最小公倍2400ms后整图回到
// 初态。DotLoading 是三个 rect 的 SMIL等效 y关键值 16→6→26→16，2s循环，
// begin 0/.2/.4s；2000ms后整图回到初态。它们不走 ui.Loop/FrameRequested
// （Animating=false属既有绘制驱动方式），但每帧确实重绘。
func TestUIUXMobileLoadingMotionCycles(t *testing.T) {
	cases := []struct {
		name    string
		build   func() ui.Element
		midWait time.Duration
		period  time.Duration
	}{
		{"SpinLoading", func() ui.Element { return SpinLoading() }, 784 * time.Millisecond, 2400 * time.Millisecond},
		{"DotLoading", func() ui.Element { return DotLoading() }, 484 * time.Millisecond, 2000 * time.Millisecond},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			tt := renderLoading(tc.build)
			defer tt.Close()
			tt.Frame()
			first := uiuxCopyLoadingImage(tt.Image())
			tt.Advance(tc.midWait)
			mid := tt.Image()
			diff := 0
			for i := range first.Pix {
				if first.Pix[i] != mid.Pix[i] {
					diff++
				}
			}
			t.Logf("%s after mid hold: changed bytes=%d anim=%v req=%v", tc.name, diff, tt.Animating(), tt.FrameRequested())
			if diff < 20 {
				t.Errorf("%s 中段仅有%d字节变化，应明显在旋转/呼吸/跳动", tc.name, diff)
			}
			// 首帧已过16ms；midWait 之后又过 midWait+16ms。补到整周期。
			elapsed := tc.midWait + 16*time.Millisecond
			tt.Advance(tc.period - elapsed - 16*time.Millisecond)
			if !bytes.Equal(first.Pix, tt.Image().Pix) {
				t.Errorf("%s 精确%dms整周期后应逐字节回到初态", tc.name, tc.period/time.Millisecond)
			}
		})
	}
}

// TestUIUXMobileLoadingMotionReduceMotion：两种原生风格Draw加载指示在
// ReduceMotion 下保持静态（应用设置后的既有行为），不产生帧间像素变化。
func TestUIUXMobileLoadingMotionReduceMotion(t *testing.T) {
	for _, tc := range []struct {
		name  string
		build func() ui.Element
	}{
		{"SpinLoading", func() ui.Element { return SpinLoading() }},
		{"DotLoading", func() ui.Element { return DotLoading() }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tt := renderLoading(tc.build)
			defer tt.Close()
			tt.SetReduceMotion(true)
			tt.Frame()
			first := uiuxCopyLoadingImage(tt.Image())
			tt.Advance(484 * time.Millisecond)
			if !bytes.Equal(first.Pix, tt.Image().Pix) {
				t.Errorf("%s 在 ReduceMotion 下500ms内不应动画变化", tc.name)
			}
			if tt.Animating() || tt.FrameRequested() {
				t.Errorf("%s 在 ReduceMotion 下不应请求动画帧", tc.name)
			}
		})
	}
}
