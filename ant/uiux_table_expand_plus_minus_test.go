package ant_test

import (
	"image/color"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
)

// uiuxTableExpandInkRuns 在展开按钮内缩3px的区域中按 255-R 累加墨迹权重
// （深灰 Text 与蓝色 hover/focus 链接线都可测），返回单行/单列最大权重。
// 方框内「+」竖线是全色实线而横线常被抗锯齿摊薄，列权重>行权重；
// 「−」只有横线，行权重>列权重。
func uiuxTableExpandInkRuns(tt *ui.Tester, b ui.Rect) (maxRow, maxCol int) {
	img := tt.Image()
	for y := int(b.Y) + 3; y < int(b.Y+b.H)-3; y++ {
		row := 0
		for x := int(b.X) + 3; x < int(b.X+b.W)-3; x++ {
			c := img.RGBAAt(x, y)
			row += 255 - int(c.R)
		}
		if row > maxRow {
			maxRow = row
		}
	}
	for x := int(b.X) + 3; x < int(b.X+b.W)-3; x++ {
		col := 0
		for y := int(b.Y) + 3; y < int(b.Y+b.H)-3; y++ {
			c := img.RGBAAt(x, y)
			col += 255 - int(c.R)
		}
		if col > maxCol {
			maxCol = col
		}
	}
	return maxRow, maxCol
}

func uiuxExpandIsBlue(c color.RGBA) bool {
	return int(c.B)-int(c.R) >= 50 && int(c.B)-int(c.G) >= 20
}

func uiuxExpandIsWhite(c color.RGBA) bool {
	return c.R >= 250 && c.G >= 250 && c.B >= 250
}

// TestUIUXTableExpandArrowRotation：antd 6.7.2 table/ExpandIcon.js 的空 button
// 由 table/style/expand.js:47-90 的 border + ::before/::after 画成：
//   - 逻辑框 expandIconSize=17、圆角6、scale(16/17) 后视觉16×16；
//   - 折叠：before rotate(-180deg)、after rotate(0deg)，合成方框加号+；
//   - 展开：before rotate(0deg)、after rotate(90deg)，合成方框减号−；
//   - 两条线各自 transition: transform 300ms ease-out，中间有两条斜线。
//
// 旧实现把 Right chevron 旋转90°近似已是可见差异。此测锁定新几何、300ms
// 中间帧（不能硬切）与 展开+/收起− 的往返，不绑具体实现。
func TestUIUXTableExpandArrowRotation(t *testing.T) {
	children := func(row int) []int {
		if row == 0 {
			return []int{1, 2}
		}
		return nil
	}
	cols := []ant.TableColumn{{Title: "名称"}, {Title: "大小", Width: 90}}
	rows := [][]string{{"父级", ""}, {"子A", "1"}, {"子B", "2"}}
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Padding(16), s.Width(s.Fill)).Children(func() {
			ant.Table(cols, rows, ant.TableExpandable(children, nil))
		})
	}, 600, 320)
	defer tt.Close()
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()
	btn, ok := tt.AccessByRole(ui.RoleButton, ant.DefaultLocale().TableExpand)
	if !ok {
		t.Fatal("找不到「展开行」按钮")
	}
	b := btn.Bounds
	if b.W != 16 || b.H != 16 {
		t.Fatalf("展开按钮视觉 bounds=%+v，want 16×16（antd scale 16/17 后）", b)
	}
	img := tt.Image()
	top := img.RGBAAt(int(b.X+b.W/2), int(b.Y))
	bottom := img.RGBAAt(int(b.X+b.W/2), int(b.Y+b.H)-1)
	if uiuxExpandIsWhite(top) || uiuxExpandIsWhite(bottom) {
		t.Fatalf("折叠按钮应有方框描边，top=%v bottom=%v", top, bottom)
	}
	if corner := img.RGBAAt(int(b.X), int(b.Y)); !uiuxExpandIsWhite(corner) {
		t.Fatalf("圆角外角应为白底，got %v", corner)
	}
	if bg := img.RGBAAt(int(b.X)+4, int(b.Y)+4); !uiuxExpandIsWhite(bg) {
		t.Fatalf("展开按钮内部底色应为 Surface 白，got %v", bg)
	}
	idleRow, idleCol := uiuxTableExpandInkRuns(tt, b)
	if idleRow <= 0 || idleCol <= idleRow {
		t.Fatalf("折叠方框内应为「+」：行权重=%d、列权重=%d（want 列>行）", idleRow, idleCol)
	}

	if err := tt.Click(ant.DefaultLocale().TableExpand); err != nil {
		t.Fatalf("点击「展开行」失败：%v", err)
	}
	tt.Frame()
	if !tt.FrameRequested() {
		t.Fatal("展开应为两线启动 300ms transform 过渡")
	}
	expandFrames := make([][2]int, 0, 12)
	for n := 0; n < 40 && tt.FrameRequested(); n++ {
		tt.Advance(16 * time.Millisecond)
		r, c := uiuxTableExpandInkRuns(tt, b)
		expandFrames = append(expandFrames, [2]int{r, c})
	}
	if tt.FrameRequested() {
		t.Fatal("Table 展开形变超过预期帧仍未停稳")
	}
	if len(expandFrames) < 6 {
		t.Fatalf("展开只得 %d 帧，应经过多帧300ms ease-out而非硬切", len(expandFrames))
	}
	openRow, openCol := uiuxTableExpandInkRuns(tt, b)
	if openCol <= 0 || openRow <= openCol {
		t.Fatalf("展开方框内应为「−」：行权重=%d、列权重=%d（want 行>列）", openRow, openCol)
	}
	foundMid := false
	for _, sample := range expandFrames {
		if sample != [2]int{idleRow, idleCol} && sample != [2]int{openRow, openCol} {
			foundMid = true
			break
		}
	}
	if !foundMid {
		t.Fatalf("展开两线应经过斜向中间态：初态=%v 终态=%v samples=%v", [2]int{idleRow, idleCol}, [2]int{openRow, openCol}, expandFrames)
	}
	openInk := tt.Image().RGBAAt(int(b.X+b.W/2), int(b.Y+b.H/2))
	if !uiuxExpandIsBlue(openInk) {
		t.Fatalf("点击后的展开按钮应处于 hover/focus 链接色，中心=%v", openInk)
	}
	// 鼠标移出仍保留点击后的焦点；`:focus` 与 `:hover` 同为 colorLinkHover。
	tt.MoveTo(ui.Point{X: 300, Y: b.Y + b.H/2})
	tt.Advance(400 * time.Millisecond)
	if focusInk := tt.Image().RGBAAt(int(b.X+b.W/2), int(b.Y+b.H/2)); !uiuxExpandIsBlue(focusInk) {
		t.Fatalf("点击聚焦后移出应保持 focus 链接色，中心=%v", focusInk)
	}
	if !tt.HasExactText("子A") || !tt.HasExactText("子B") {
		t.Fatal("展开后应显示子行（展开语义不变）")
	}
	if !tt.HasText(ant.DefaultLocale().TableCollapse) {
		t.Fatal("展开后按钮应改读屏名「收起行」")
	}

	if err := tt.Click(ant.DefaultLocale().TableCollapse); err != nil {
		t.Fatalf("点击「收起行」失败：%v", err)
	}
	tt.Frame()
	if !tt.FrameRequested() {
		t.Fatal("收起应为两条线启动 300ms 回程过渡")
	}
	collapseFrames := make([][2]int, 0, 12)
	for n := 0; n < 40 && tt.FrameRequested(); n++ {
		tt.Advance(16 * time.Millisecond)
		r, c := uiuxTableExpandInkRuns(tt, b)
		collapseFrames = append(collapseFrames, [2]int{r, c})
	}
	if tt.FrameRequested() {
		t.Fatal("Table 收起形变超过预期帧仍未停稳")
	}
	if len(collapseFrames) < 6 {
		t.Fatalf("收起只得 %d 帧，应经过多帧300ms ease-out", len(collapseFrames))
	}
	backRow, backCol := uiuxTableExpandInkRuns(tt, b)
	if backRow <= 0 || backCol <= backRow {
		t.Fatalf("收起后应回到「+」：行权重=%d、列权重=%d（want 列>行）", backRow, backCol)
	}
	foundMid = false
	for _, sample := range collapseFrames {
		if sample != [2]int{openRow, openCol} && sample != [2]int{backRow, backCol} {
			foundMid = true
			break
		}
	}
	if !foundMid {
		t.Fatalf("收起两线应经过中间态：终态=%v samples=%v", [2]int{backRow, backCol}, collapseFrames)
	}
	if tt.HasExactText("子A") || tt.HasExactText("子B") {
		t.Fatal("收起后子行应隐藏（展开语义不变）")
	}
}

// TestUIUXTableExpandIconHoverColorTransition：expand.js:48 把空 button 交给
// operationUnit(token)：transition: all 300ms CSS ease；idle 描边用
// tableBorderColor/colorBorderSecondary（本地248像素抗锯齿）、两线继承 Text；
// hover/focus 用 colorLinkHover（本地 HoverLightColor(Accent)），active 用
// colorLinkActive；描边与两线通过 currentcolor 同步变色。背景始终固定
// tableExpandIconBg=colorBgContainer（Surface），不能像旧近似那样 hover 成
// FillSecondary。此测锁定灰色→蓝色300ms中间帧、移出回程、focus 路径与白底不变。
func TestUIUXTableExpandIconHoverColorTransition(t *testing.T) {
	children := func(row int) []int {
		if row == 0 {
			return []int{1, 2}
		}
		return nil
	}
	cols := []ant.TableColumn{{Title: "名称"}, {Title: "大小", Width: 90}}
	rows := [][]string{{"父级", ""}, {"子A", "1"}, {"子B", "2"}}
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Padding(16), s.Width(s.Fill)).Children(func() {
			ant.Table(cols, rows, ant.TableExpandable(children, nil))
		})
	}, 600, 320)
	defer tt.Close()
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()
	btn, ok := tt.AccessByRole(ui.RoleButton, ant.DefaultLocale().TableExpand)
	if !ok {
		t.Fatal("找不到「展开行」按钮")
	}
	b := btn.Bounds
	if b.W != 16 || b.H != 16 {
		t.Fatalf("展开按钮 bounds=%+v，want 16×16", b)
	}
	cx, cy := int(b.X+b.W/2), int(b.Y+b.H/2)
	ex, ey := int(b.X+b.W/2), int(b.Y)
	bx, by := int(b.X)+4, int(b.Y)+4
	line := func() color.RGBA { return tt.Image().RGBAAt(cx, cy) }
	edge := func() color.RGBA { return tt.Image().RGBAAt(ex, ey) }
	back := func() color.RGBA { return tt.Image().RGBAAt(bx, by) }
	idleLine, idleEdge := line(), edge()
	if idleLine.R >= 80 || uiuxExpandIsBlue(idleLine) {
		t.Fatalf("idle 两线应继承深色 Text，got %v", idleLine)
	}
	if uiuxExpandIsBlue(idleEdge) {
		t.Fatalf("idle 描边应为中性 BorderSecondary，got %v", idleEdge)
	}
	if !uiuxExpandIsWhite(back()) {
		t.Fatalf("idle 按钮底色应为 Surface 白，got %v", back())
	}

	tt.MoveTo(ui.Point{X: b.X + b.W/2, Y: b.Y + b.H/2})
	if !tt.Animating() || !tt.FrameRequested() {
		t.Fatal("移入展开按钮应启动 300ms 链接色补间")
	}
	tt.Frame()
	firstLine, firstEdge := line(), edge()
	if firstLine == idleLine && firstEdge == idleEdge {
		t.Fatal("hover 首帧应已是中间色，不能硬切")
	}
	hoverFrames := [][2]color.RGBA{{firstLine, firstEdge}}
	for n := 0; n < 40 && tt.FrameRequested(); n++ {
		tt.Advance(16 * time.Millisecond)
		hoverFrames = append(hoverFrames, [2]color.RGBA{line(), edge()})
	}
	if tt.FrameRequested() {
		t.Fatal("展开按钮 hover 颜色超过预期帧仍未停稳")
	}
	if len(hoverFrames) < 6 {
		t.Fatalf("hover 只得 %d 帧，应经过多帧300ms ease而非硬切", len(hoverFrames))
	}
	hoverLine, hoverEdge := line(), edge()
	if !uiuxExpandIsBlue(hoverLine) || !uiuxExpandIsBlue(hoverEdge) {
		t.Fatalf("hover 终态描边与两线应同为链接蓝：line=%v edge=%v", hoverLine, hoverEdge)
	}
	foundMid := false
	for _, sample := range hoverFrames {
		if sample[0] != idleLine && sample[0] != hoverLine {
			foundMid = true
			break
		}
	}
	if !foundMid {
		t.Fatalf("hover 应经过灰→蓝中间色：idle=%v hover=%v samples=%v", idleLine, hoverLine, hoverFrames)
	}
	if !uiuxExpandIsWhite(back()) {
		t.Fatalf("hover 时按钮背景应保持 Surface 白，不能变 FillSecondary：got %v", back())
	}

	// 移出按钮但仍停在行内：仅按钮颜色300ms回 idle（行 hover 不混淆按钮）。
	tt.MoveTo(ui.Point{X: 300, Y: b.Y + b.H/2})
	if !tt.Animating() || !tt.FrameRequested() {
		t.Fatal("移出展开按钮应启动300ms颜色回程")
	}
	tt.Frame()
	backFrames := []color.RGBA{line()}
	for n := 0; n < 40 && tt.FrameRequested(); n++ {
		tt.Advance(16 * time.Millisecond)
		backFrames = append(backFrames, line())
	}
	if tt.FrameRequested() {
		t.Fatal("展开按钮 hover 回程超过预期帧仍未停稳")
	}
	// 行仍在 hover（#fafafa）时，描边抗锯齿边缘会比白底 idle 低1级；先只
	// 要求线精确回 Text 且描边不再是链接蓝，把指针移出整行退掉行 hover 后
	// 再做与初始白底逐 RGB 相等的检查。
	if line() != idleLine || uiuxExpandIsBlue(edge()) {
		t.Fatalf("移出按钮终态应回中性 idle：line=%v edge=%v，want line=%v", line(), edge(), idleLine)
	}
	foundMid = false
	for _, sample := range backFrames {
		if sample != idleLine && sample != hoverLine {
			foundMid = true
			break
		}
	}
	if !foundMid {
		t.Fatal("hover 回程应经过中间色而非硬切")
	}
	tt.MoveTo(ui.Point{X: 300, Y: 8})
	tt.Advance(400 * time.Millisecond)
	if line() != idleLine || edge() != idleEdge {
		t.Fatalf("移出整行并退掉行 hover 后应精确回白底 idle：line=%v edge=%v，want %v / %v", line(), edge(), idleLine, idleEdge)
	}

	// operationUnit 的 focus 与 hover 同用 colorLinkHover；Tester.Focus 给键盘焦点。
	if err := tt.Focus(ant.DefaultLocale().TableExpand); err != nil {
		t.Fatalf("聚焦展开按钮失败：%v", err)
	}
	if !tt.Animating() || !tt.FrameRequested() {
		t.Fatal("聚焦展开按钮应启动300ms link hover色补间")
	}
	tt.Frame()
	focusFrames := []color.RGBA{line()}
	for n := 0; n < 40 && tt.FrameRequested(); n++ {
		tt.Advance(16 * time.Millisecond)
		focusFrames = append(focusFrames, line())
	}
	if tt.FrameRequested() {
		t.Fatal("展开按钮 focus 颜色超过预期帧仍未停稳")
	}
	if !uiuxExpandIsBlue(line()) {
		t.Fatalf("focus 下描边/两线也应 currentcolor 链接蓝，got %v", line())
	}
	foundMid = false
	for _, sample := range focusFrames {
		if sample != idleLine && sample != hoverLine {
			foundMid = true
			break
		}
	}
	if !foundMid {
		t.Fatal("focus 颜色应经过中间色而非硬切")
	}
}
