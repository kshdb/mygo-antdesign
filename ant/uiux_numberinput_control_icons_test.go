package ant_test

import (
	"bytes"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
)

func uiuxNumberInputIconSnapshot(t *testing.T, opts ...ant.ControlOption) (up, down []byte, upInk, downInk int) {
	t.Helper()
	v := ui.NewSignal(12.0)
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Padding(24)).Children(func() {
			all := []ant.ControlOption{ant.NumberRange(0, 99), ant.NumberStep(1), ant.AriaLabel("数量")}
			all = append(all, opts...)
			ant.NumberInput(v, all...)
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
	tt.MoveTo(input.Center())
	tt.Frame()
	tt.Advance(240 * time.Millisecond)
	inc, hasInc := tt.AccessByRole(ui.RoleButton, ant.DefaultLocale().NumberIncrease)
	dec, hasDec := tt.AccessByRole(ui.RoleButton, ant.DefaultLocale().NumberDecrease)
	if !hasInc || !hasDec {
		t.Fatalf("hover 停稳后缺步进按钮：inc=%v dec=%v", hasInc, hasDec)
	}
	img := tt.Image()
	capture := func(r ui.Rect) (pixels []byte, ink int) {
		for y := int(r.Y); y < int(r.Y+r.H); y++ {
			for x := int(r.X); x < int(r.X+r.W); x++ {
				c := img.RGBAAt(x, y)
				pixels = append(pixels, c.R, c.G, c.B, c.A)
				if c.R < 230 && c.G < 230 && c.B < 230 {
					ink++
				}
			}
		}
		return pixels, ink
	}
	up, upInk = capture(inc.Bounds)
	down, downInk = capture(dec.Bounds)
	return up, down, upInk, downInk
}

// TestUIUXNumberInputControlIcons：antd 6.7.2 input-number/index.js:85-87
// 的 controls 对象可分别用 upIcon/downIcon 覆盖默认 UpOutlined/DownOutlined，
// 未设或空则回落默认（|| upIcon）。本地以 NumberInputUpIcon/NumberInputDownIcon
// 接收 ant SVG 常量；测试在同一 360×180 Light、hover 240ms停稳的展开按钮上
// 抓RGBA，确认两侧独立替换、空串回落默认，且字形确实有深色 ink。
func TestUIUXNumberInputControlIcons(t *testing.T) {
	defaultUp, defaultDown, _, _ := uiuxNumberInputIconSnapshot(t)
	for _, tc := range []struct {
		name        string
		opts        []ant.ControlOption
		upChanges   bool
		downChanges bool
	}{
		{"custom-plus-minus", []ant.ControlOption{ant.NumberInputUpIcon(ant.Plus), ant.NumberInputDownIcon(ant.Minus)}, true, true},
		{"only-up-plus", []ant.ControlOption{ant.NumberInputUpIcon(ant.Plus)}, true, false},
		{"only-down-minus", []ant.ControlOption{ant.NumberInputDownIcon(ant.Minus)}, false, true},
		{"empty-falls-back", []ant.ControlOption{ant.NumberInputUpIcon(""), ant.NumberInputDownIcon("")}, false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			up, down, upInk, downInk := uiuxNumberInputIconSnapshot(t, tc.opts...)
			if upInk == 0 || downInk == 0 {
				t.Fatalf("展开按钮步进字形无墨迹：upInk=%d downInk=%d", upInk, downInk)
			}
			if got := !bytes.Equal(up, defaultUp); got != tc.upChanges {
				t.Errorf("上步进按钮相对默认字形改变=%v，want %v", got, tc.upChanges)
			}
			if got := !bytes.Equal(down, defaultDown); got != tc.downChanges {
				t.Errorf("下步进按钮相对默认字形改变=%v，want %v", got, tc.downChanges)
			}
		})
	}
}
