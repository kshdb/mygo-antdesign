package ant_test

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
)

// TestUIUXTooltipHoverDelay100ms：antd 6.7.2 tooltip/index.js:76 默认
// mouseEnterDelay=0.1s；本库 bridge.go:43-45 已把 MyGo 原本600ms 的
// Theme.TooltipDelay 设为100ms。旧检查只在700ms后看“出现”，无法阻止
// 默认600ms回归。这里逐16ms帧量首次出现：MoveTo 自带第一帧（+16ms），
// 探针实测前6帧（96ms）没有，第7帧112ms才出现，符合100ms延迟加帧量化。
// mouseLeaveDelay=0.1s 尚受 MyGo TooltipBase 离开即 hide 限制（见 §157）。
func TestUIUXTooltipHoverDelay100ms(t *testing.T) {
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Padding(40)).Children(func() {
			ant.Tooltip("提示内容", func() {
				ant.Button("操作", ant.AriaLabel("操作目标"))
			})
		})
	}, 480, 220)
	defer tt.Close()
	tt.SetLocale("zh-Hans")
	tt.Frame()
	r, ok := tt.Find("操作目标")
	if !ok {
		t.Fatal("找不到 Tooltip 锚点")
	}
	hasTip := func() bool {
		for _, text := range tt.Texts() {
			if text == "提示内容" {
				return true
			}
		}
		return false
	}
	if hasTip() {
		t.Fatal("悬停前不应显示 Tooltip")
	}
	tt.MoveTo(r.Center()) // MoveTo 自带+16ms帧
	seenAt := time.Duration(0)
	for frame := 1; frame <= 16; frame++ {
		if hasTip() {
			seenAt = time.Duration(frame) * 16 * time.Millisecond
			break
		}
		tt.Frame()
	}
	if seenAt == 0 {
		t.Fatal("悬停256ms内 Tooltip 仍未出现")
	}
	if seenAt < 96*time.Millisecond || seenAt > 144*time.Millisecond {
		t.Fatalf("Tooltip 首次出现=%v，want 100ms延迟附近（96–144ms含16ms帧量化），旧600ms默认会落在约600ms", seenAt)
	}
	tt.Advance(500 * time.Millisecond)
	if !hasTip() {
		t.Fatal("悬停停稳后 Tooltip 不应消失")
	}
}
