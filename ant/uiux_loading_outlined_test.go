package ant_test

import (
	"bytes"
	"image"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
)

// uiuxLoadingInk 汇总白底区域中明显偏离白色的像素（阈值5覆盖抗锯齿边），
// 供 ButtonText 的加载图标轮廓断言使用。
func uiuxLoadingInk(img *image.RGBA, r ui.Rect) (n, minX, minY, maxX, maxY int) {
	minX, minY = 9999, 9999
	for y := int(r.Y); y < int(r.Y+r.H); y++ {
		for x := int(r.X); x < int(r.X+r.W); x++ {
			p := img.RGBAAt(x, y)
			if p.R >= 250 && p.G >= 250 && p.B >= 250 {
				continue
			}
			n++
			if x < minX {
				minX = x
			}
			if y < minY {
				minY = y
			}
			if x > maxX {
				maxX = x
			}
			if y > maxY {
				maxY = y
			}
		}
	}
	return
}

// uiuxLoadingCircleInk 统计圆内偏离白色像素数；半径6避开18px滑块的圆边，
// 只包含中心的加载图标。旧十二辐条约75px，LoadingOutlined 细弧约17px。
func uiuxLoadingCircleInk(img *image.RGBA, cx, cy, radius int) int {
	n := 0
	for y := cy - radius; y <= cy+radius; y++ {
		for x := cx - radius; x <= cx+radius; x++ {
			dx, dy := x-cx, y-cy
			if dx*dx+dy*dy > radius*radius {
				continue
			}
			p := img.RGBAAt(x, y)
			if p.R < 250 || p.G < 250 || p.B < 250 {
				n++
			}
		}
	}
	return n
}

func uiuxLoadingRectDiff(a, b *image.RGBA, r ui.Rect) int {
	n := 0
	for y := int(r.Y); y < int(r.Y+r.H); y++ {
		for x := int(r.X); x < int(r.X+r.W); x++ {
			pa, pb := a.RGBAAt(x, y), b.RGBAAt(x, y)
			if pa != pb {
				n++
			}
		}
	}
	return n
}

func uiuxLoadingCircleDiff(a, b *image.RGBA, cx, cy, radius int) int {
	n := 0
	for y := cy - radius; y <= cy+radius; y++ {
		for x := cx - radius; x <= cx+radius; x++ {
			dx, dy := x-cx, y-cy
			if dx*dx+dy*dy > radius*radius {
				continue
			}
			if a.RGBAAt(x, y) != b.RGBAAt(x, y) {
				n++
			}
		}
	}
	return n
}

// TestUIUXButtonLoadingOutlinedMotion：antd 6.7.2 Button 的默认加载图标是
// LoadingOutlined（DefaultLoadingIcon.js），走 .anticon-spin 的1s linear
// 无限旋转，而不是 MyGo 原生 ui.Spinner 的十二辐条。原按钮 loading 只靠
// c.After 重绘（Animating/FrameRequested=false）；现应真正进入引擎动画。
func TestUIUXButtonLoadingOutlinedMotion(t *testing.T) {
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Padding(24), s.Gap(12)).Children(func() {
			// 空标签 ButtonText：白底上只有加载图标，可直接断言抗锯齿轮廓。
			ant.Button("", ant.ButtonText(), ant.Loading(true), ant.AriaLabel("加载图标"))
			ant.Button("加载中", ant.Loading(true), ant.AriaLabel("默认加载"))
			ant.Button("保存中", ant.Primary(), ant.Loading(true), ant.AriaLabel("主要加载"))
		})
	}, 360, 200)
	defer tt.Close()
	tt.Frame()
	if !tt.Animating() || !tt.FrameRequested() {
		t.Fatal("Button loading 的 LoadingOutlined 应开始1s旋转并请求帧")
	}
	icon, ok := tt.AccessByRole(ui.RoleButton, "加载图标")
	if !ok {
		t.Fatal("找不到图标加载按钮")
	}
	for _, name := range []string{"默认加载", "主要加载"} {
		if _, ok := tt.AccessByRole(ui.RoleButton, name); !ok {
			t.Fatalf("找不到加载按钮 %q", name)
		}
	}
	first := uiuxCopy(tt.Image())
	n, minX, minY, maxX, maxY := uiuxLoadingInk(first, icon.Bounds)
	w, h := maxX-minX+1, maxY-minY+1
	t.Logf("ButtonText loading icon bounds=%+v ink=%d bbox=(%d,%d)-(%d,%d) %dx%d",
		icon.Bounds, n, minX, minY, maxX, maxY, w, h)
	// 初帧约30墨点、8×10：LoadingOutlined 的四分之一粗弧在14px盒内只占右上。
	// 旧 ui.Spinner 十二辐条在同一阈值约110点并铺满14×14，会被这两组范围拒绝。
	if n < 15 || n > 45 {
		t.Errorf("Button loading 图标墨点=%d，want 15–45（LoadingOutlined 稀疏粗弧；旧十二辐条约110）", n)
	}
	if w < 4 || w > 11 || h < 6 || h > 11 {
		t.Errorf("Button loading 图标前景 bbox=%dx%d，want约8×10且不能铺满14×14（旧辐条）", w, h)
	}
	if n == 0 {
		t.Fatal("Button loading 图标不可见")
	}

	// Tester 首帧16ms；每次 Advance(d) 额外走一帧16ms。500ms中段应仍在旋转，
	// 精确+1000ms 后整个窗口（三个不同 loading 按钮）应逐字节回到初态。
	tt.Advance(484 * time.Millisecond)
	mid := uiuxCopy(tt.Image())
	midDiff := uiuxLoadingRectDiff(first, mid, icon.Bounds)
	t.Logf("Button LoadingOutlined +500ms icon diff=%d px", midDiff)
	if midDiff < 10 {
		t.Errorf("Button LoadingOutlined 500ms 中段图标区只变化%d px，应明显旋转", midDiff)
	}
	if !tt.Animating() || !tt.FrameRequested() {
		t.Error("Button LoadingOutlined 中段应持续请求帧")
	}
	tt.Advance(484 * time.Millisecond)
	if !bytes.Equal(first.Pix, tt.Image().Pix) {
		t.Error("Button LoadingOutlined 精确1000ms后应逐字节回到初态（1s linear一圈）")
	}
	if !tt.Animating() || !tt.FrameRequested() {
		t.Error("Button LoadingOutlined 循环应持续请求帧")
	}
}

// TestUIUXSwitchLoadingOutlinedMotion：antd Switch 的 loading 图标也是
// LoadingOutlined（switch/index.js:66），1s linear 旋转；本地原 ui.Spinner
// 十二辐条/Scale(.62) 已替换。开态主色/关态黑65%由既有 color test 保护。
func TestUIUXSwitchLoadingOutlinedMotion(t *testing.T) {
	off, on := ui.NewSignal(false), ui.NewSignal(true)
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Padding(24), s.Gap(8)).Children(func() {
			ant.Switch(off, ant.Loading(true), ant.AriaLabel("off-loading"))
			ant.Switch(on, ant.Loading(true), ant.AriaLabel("on-loading"))
		})
	}, 200, 140)
	defer tt.Close()
	tt.Frame()
	if !tt.Animating() || !tt.FrameRequested() {
		t.Fatal("Switch loading 的 LoadingOutlined 应开始1s旋转并请求帧")
	}
	a, ok := tt.AccessByRole(ui.RoleSwitch, "off-loading")
	if !ok {
		t.Fatal("找不到关闭态加载开关")
	}
	b, ok := tt.AccessByRole(ui.RoleSwitch, "on-loading")
	if !ok {
		t.Fatal("找不到打开态加载开关")
	}
	// 标准44×22轨道、18px滑块：关态滑块左内2px，开态右内2px；
	// 圆心分别在 x+11 / x+W-11、y+11（半径6只扫滑块中心，不含圆边）。
	offCX, offCY := int(a.Bounds.X+11), int(a.Bounds.Y+11)
	onCX, onCY := int(b.Bounds.X+b.Bounds.W-11), int(b.Bounds.Y+11)
	first := uiuxCopy(tt.Image())
	offN := uiuxLoadingCircleInk(first, offCX, offCY, 6)
	onN := uiuxLoadingCircleInk(first, onCX, onCY, 6)
	t.Logf("Switch loading icons center=(%d,%d)/(%d,%d) ink off=%d on=%d", offCX, offCY, onCX, onCY, offN, onN)
	for state, n := range map[string]int{"off": offN, "on": onN} {
		if n < 8 || n > 35 {
			t.Errorf("Switch %s loading 图标墨点=%d，want 8–35（LoadingOutlined 细弧；旧十二辐条约75）", state, n)
		}
	}

	tt.Advance(250 * time.Millisecond)
	mid := uiuxCopy(tt.Image())
	midDiff := uiuxLoadingCircleDiff(first, mid, onCX, onCY, 6)
	t.Logf("Switch LoadingOutlined +266ms on-knob diff=%d px", midDiff)
	if midDiff < 10 {
		t.Errorf("Switch on 态 loading 图标266ms 中段只变化%d px，应明显旋转", midDiff)
	}
	if !tt.Animating() || !tt.FrameRequested() {
		t.Error("Switch LoadingOutlined 中段应持续请求帧")
	}
	tt.Advance(718 * time.Millisecond)
	if !bytes.Equal(first.Pix, tt.Image().Pix) {
		t.Error("Switch LoadingOutlined 精确1000ms后整图应逐字节回到初态（1s linear一圈）")
	}
	if !tt.Animating() || !tt.FrameRequested() {
		t.Error("Switch LoadingOutlined 循环应持续请求帧")
	}
}

// TestUIUXLoadingOutlinedReduceMotion：沿用 TimelinePending 的取舍——减少
// 动态效果时不建 ui.Loop，Button/Switch 仍显示静态 LoadingOutlined，但不请求帧。
func TestUIUXLoadingOutlinedReduceMotion(t *testing.T) {
	off := ui.NewSignal(false)
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Padding(24), s.Gap(12)).Children(func() {
			ant.Button("", ant.ButtonText(), ant.Loading(true), ant.AriaLabel("rm-button"))
			ant.Switch(off, ant.Loading(true), ant.AriaLabel("rm-switch"))
		})
	}, 260, 180)
	defer tt.Close()
	tt.SetReduceMotion(true)
	tt.Frame()
	if tt.Animating() || tt.FrameRequested() {
		t.Fatal("ReduceMotion 下 Button/Switch 的 LoadingOutlined 不应请求动画帧")
	}
	btn, _ := tt.AccessByRole(ui.RoleButton, "rm-button")
	sw, _ := tt.AccessByRole(ui.RoleSwitch, "rm-switch")
	first := uiuxCopy(tt.Image())
	buttonN, _, _, _, _ := uiuxLoadingInk(first, btn.Bounds)
	switchN := uiuxLoadingCircleInk(first, int(sw.Bounds.X+11), int(sw.Bounds.Y+11), 6)
	t.Logf("ReduceMotion static icons: button ink=%d switch ink=%d anim=%v req=%v",
		buttonN, switchN, tt.Animating(), tt.FrameRequested())
	if buttonN == 0 || switchN == 0 {
		t.Error("ReduceMotion 下 Button/Switch 应仍显示静态 LoadingOutlined 图标")
	}
	tt.Advance(484 * time.Millisecond)
	if !bytes.Equal(first.Pix, tt.Image().Pix) {
		t.Error("ReduceMotion 下500ms 后 Button/Switch 静态图标不应改变（无旋转）")
	}
	if tt.Animating() || tt.FrameRequested() {
		t.Error("ReduceMotion 下延迟后仍不应请求帧")
	}
}
