package ant_test

import (
	"bytes"
	"image"
	"math"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
)

type uiuxQRCodeDot struct {
	x, y, n, darkest int
}

// uiuxQRCodeDots 在 QRCode 96%白色覆盖层上找四圆点。二维码背景最深的
// 灰阶是245（RGB和735），主色圆点在 opacity .3 时RGB和约654；因此限定
// RGB和<700且蓝通道明显高于红通道，排除淡QR背景、只保留 Accent 圆点。
func uiuxQRCodeDots(img *image.RGBA, cx, cy int) []uiuxQRCodeDot {
	seen := map[[2]int]bool{}
	ink := func(x, y int) bool {
		p := img.RGBAAt(x, y)
		return int(p.R)+int(p.G)+int(p.B) < 700 && int(p.B) > int(p.R)+20
	}
	var out []uiuxQRCodeDot
	for y := cy - 25; y <= cy+25; y++ {
		for x := cx - 25; x <= cx+25; x++ {
			key := [2]int{x, y}
			if seen[key] || !ink(x, y) {
				continue
			}
			stack := [][2]int{key}
			seen[key] = true
			var sx, sy, n, dark int
			dark = 9999
			for len(stack) > 0 {
				q := stack[len(stack)-1]
				stack = stack[:len(stack)-1]
				p := img.RGBAAt(q[0], q[1])
				sum := int(p.R) + int(p.G) + int(p.B)
				sx += q[0]
				sy += q[1]
				n++
				if sum < dark {
					dark = sum
				}
				for _, d := range [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}, {1, 1}, {1, -1}, {-1, 1}, {-1, -1}} {
					nk := [2]int{q[0] + d[0], q[1] + d[1]}
					if seen[nk] || !ink(nk[0], nk[1]) {
						continue
					}
					seen[nk] = true
					stack = append(stack, nk)
				}
			}
			out = append(out, uiuxQRCodeDot{
				x: int(math.Round(float64(sx) / float64(n))),
				y: int(math.Round(float64(sy) / float64(n))),
				n: n, darkest: dark,
			})
		}
	}
	return out
}

func uiuxQRCodeDarkest(dots []uiuxQRCodeDot) int {
	best := dots[0].darkest
	for _, d := range dots[1:] {
		if d.darkest < best {
			best = d.darkest
		}
	}
	return best
}

// TestUIUXQRCodeLoadingSpinLooper：antd 6.7.2 qr-code/QrcodeStatus.js 的
// loading 默认节点是 <Spin/>（四圆点 Looper），不是静态 LoadingOutlined。
// 本地原 qrcode.go 用静态 IconLoading；Round155 改为复用 ant.Spinner()。
func TestUIUXQRCodeLoadingSpinLooper(t *testing.T) {
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ant.QRCode("https://example.com/qr-loading", ant.QRCodeStatus(ant.QRCodeLoading))
	}, 360, 300)
	defer tt.Close()
	tt.Frame()
	if !tt.Animating() || !tt.FrameRequested() {
		t.Fatal("QRCode loading 默认 Spin 应开始四圆点循环并请求帧")
	}
	info, ok := tt.AccessByRole(ui.RoleProgress, "")
	if !ok {
		t.Fatal("QRCode loading 的默认 Spin 应暴露 RoleProgress（旧静态 IconLoading 没有）")
	}
	cx := int(math.Round(float64(info.Bounds.X + info.Bounds.W/2)))
	cy := int(math.Round(float64(info.Bounds.Y + info.Bounds.H/2)))
	dots := uiuxQRCodeDots(tt.Image(), cx, cy)
	t.Logf("QRCode loading Spin bounds=%+v center=(%d,%d) dots=%d", info.Bounds, cx, cy, len(dots))
	if cx != 180 || cy != 93 {
		t.Errorf("QRCode loading Spin 应居中在面板(180,93)，实际(%d,%d)", cx, cy)
	}
	if len(dots) != 4 {
		t.Fatalf("QRCode loading 应显示四个圆点，实际连通域=%d", len(dots))
	}
	firstDark := uiuxQRCodeDarkest(dots)
	for _, d := range dots {
		r := math.Hypot(float64(d.x-cx), float64(d.y-cy))
		if r < 7.0 || r > 8.6 {
			t.Errorf("QRCode loading 圆点质心半径=%.2f，want≈7.78（20px holder 的四角）", r)
		}
	}
	if firstDark < 630 || firstDark >= 650 {
		t.Errorf("QRCode loading 四点首帧最深墨色和=%d，want 630–649（delay0 已从.opacity .3基线654开始变亮）", firstDark)
	}
	initial := uiuxCopy(tt.Image())

	// Tester 首帧 age=16ms；Advance(200ms) 再加 refresh16ms → age232ms。
	tt.Advance(200 * time.Millisecond)
	dots2 := uiuxQRCodeDots(tt.Image(), cx, cy)
	secondDark := uiuxQRCodeDarkest(dots2)
	t.Logf("QRCode loading Spin +216ms dots=%d darkest=%d", len(dots2), secondDark)
	if len(dots2) != 4 {
		t.Fatalf("QRCode loading +216ms 应仍有四个圆点，实际=%d", len(dots2))
	}
	if secondDark >= firstDark-30 {
		t.Errorf("QRCode loading +216ms 最亮点未明显变亮：%d→%d", firstDark, secondDark)
	}
	moved := 0
	for _, a := range dots {
		best := 1e9
		for _, b := range dots2 {
			d := math.Hypot(float64(a.x-b.x), float64(a.y-b.y))
			if d < best {
				best = d
			}
		}
		if best > 2 {
			moved++
		}
	}
	if moved < 3 {
		t.Errorf("QRCode loading +216ms 四点质心应随45→405°旋转，只移动%d点", moved)
	}
	if !tt.Animating() || !tt.FrameRequested() {
		t.Error("QRCode loading 中段应持续请求帧")
	}

	// age232→1216（+984ms=Advance968ms+refresh16）为旋转一整圈；等全部点
	// 首次 Delay 结束后的稳态1216再整6s到7216，整图（含淡QR背景）闭环。
	tt.Advance(968 * time.Millisecond)
	if got := uiuxQRCodeDots(tt.Image(), cx, cy); len(got) != 4 {
		t.Fatalf("QRCode loading 1216ms 应仍有四个圆点，实际=%d", len(got))
	}
	oneTurn := uiuxCopy(tt.Image())
	if bytes.Equal(initial.Pix, oneTurn.Pix) {
		t.Error("QRCode loading 1216ms 不应整图等于初始（脉冲相位不同，只应旋转相位回到同角）")
	}
	tt.Advance(5984 * time.Millisecond)
	if !bytes.Equal(oneTurn.Pix, tt.Image().Pix) {
		t.Error("QRCode loading 1216ms→7216ms 整6s（旋转5圈、脉冲3周期）应逐像素回到稳态")
	}
	if got := uiuxQRCodeDots(tt.Image(), cx, cy); len(got) != 4 {
		t.Errorf("QRCode loading 稳态7216ms 应仍有四个圆点，实际=%d", len(got))
	}
	if !tt.Animating() || !tt.FrameRequested() {
		t.Error("QRCode loading 稳态循环应持续请求帧")
	}
}
