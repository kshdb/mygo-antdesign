package ant_test

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
)

// TestUIUXPaginationEllipsisFocusVisibleCrossfade：antd 6.7.2
// pagination/style/index.js:555-567 对 jump-prev/jump-next 声明
// `&:focus-visible, &:has(> :focus-visible)` 时同时把 link-icon 双箭头设 opacity1、
// ellipsis 设 opacity0，并给 jump 项 genFocusOutline(token)（3px colorPrimaryBorder、
// offset1）。本地 Round54/73 两层交叉淡出此前只由 hover.Get() 驱动：Tab 聚焦
// 省略号时只有主题焦点环，••• 到双箭头完全不切换（旧探针 ink 1286、FrameRequested=false）。
// 现 showIcons 用 hover||btn.FocusVisible 驱动 opacity/AccessHidden，仍走同一
// 200ms paginationJumpMotion；ring 仍由 ButtonBase 自动 offset1 环提供。
func TestUIUXPaginationEllipsisFocusVisibleCrossfade(t *testing.T) {
	dl := ant.DefaultLocale()
	page := ui.NewSignal(1)
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Padding(24), s.Width(700)).Children(func() {
			ant.Pagination(page, 42)
		})
	}, 800, 160)
	defer tt.Close()
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()

	// pageWindow(1,42) 的省略号与下一页箭头共用读屏名「下一页」；取最靠左的
	// 同名按钮为 jump-next 省略号（前五项页码 1..5 在它左侧）。
	var ellipsis ui.Rect
	for _, a := range tt.AccessAll() {
		if a.Role == ui.RoleButton && a.Name == dl.PaginationNext {
			if ellipsis.W == 0 || a.Bounds.X < ellipsis.X {
				ellipsis = a.Bounds
			}
		}
	}
	if ellipsis.W != 32 || ellipsis.H != 32 {
		t.Fatalf("省略号 bounds=%+v，want 32×32", ellipsis)
	}
	ink := func() int {
		img := uiuxCopy(tt.Image())
		sum := 0
		for y := int(ellipsis.Y); y < int(ellipsis.Y+ellipsis.H); y++ {
			for x := int(ellipsis.X); x < int(ellipsis.X+ellipsis.W); x++ {
				p := img.RGBAAt(x, y)
				if int(p.B) > int(p.R)+30 {
					sum += int(p.B) - int(p.R)
				}
			}
		}
		return sum
	}
	base := ink()
	if base > 1500 {
		t.Fatalf("静止省略号时双箭头蓝墨过多：%d（应是灰色 •••）", base)
	}
	if tt.FrameRequested() {
		t.Fatal("静止 Pagination 不应请求帧")
	}

	// Tab 顺序：1..5 → jump-next 省略号（第6站）。
	var focused ui.AccessInfo
	found := false
	for i := 1; i <= 6; i++ {
		tt.Key(0, ui.KeyTab)
		tt.Frame()
		for _, a := range tt.AccessAll() {
			if a.Focused && a.Role == ui.RoleButton && a.Name == dl.PaginationNext && a.Bounds == ellipsis {
				focused = a
				found = true
			}
		}
	}
	if !found || !focused.Focused {
		t.Fatalf("第6次 Tab 未聚焦省略号：%+v", focused)
	}
	if !tt.FrameRequested() {
		t.Fatal("省略号 keyboard FocusVisible 应启动双箭头/••• 200ms opacity 过渡")
	}
	early := ink()
	if early <= base+30 {
		t.Errorf("焦点后首帧蓝墨=%d，应已离开省略号基线 %d（旧实现只显示环、此处仍 %d）", early, base, base)
	}
	tt.Advance(96 * time.Millisecond)
	mid := ink()
	if mid <= early || mid <= base+300 {
		t.Errorf("焦点 96ms 后蓝墨=%d，应处于过渡中途（base=%d early=%d）", mid, base, early)
	}
	tt.Advance(164 * time.Millisecond)
	last := ink()
	if last <= base+1000 {
		t.Errorf("焦点 260ms 后蓝墨=%d，双箭头未显示完整（base=%d）", last, base)
	}
	if last <= mid {
		t.Errorf("焦点过渡完成后蓝墨=%d，应大于96ms中途值 %d", last, mid)
	}
	if tt.FrameRequested() {
		t.Fatal("省略号焦点交叉淡出 200ms 后应停帧")
	}

	// 焦点环仍为默认 offset1 的 3px #91caff，四边相对按钮 bounds 与旧探针一致。
	const ring = uint32(0x91caff)
	px := func(x, y int) uint32 { return uiuxPx(tt.Image(), float32(x), float32(y)) }
	cx, cy := int(ellipsis.X+ellipsis.W/2), int(ellipsis.Y+ellipsis.H/2)
	left, right := int(ellipsis.X), int(ellipsis.X+ellipsis.W)
	top, bottom := int(ellipsis.Y), int(ellipsis.Y+ellipsis.H)
	for _, off := range []int{-4, -3, -2} {
		if got := px(cx, top+off); got != ring {
			t.Errorf("省略号顶部焦点环 y%+d=%06x，want 91caff", off, got)
		}
		if got := px(left+off, cy); got != ring {
			t.Errorf("省略号左侧焦点环 x%+d=%06x，want 91caff", off, got)
		}
	}
	for _, off := range []int{1, 2, 3} {
		if got := px(right+off, cy); got != ring {
			t.Errorf("省略号右侧焦点环 x%+d=%06x，want 91caff", off, got)
		}
		if got := px(cx, bottom+off); got != ring {
			t.Errorf("省略号底部焦点环 y%+d=%06x，want 91caff", off, got)
		}
	}
	if got := px(cx, top-1); got != 0xffffff {
		t.Errorf("省略号环内侧间隔 y-1=%06x，want 白底", got)
	}

	// Tab 离开省略号（到下一页42）后，双箭头同样经 200ms 淡回 •••，停帧后
	// 蓝墨回基线；再次证明 FocusVisible（不是一次性硬切/仅 hover）驱动。
	tt.Key(0, ui.KeyTab)
	tt.Frame()
	if !tt.FrameRequested() {
		t.Fatal("焦点离开省略号后应启动双箭头→••• 的 200ms 回程")
	}
	var backs []int
	for i := 0; i < 30 && tt.FrameRequested(); i++ {
		tt.Advance(16 * time.Millisecond)
		backs = append(backs, ink())
	}
	backMid, sawBackMid := 0, false
	for _, v := range backs {
		if v > base+30 && v < last-100 {
			backMid, sawBackMid = v, true
		}
	}
	if !sawBackMid {
		t.Errorf("焦点离开后蓝墨未经过双箭头终值 %d 与省略号基线 %d 之间的中间量：%v", last, base, backs)
	}
	backLast := base
	if len(backs) > 0 {
		backLast = backs[len(backs)-1]
	}
	if backLast > base+60 {
		t.Errorf("焦点离开过渡结束蓝墨=%d，应回到省略号基线 %d（samples=%v）", backLast, base, backs)
	}
	if tt.FrameRequested() {
		t.Fatal("焦点离开后省略号淡回 200ms 应停帧")
	}
	t.Logf("Pagination focus crossfade ink: base=%d early=%d mid=%d last=%d backMid=%d backLast=%d backs=%v", base, early, mid, last, backMid, backLast, backs)
}
