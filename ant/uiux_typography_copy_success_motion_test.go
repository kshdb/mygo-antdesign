package ant_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
)

// TestUIUXTypographyCopySuccessColorTransition：antd 6.7.2 Typography 的复制
// 按钮复用 operationUnit（typography/style/index.js:59-76，transition: all
// motionDurationSlow → 300ms、缺省 CSS ease）。CopyBtn.js:37-45 在 copied 时给
// 同一按钮加 copy-success 类并换 Check 图标；getCopyableStyles 让该态及 hover
// 都为 colorSuccess，所以实际颜色由 colorLink/hover 沿300ms补间到 success，
// 3 秒到期去类时再从 success 补间回链接色。本地两态用 ui.Show 重建分支，
// 原实现点击首帧直接从链接蓝总和402跳到成功绿304、Animating=false。
// 现给新分支一个 32ms 的两阶段起点：先以旧态色绘制，再把目标切成新态色，
// 借既有 typographyActionMotion Colors 做双向补间；首屏普通按钮不走该路径。
func TestUIUXTypographyCopySuccessColorTransition(t *testing.T) {
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ui.Row().Style(s.Padding(20)).Children(func() {
			ant.Paragraph("订单号 202411260001", ant.TextCopyable())
		})
	}, 480, 120)
	defer tt.Close()
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()
	btn, ok := tt.AccessByRole(ui.RoleButton, ant.DefaultLocale().Copy)
	if !ok {
		t.Fatal("找不到复制按钮")
	}
	minSum := func() int { return uploadMinRGBSum(tt.Image(), btn.Bounds) }
	before := minSum()
	if before < 395 || before > 410 {
		t.Fatalf("初始复制按钮应为 colorLink 蓝，minSum=%d", before)
	}
	if tt.FrameRequested() {
		t.Fatal("初始普通复制按钮不应误播回程或入场")
	}

	tt.ClickAt(ui.Point{X: btn.Bounds.X + btn.Bounds.W/2, Y: btn.Bounds.Y + btn.Bounds.H/2})
	if _, ok := tt.AccessByRole(ui.RoleButton, ant.DefaultLocale().CopySuccess); !ok {
		t.Fatal("点击复制后未切到成功按钮")
	}
	clickStart := minSum()
	if clickStart < 390 || clickStart > 410 {
		t.Fatalf("成功切换首帧应仍以旧链接蓝起步，minSum=%d（旧实现直接304）", clickStart)
	}
	successSamples := []int{clickStart}
	successFinal := 0
	settledSuccess := false
	for i := 0; i < 30; i++ {
		tt.Frame()
		cur := minSum()
		successSamples = append(successSamples, cur)
		if !tt.Animating() && cur <= 320 {
			successFinal = cur
			settledSuccess = true
			break
		}
	}
	if !settledSuccess {
		t.Fatalf("复制成功颜色未在预期帧内收敛到 success：samples=%v", successSamples)
	}
	if successFinal < 295 || successFinal > 315 {
		t.Errorf("成功态终态应为 colorSuccess（minSum 约304），实际=%d samples=%v", successFinal, successSamples)
	}
	successMiddle := false
	for _, v := range successSamples[1:] {
		if v != clickStart && v != successFinal {
			successMiddle = true
			break
		}
	}
	if !successMiddle {
		t.Fatalf("复制成功应经过蓝→绿中间色：samples=%v", successSamples)
	}

	// 指针仍停在按钮上；等到3秒到期，逐帧找 Copy 标签重新出现的第一帧。
	reverted := false
	for i := 0; i < 230; i++ {
		tt.Frame()
		if _, ok := tt.AccessByRole(ui.RoleButton, ant.DefaultLocale().Copy); ok {
			reverted = true
			break
		}
	}
	if !reverted {
		t.Fatal("3秒后未恢复普通复制按钮")
	}
	revertStart := minSum()
	if revertStart < 295 || revertStart > 330 {
		t.Fatalf("恢复首帧应从成功绿起步，minSum=%d（旧实现无成功绿回程）", revertStart)
	}
	revertSamples := []int{revertStart}
	revertFinal := 0
	settledRevert := false
	for i := 0; i < 30; i++ {
		tt.Frame()
		cur := minSum()
		revertSamples = append(revertSamples, cur)
		if !tt.Animating() && cur >= 530 {
			revertFinal = cur
			settledRevert = true
			break
		}
	}
	if !settledRevert {
		t.Fatalf("3秒恢复后颜色未在预期帧内回到悬停链接色：samples=%v", revertSamples)
	}
	if revertFinal < 530 || revertFinal > 550 {
		t.Errorf("恢复终态应为 hover colorLinkHover（minSum 约540），实际=%d samples=%v", revertFinal, revertSamples)
	}
	revertMiddle := false
	for _, v := range revertSamples[1:] {
		if v != revertStart && v != revertFinal {
			revertMiddle = true
			break
		}
	}
	if !revertMiddle {
		t.Fatalf("3秒恢复应经过绿→链接中间色：samples=%v", revertSamples)
	}
}
