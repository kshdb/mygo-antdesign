package ant_test

import (
	"image"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
)

// uiuxNumberInputActionsInk 返回矩形内最深的 R+G+B（白底为765）。
// NumberInput 标准档的步进图标有抗锯齿，取最深笔画即可稳定量透明度；
// 矩形为空（收缩到0宽）也按无墨色返回765。
func uiuxNumberInputActionsInk(img *image.RGBA, r ui.Rect) int {
	minSum := 765
	for y := int(r.Y); y < int(r.Y+r.H); y++ {
		for x := int(r.X); x < int(r.X+r.W); x++ {
			p := img.RGBAAt(x, y)
			if sum := int(p.R) + int(p.G) + int(p.B); sum < minSum {
				minSum = sum
			}
		}
	}
	return minSum
}

// TestUIUXNumberInputActionRevealMotion：antd 6.7.2 input-number/style/index.js:
// 171-200 的 handleVisible="auto" 默认动作列 width=handleVisibleWidth(0)、
// opacity=0；悬停或 focused 后 width=handleWidth(22px)、opacity=1，动作列
// 200ms EaseCSS（缺省 timing-function），内部 action 仍走自己的200ms linear。
// 旧实现始终显示宽22px的动作列，输入区只有51px，没有展开动画。
//
// 本地原用固定22px槽位+槽内 Width/Opacity：避免 MyGo TextInput 不随父级
// 过渡收缩的遮挡；代价是隐藏时输入区停在51px。Round152 用中间 Box 把
// numWrap 的实测宽度传给 Fill TextInput（Width(func numWrap.Size)），
// actions 直接参与 Row 的 Width 0↔22 过渡，numWrap Grow 自动收缩/恢复：
// 隐藏72px↔展开51px，每帧 right=113右锚定、输入右缘始终在动作左缘左侧，
// 前缀/后缀/AllowClear 的动态可用宽仍由外层 Grow 自适应。见 §158-§160。
func TestUIUXNumberInputActionRevealMotion(t *testing.T) {
	v := ui.NewSignal(12.0)
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Padding(24)).Children(func() {
			ant.NumberInput(v, ant.NumberRange(0, 99), ant.AriaLabel("数量"))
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
	actions := func() (inc, dec ui.AccessInfo) {
		t.Helper()
		incName := ux3AllNamed(tt, ant.DefaultLocale().NumberIncrease)
		decName := ux3AllNamed(tt, ant.DefaultLocale().NumberDecrease)
		if len(incName) == 0 || len(decName) == 0 {
			t.Fatalf("找不到步进按钮：增加=%d 减少=%d", len(incName), len(decName))
		}
		return incName[0], decName[0]
	}
	if input.W != 72 {
		t.Fatalf("初始输入区宽=%.1f，want 72（动作列隐藏时 antd 用满可用宽）", input.W)
	}
	inc, dec := actions()
	if inc.Bounds.W != 0 || dec.Bounds.W != 0 {
		t.Fatalf("初始动作列应 width=0/opacity=0，实际 inc=%+v dec=%+v", inc.Bounds, dec.Bounds)
	}
	// 槽内内容区，避开 x113 的外框描边（初始边框抗锯齿的 minRGBSum 约651）。
	slot := ui.Rect{X: 94, Y: 27, W: 16, H: 26}
	outside := ui.Rect{X: 115, Y: 24, W: 30, H: 32}
	if ink := uiuxNumberInputActionsInk(tt.Image(), slot); ink != 765 {
		t.Fatalf("初始动作位置 minRGBSum=%d，want 765（value12 的左侧文字不在此处，动作列完全不可见）", ink)
	}
	if tt.Animating() || tt.FrameRequested() {
		t.Fatal("初始静态不应请求动画帧")
	}

	// ===== 悬停进入：Width 与 Opacity 同时200ms过渡 =====
	tt.MoveTo(input.Center())
	if !tt.Animating() || !tt.FrameRequested() {
		t.Fatal("悬停 NumberInput 后动作列展开未驱动 MyGo 帧循环")
	}
	inc, _ = actions()
	if inc.Bounds.W != 0 {
		t.Fatalf("MoveTo 首帧动作列应仍从0宽起跳，实际 %.6f", inc.Bounds.W)
	}
	tt.Advance(16 * time.Millisecond)
	tt.Frame()
	inc, dec = actions()
	mid1W := inc.Bounds.W
	mid1X := inc.Bounds.X
	if mid1W <= 0 || mid1W >= 21 || dec.Bounds.W != mid1W {
		t.Fatalf("悬停+16ms 动作列应为同一中间宽 (0,21)，实际 inc=%.6f dec=%.6f", mid1W, dec.Bounds.W)
	}
	if !ux3Near(inc.Bounds.X+mid1W, 113) || inc.Bounds.X <= 92 {
		t.Fatalf("悬停首中间帧应右锚定、左缘向左展开：inc=%+v right=%.3f want right113>left92", inc.Bounds, inc.Bounds.X+mid1W)
	}
	inMid1, _ := tt.Find("数量")
	if inMid1.W <= 51 || inMid1.W >= 72 {
		t.Fatalf("悬停首中间帧输入区应在72→51过渡中，实际宽=%.6f", inMid1.W)
	}
	if inMid1.X+inMid1.W > inc.Bounds.X {
		t.Fatalf("悬停首中间帧输入区与动作列重叠：input right=%.3f action left=%.3f", inMid1.X+inMid1.W, inc.Bounds.X)
	}
	mid1Ink := uiuxNumberInputActionsInk(tt.Image(), inc.Bounds)
	if mid1Ink >= 765-2 || mid1Ink <= 528 {
		// 初帧图标已从全隐向 hover 主色（最深和528）变化；比终态更浅
		// 说明 opacity 也在走，而不是把已全不透明的图标直接裁宽。
		t.Fatalf("悬停首中间帧动作列 minRGBSum=%d，应在(528,763)之间", mid1Ink)
	}
	tt.Advance(16 * time.Millisecond)
	tt.Frame()
	inc, _ = actions()
	mid2W := inc.Bounds.W
	if mid2W <= mid1W || mid2W >= 21 {
		t.Fatalf("悬停+32ms 动作列应继续变宽且未停稳：mid1=%.6f mid2=%.6f", mid1W, mid2W)
	}
	if !ux3Near(inc.Bounds.X+mid2W, 113) || inc.Bounds.X >= mid1X {
		t.Fatalf("悬停第二中间帧右缘应仍113且左缘继续向左：inc=%+v right=%.3f", inc.Bounds, inc.Bounds.X+mid2W)
	}
	inMid2, _ := tt.Find("数量")
	if inMid2.W <= 51 || inMid2.W >= inMid1.W {
		t.Fatalf("悬停第二中间帧输入区应继续变窄且未停稳：in1=%.6f in2=%.6f", inMid1.W, inMid2.W)
	}
	if inMid2.X+inMid2.W > inc.Bounds.X {
		t.Fatalf("悬停第二中间帧输入区与动作列重叠：input right=%.3f action left=%.3f", inMid2.X+inMid2.W, inc.Bounds.X)
	}
	mid2Ink := uiuxNumberInputActionsInk(tt.Image(), inc.Bounds)
	if mid2Ink <= 528 || mid2Ink >= 765-2 {
		t.Fatalf("悬停第二中间帧动作列 minRGBSum=%d，应比首帧更深但未到全显528", mid2Ink)
	}
	tt.Advance(200 * time.Millisecond)
	tt.Frame()
	inc, dec = actions()
	if inc.Bounds.W != 21 || dec.Bounds.W != 21 || inc.Bounds.X != 92 {
		t.Fatalf("悬停停稳动作列 inc=%+v dec=%+v，want x=92 width=21", inc.Bounds, dec.Bounds)
	}
	if tt.Animating() || tt.FrameRequested() {
		t.Fatal("悬停停稳后不应继续请求帧")
	}
	if got, _ := tt.Find("数量"); got.W != 51 {
		t.Fatalf("悬停停稳输入区宽=%.3f，want 51（展开后让位给22px动作列）", got.W)
	}
	finalInk := uiuxNumberInputActionsInk(tt.Image(), inc.Bounds)
	if finalInk <= 0 {
		t.Fatalf("展开停稳动作列未画出图标，minRGBSum=%d", finalInk)
	}
	if outsideInk := uiuxNumberInputActionsInk(tt.Image(), outside); outsideInk != 765 {
		t.Fatalf("展开停稳槽外右侧出现墨色 minRGBSum=%d，动作列溢出了外框", outsideInk)
	}

	// ===== 悬停离开：先在槽内收拢并淡出，再停稳到不可见 =====
	tt.MoveTo(ui.Point{X: 4, Y: 4})
	if !tt.Animating() || !tt.FrameRequested() {
		t.Fatal("指针离开 NumberInput 后动作列收回未驱动帧循环")
	}
	if outsideInk := uiuxNumberInputActionsInk(tt.Image(), outside); outsideInk != 765 {
		t.Fatalf("离开首帧槽外右侧出现墨色 minRGBSum=%d（旧 Align(End) 方案曾在此把箭头画到框外）", outsideInk)
	}
	tt.Advance(16 * time.Millisecond)
	tt.Frame()
	inc, dec = actions()
	leave1W := inc.Bounds.W
	if leave1W <= 0 || leave1W >= 21 || dec.Bounds.W != leave1W || !ux3Near(inc.Bounds.X+leave1W, 113) || inc.Bounds.X <= 92 {
		t.Fatalf("离开+16ms 动作列应在槽内收拢到中间宽：inc=%+v dec=%+v", inc.Bounds, dec.Bounds)
	}
	leave1Ink := uiuxNumberInputActionsInk(tt.Image(), inc.Bounds)
	if leave1Ink <= finalInk || leave1Ink >= 765-2 {
		t.Fatalf("离开首中间帧 minRGBSum=%d，应比悬停终态浅且仍可见（final=%d）", leave1Ink, finalInk)
	}
	if outsideInk := uiuxNumberInputActionsInk(tt.Image(), outside); outsideInk != 765 {
		t.Fatalf("离开首中间帧槽外右侧出现墨色 minRGBSum=%d", outsideInk)
	}
	inLeave1, _ := tt.Find("数量")
	if inLeave1.W <= 51 || inLeave1.W >= 72 {
		t.Fatalf("离开首中间帧输入区应在51→72恢复中，实际宽=%.6f", inLeave1.W)
	}
	if inLeave1.X+inLeave1.W > inc.Bounds.X {
		t.Fatalf("离开首中间帧动作列与输入区重叠：input right=%.3f action left=%.3f", inLeave1.X+inLeave1.W, inc.Bounds.X)
	}
	tt.Advance(16 * time.Millisecond)
	tt.Frame()
	inc, _ = actions()
	leave2W := inc.Bounds.W
	if leave2W <= 0 || leave2W >= leave1W {
		t.Fatalf("离开第二帧动作列应更窄：leave1=%.6f leave2=%.6f", leave1W, leave2W)
	}
	if !ux3Near(inc.Bounds.X+leave2W, 113) || inc.Bounds.X <= 92 {
		t.Fatalf("离开第二帧仍应右锚定、左缘向右收回：inc=%+v right=%.3f", inc.Bounds, inc.Bounds.X+leave2W)
	}
	inLeave2, _ := tt.Find("数量")
	if inLeave2.W <= inLeave1.W || inLeave2.W >= 72 {
		t.Fatalf("离开第二帧输入区应继续变宽且未停稳：in1=%.6f in2=%.6f", inLeave1.W, inLeave2.W)
	}
	if inLeave2.X+inLeave2.W > inc.Bounds.X {
		t.Fatalf("离开第二中间帧动作列与输入区重叠：input right=%.3f action left=%.3f", inLeave2.X+inLeave2.W, inc.Bounds.X)
	}
	if outsideInk := uiuxNumberInputActionsInk(tt.Image(), outside); outsideInk != 765 {
		t.Fatalf("离开第二中间帧槽外右侧出现墨色 minRGBSum=%d", outsideInk)
	}
	tt.Advance(200 * time.Millisecond)
	tt.Frame()
	inc, dec = actions()
	if inc.Bounds.W != 0 || dec.Bounds.W != 0 || tt.Animating() || tt.FrameRequested() {
		t.Fatalf("离开停稳动作列应为0宽且停帧：inc=%+v dec=%+v animating=%v requested=%v", inc.Bounds, dec.Bounds, tt.Animating(), tt.FrameRequested())
	}
	if ink := uiuxNumberInputActionsInk(tt.Image(), slot); ink != 765 {
		t.Fatalf("离开停稳动作位置 minRGBSum=%d，want 765", ink)
	}
	if got, _ := tt.Find("数量"); got.W != 72 {
		t.Fatalf("离开停稳输入区宽=%.3f，want 72（动作列重新隐藏并归还宽度）", got.W)
	}

	// ===== 键盘聚焦也会展开，展开后步进按钮仍可点击 =====
	if err := tt.Focus("数量"); err != nil {
		t.Fatalf("键盘聚焦 NumberInput 失败: %v", err)
	}
	if !tt.Animating() || !tt.FrameRequested() {
		t.Fatal("键盘聚焦 NumberInput 后动作列展开未驱动帧循环")
	}
	tt.Advance(240 * time.Millisecond)
	tt.Frame()
	inc, _ = actions()
	if inc.Bounds.W != 21 || inc.Bounds.X != 92 {
		t.Fatalf("聚焦停稳动作列=%+v，want x=92 width=21", inc.Bounds)
	}
	if got, _ := tt.Find("数量"); got.W != 51 {
		t.Fatalf("聚焦停稳输入区宽=%.3f，want 51，不能与动作列重叠", got.W)
	}
	if ink := uiuxNumberInputActionsInk(tt.Image(), inc.Bounds); ink >= 765-2 {
		t.Fatalf("聚焦停稳动作列仍不可见，minRGBSum=%d", ink)
	}
	if tt.Animating() || tt.FrameRequested() {
		t.Fatal("聚焦展开停稳后不应继续请求帧")
	}
	before := v.Peek()
	if err := tt.Click(ant.DefaultLocale().NumberIncrease); err != nil {
		t.Fatalf("点击展开后的增加按钮失败: %v", err)
	}
	if v.Peek() != before+1 {
		t.Fatalf("点击增加按钮后值=%.0f，want %.0f", v.Peek(), before+1)
	}
}
