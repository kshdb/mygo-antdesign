package ant_test

import (
	"bytes"
	"image"
	"math"
	"sort"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
)

// uiuxSpinnerDot 是由墨色阈值（对白底 RGB 和 <740）求得的抗锯齿圆点连通域：
// 面积 n 和最深像素 darkest 都随 opacity 变化，质心取整数像素坐标。
type uiuxSpinnerDot struct {
	x, y, n, darkest int
	red, green, blue uint8
}

// uiuxSpinnerDots 扫描 Spinner 中心 ±25px 内的四个独立圆点，8 邻接连通域。
// 阈值只命中主色圆点，不含白底，也不强依赖某一种抗锯齿方式。
func uiuxSpinnerDots(img *image.RGBA, cx, cy int) []uiuxSpinnerDot {
	seen := map[[2]int]bool{}
	var out []uiuxSpinnerDot
	for y := cy - 25; y <= cy+25; y++ {
		for x := cx - 25; x <= cx+25; x++ {
			key := [2]int{x, y}
			if seen[key] {
				continue
			}
			p := img.RGBAAt(x, y)
			if int(p.R)+int(p.G)+int(p.B) >= 740 {
				continue
			}
			stack := [][2]int{key}
			seen[key] = true
			var sx, sy, n, dark int
			dark = 9999
			var rr, gg, bb uint8
			for len(stack) > 0 {
				q := stack[len(stack)-1]
				stack = stack[:len(stack)-1]
				qp := img.RGBAAt(q[0], q[1])
				sum := int(qp.R) + int(qp.G) + int(qp.B)
				sx += q[0]
				sy += q[1]
				n++
				if sum < dark {
					dark = sum
					rr, gg, bb = qp.R, qp.G, qp.B
				}
				for _, d := range [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}, {1, 1}, {1, -1}, {-1, 1}, {-1, -1}} {
					nk := [2]int{q[0] + d[0], q[1] + d[1]}
					if seen[nk] {
						continue
					}
					np := img.RGBAAt(nk[0], nk[1])
					if int(np.R)+int(np.G)+int(np.B) < 740 {
						seen[nk] = true
						stack = append(stack, nk)
					}
				}
			}
			if n >= 2 {
				out = append(out, uiuxSpinnerDot{
					x: int(math.Round(float64(sx) / float64(n))),
					y: int(math.Round(float64(sy) / float64(n))),
					n: n, darkest: dark, red: rr, green: gg, blue: bb,
				})
			}
		}
	}
	return out
}

func uiuxSpinnerSample(t *testing.T, tt *ui.Tester, tag string) (ui.Rect, int, int, []uiuxSpinnerDot) {
	t.Helper()
	p, ok := tt.AccessByRole(ui.RoleProgress, "")
	if !ok {
		t.Fatalf("%s 找不到 RoleProgress 的 Spinner", tag)
	}
	cx := int(math.Round(float64(p.Bounds.X + p.Bounds.W/2)))
	cy := int(math.Round(float64(p.Bounds.Y + p.Bounds.H/2)))
	dots := uiuxSpinnerDots(tt.Image(), cx, cy)
	t.Logf("%s bounds=(x%.3f y%.3f w%.3f h%.3f) center=(%d,%d) dots=%d anim=%v req=%v",
		tag, p.Bounds.X, p.Bounds.Y, p.Bounds.W, p.Bounds.H, cx, cy, len(dots), tt.Animating(), tt.FrameRequested())
	for _, d := range dots {
		t.Logf("  %s dot=(%d,%d) rel=(%d,%d) n=%d darkest=%d", tag, d.x, d.y, d.x-cx, d.y-cy, d.n, d.darkest)
	}
	return p.Bounds, cx, cy, dots
}

func uiuxSpinnerAngle(dot uiuxSpinnerDot, cx, cy int) float64 {
	a := math.Atan2(float64(dot.y-cy), float64(dot.x-cx)) * 180 / math.Pi
	if a < 0 {
		a += 360
	}
	return a
}

func uiuxSpinnerSorted(dots []uiuxSpinnerDot, cx, cy int) []uiuxSpinnerDot {
	sorted := append([]uiuxSpinnerDot(nil), dots...)
	sort.Slice(sorted, func(i, j int) bool {
		return uiuxSpinnerAngle(sorted[i], cx, cy) < uiuxSpinnerAngle(sorted[j], cx, cy)
	})
	return sorted
}

func uiuxSpinnerDarkest(dots []uiuxSpinnerDot) uiuxSpinnerDot {
	best := dots[0]
	for _, d := range dots[1:] {
		if d.darkest < best.darkest {
			best = d
		}
	}
	return best
}

// TestUIUXSpinnerFourDotMotion 固化 antd 6.7.2 Spin 的默认四点 Looper：
// holder 为 controlHeightLG/2（标准20），四点径9落在四角、scale(.75)、
// 起始 rotate45°；整体1.2s linear旋转，点 opacity .3→1 以1s linear
// alternate且延迟0/.4/.8/1.2s。MyGo 原生 ui.Spinner 是17.5px十二辐条/0.9s
// 脉冲，既无动画帧请求也没有四圆点；Round153 改由主题 token 自绘。
func TestUIUXSpinnerFourDotMotion(t *testing.T) {
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Padding(24)).Children(func() {
			ant.Spinner()
		})
	}, 200, 120)
	defer tt.Close()
	tt.Frame()
	if !tt.Animating() || !tt.FrameRequested() {
		t.Fatal("Spinner 应立即开始循环并请求动画帧")
	}

	var centerX, centerY int
	var firstBounds ui.Rect
	var initial []uiuxSpinnerDot
	var previousAngle, previousDark float64
	// Tester 首帧 age=16ms；每次 Advance(200ms) 再加一个 refresh=16ms，
	// 所以四个采样为 16/232/448/664ms，均在点1首次 1s 上升段。
	for i := 0; i < 4; i++ {
		bounds, cx, cy, dots := uiuxSpinnerSample(t, tt, []string{"t16", "t232", "t448", "t664"}[i])
		if len(dots) != 4 {
			t.Fatalf("t=%d 应恰有四个独立圆点，实际连通域=%d", 16+i*216, len(dots))
		}
		if i == 0 {
			firstBounds, centerX, centerY, initial = bounds, cx, cy, append([]uiuxSpinnerDot(nil), dots...)
			if math.Abs(float64(bounds.W)-27.888) > 0.1 {
				t.Errorf("初态旋转45°附近 holder 20px 的 AABB 宽=%.3f，want≈27.888（也证 holder=20、已开始旋转）", bounds.W)
			}
			angles := make([]float64, 0, 4)
			for _, d := range dots {
				r := math.Hypot(float64(d.x-cx), float64(d.y-cy))
				if r < 7.0 || r > 8.6 {
					t.Errorf("圆点质心半径=%.2f，want≈7.78（9px 点径、scale.75、20px holder 的四角）", r)
				}
				if d.n < 36 || d.n > 50 {
					t.Errorf("圆点面积=%d，want≈36–48（9px×.75 直径6.75）", d.n)
				}
				if d.blue <= d.green || d.green <= d.red {
					t.Errorf("圆点目前 RGB=(%d,%d,%d)，应为 Accent 主色的蓝调（currentColor）", d.red, d.green, d.blue)
				}
				angles = append(angles, uiuxSpinnerAngle(d, cx, cy))
			}
			sort.Float64s(angles)
			for k := range angles {
				gap := angles[(k+1)%4] - angles[k]
				if gap <= 0 {
					gap += 360
				}
				if gap < 78 || gap > 100 {
					t.Errorf("相邻两点圆心角间隔=%.1f°，want≈90°（四角均匀）", gap)
				}
			}
			active := 0
			for _, d := range dots {
				if d.darkest < 650 {
					active++
				}
			}
			if active != 1 {
				t.Errorf("t16 应只有 delay=0 的第一点刚开始变亮（active=%d，want1）", active)
			}
		} else if cx != centerX || cy != centerY {
			t.Errorf("旋转中 Spinner 中心漂移：want (%d,%d)，got (%d,%d)", centerX, centerY, cx, cy)
		}

		darkest := uiuxSpinnerDarkest(dots)
		dark := float64(darkest.darkest)
		angle := uiuxSpinnerAngle(darkest, cx, cy)
		if i == 0 {
			previousAngle, previousDark = angle, dark
			tt.Advance(200 * time.Millisecond)
			continue
		}
		deltaAngle := angle - previousAngle
		if deltaAngle < 0 {
			deltaAngle += 360
		}
		if deltaAngle < 50 || deltaAngle > 82 {
			t.Errorf("t=%d 最亮点顺时针转角=%.1f°，want≈64.8°（1.2s一圈、200ms+16ms步进）", 16+i*216, deltaAngle)
		}
		if drop := previousDark - dark; drop < 45 || drop > 65 {
			t.Errorf("t=%d 第一点最深色下降=%.0f，want≈55（.3→1 的1s linear上升）", 16+i*216, drop)
		}
		previousAngle, previousDark = angle, dark
		if i < 3 {
			tt.Advance(200 * time.Millisecond)
		}
	}

	// 880ms：四点 opacity 已按延迟错开；从最亮点（delay0）顺时针走，
	// 依次应为点2(.4s)、点3(.8s)、点4(1.2s)，墨色逐级变浅。
	tt.Advance(200 * time.Millisecond)
	_, cx, cy, dots := uiuxSpinnerSample(t, tt, "t880")
	if len(dots) != 4 {
		t.Fatalf("t880 应恰有四个独立圆点，实际=%d", len(dots))
	}
	darkest := uiuxSpinnerDarkest(dots)
	base := uiuxSpinnerAngle(darkest, cx, cy)
	sort.Slice(dots, func(i, j int) bool {
		oi := uiuxSpinnerAngle(dots[i], cx, cy) - base
		if oi < 0 {
			oi += 360
		}
		oj := uiuxSpinnerAngle(dots[j], cx, cy) - base
		if oj < 0 {
			oj += 360
		}
		return oi < oj
	})
	for i := 1; i < 4; i++ {
		if dots[i].darkest <= dots[i-1].darkest {
			t.Errorf("t880 顺时针四点 darkest=%d→%d→%d→%d，应严格递增（延迟0/.4/.8/1.2s）",
				dots[0].darkest, dots[1].darkest, dots[2].darkest, dots[3].darkest)
			break
		}
	}
	if dots[0].darkest > 450 || dots[3].darkest < 648 || dots[1].darkest-dots[0].darkest < 60 || dots[2].darkest-dots[1].darkest < 60 {
		t.Errorf("t880 相位差不明显：darkest=%d→%d→%d→%d（首点应最亮<450，末点还在基线≈654）",
			dots[0].darkest, dots[1].darkest, dots[2].darkest, dots[3].darkest)
	}

	// 再 336ms 到 1216ms：旋转正好一圈，几何与初态一致但脉冲相位未重置。
	tt.Advance(320 * time.Millisecond)
	bounds, cx, cy, dots := uiuxSpinnerSample(t, tt, "t1216")
	if len(dots) != 4 {
		t.Fatalf("t1216 应恰有四个独立圆点，实际=%d", len(dots))
	}
	if cx != centerX || cy != centerY || math.Abs(float64(bounds.W-firstBounds.W)) > 0.05 {
		t.Errorf("1.2s 后应回到同一旋转相位：bounds其初态=%+v 现在=%+v center=(%d,%d) want(%d,%d)",
			firstBounds, bounds, cx, cy, centerX, centerY)
	}
	if got, want := uiuxSpinnerSorted(dots, cx, cy), uiuxSpinnerSorted(initial, centerX, centerY); len(got) != len(want) {
		t.Fatalf("1.2s 后圆点数目改变：%d != %d", len(got), len(want))
	} else {
		for i := range got {
			if absInt(got[i].x-want[i].x) > 1 || absInt(got[i].y-want[i].y) > 1 {
				t.Errorf("1.2s 一圈后第%d点质心=(%d,%d)，初态=(%d,%d)，应回到同角位置", i, got[i].x, got[i].y, want[i].x, want[i].y)
			}
		}
	}
	oneTurn := uiuxCopy(tt.Image())

	// 全部点的首次 Delay 已结束；再整6s（5圈旋转、每点3个2s脉冲周期）
	// 应逐像素回到1216ms。覆盖“循环是否真的无限并保持一致”而避开初始
	// 延迟保持段造成的非周期瞬态。
	tt.Advance(5984 * time.Millisecond)
	_, cx2, cy2, dots2 := uiuxSpinnerSample(t, tt, "t7216")
	if cx2 != centerX || cy2 != centerY || len(dots2) != 4 {
		t.Errorf("稳态6s后中心/点数改变：center=(%d,%d) dots=%d want(%d,%d)/4", cx2, cy2, len(dots2), centerX, centerY)
	}
	if !bytes.Equal(oneTurn.Pix, tt.Image().Pix) {
		t.Error("1216ms→7216ms 整6s（旋转5圈、脉冲3周期）逐像素未回到同一稳态")
	}
	if !tt.Animating() || !tt.FrameRequested() {
		t.Error("Spinner 稳态循环应持续请求帧")
	}
}

// TestUIUXSpinnerFourDotReduceMotion：旋转在 ReduceMotion 时直接到
// 405°≡45° 并定格（上下左右轴向四点的几何恒定）；四点的透明度脉冲因
// KeyframeOptions.NonMotion 仍以1s alternate继续，所以仍在请求帧。
func TestUIUXSpinnerFourDotReduceMotion(t *testing.T) {
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Padding(24)).Children(func() {
			ant.Spinner()
		})
	}, 200, 120)
	defer tt.Close()
	tt.SetReduceMotion(true)
	tt.Frame()
	_, cx, cy, initial := uiuxSpinnerSample(t, tt, "rm16")
	if len(initial) != 4 {
		t.Fatalf("ReduceMotion 下应仍有四个独立圆点，实际=%d", len(initial))
	}
	if !tt.Animating() || !tt.FrameRequested() {
		t.Fatal("ReduceMotion 下 NonMotion 的 opacity 脉冲仍应请求帧")
	}
	initialSorted := uiuxSpinnerSorted(initial, cx, cy)
	firstDark := float64(uiuxSpinnerDarkest(initial).darkest)
	for i, d := range initial {
		dx, dy := absInt(d.x-cx), absInt(d.y-cy)
		// 45°旋转后四点分别落在上/右/下/左：长轴应为横向或纵向。
		if dx > dy {
			if dy > 1 {
				t.Errorf("ReduceMotion 初态第%d点 rel=(%d,%d)，应为水平轴向（旋转应定格45°）", i, d.x-cx, d.y-cy)
			}
		} else if dx > 1 {
			t.Errorf("ReduceMotion 初态第%d点 rel=(%d,%d)，应为垂直轴向（旋转应定格45°）", i, d.x-cx, d.y-cy)
		}
	}
	previous := firstDark
	for step := 1; step <= 2; step++ {
		tt.Advance(200 * time.Millisecond)
		_, cxNow, cyNow, dots := uiuxSpinnerSample(t, tt, []string{"rm232", "rm448"}[step-1])
		if len(dots) != 4 {
			t.Fatalf("ReduceMotion t=%d 应仍有四个独立圆点，实际=%d", 16+step*216, len(dots))
		}
		if cxNow != cx || cyNow != cy {
			t.Errorf("ReduceMotion 中心漂移：want (%d,%d)，got (%d,%d)", cx, cy, cxNow, cyNow)
		}
		sorted := uiuxSpinnerSorted(dots, cx, cy)
		for i := range sorted {
			if absInt(sorted[i].x-initialSorted[i].x) > 1 || absInt(sorted[i].y-initialSorted[i].y) > 1 {
				t.Errorf("ReduceMotion t=%d 第%d点位置从(%d,%d)变为(%d,%d)，旋转应定格",
					16+step*216, i, initialSorted[i].x, initialSorted[i].y, sorted[i].x, sorted[i].y)
			}
		}
		dark := float64(uiuxSpinnerDarkest(dots).darkest)
		if drop := previous - dark; drop < 45 || drop > 65 {
			t.Errorf("ReduceMotion t=%d 透明度脉冲应继续变亮：darkest %.0f→%.0f，下降%.0f want≈55",
				16+step*216, previous, dark, drop)
		}
		previous = dark
		if !tt.Animating() || !tt.FrameRequested() {
			t.Errorf("ReduceMotion t=%d 的非停电脉冲仍应请求帧", 16+step*216)
		}
	}
}
