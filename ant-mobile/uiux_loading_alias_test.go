package antmobile

import (
	"bytes"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// renderLoading 在相同窗口/布局/主题下构建一个加载指示，供别名逐字节比较。
func renderLoading(build func() ui.Element) *ui.Tester {
	return ui.NewTester(func() {
		Apply(Light())
		ui.Column().Style(s.Padding(24), s.Gap(12)).Children(func() { build() })
	}, 220, 160)
}

// TestUIUXMobileLoadingAliasDot：antd-mobile 5.43.0 es/components/loading/index.js
// 是已弃用旧入口，默认导出 DotLoading；本地 Loading 原误返回 SpinLoading
// 的环弧。修正后同参数 Loading 与 DotLoading 逐字节一致，且不等于 SpinLoading。
func TestUIUXMobileLoadingAliasDot(t *testing.T) {
	cases := []struct {
		name string
		opts []LoadingOption
	}{
		{"default", nil},
		{"size20", []LoadingOption{LoadingSizeDIP(20)}},
		{"colorSize28", []LoadingOption{LoadingColor(s.RGB(22, 119, 255)), LoadingSizeDIP(28)}},
		{"textAria", []LoadingOption{LoadingText("正在加载…"), LoadingAriaLabel("加载中")}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			opts := tc.opts
			ttL := renderLoading(func() ui.Element { return Loading(opts...) })
			defer ttL.Close()
			ttD := renderLoading(func() ui.Element { return DotLoading(opts...) })
			defer ttD.Close()
			ttS := renderLoading(func() ui.Element { return SpinLoading(opts...) })
			defer ttS.Close()
			for _, tt := range []*ui.Tester{ttL, ttD, ttS} {
				tt.Frame()
			}
			if !bytes.Equal(ttL.Image().Pix, ttD.Image().Pix) {
				t.Errorf("%s: Loading 与 DotLoading 首帧像素应完全一致", tc.name)
			}
			if bytes.Equal(ttL.Image().Pix, ttS.Image().Pix) {
				t.Errorf("%s: Loading 仍与 SpinLoading 像素相同（旧误解：环弧别名）", tc.name)
			}
			if _, ok := ttL.AccessByRole(ui.RoleProgress, ""); ok {
				t.Errorf("%s: DotLoading 的旧别名不应出现 SpinLoading 的 RoleProgress", tc.name)
			}
			if _, ok := ttS.AccessByRole(ui.RoleProgress, ""); !ok {
				t.Errorf("%s: 对照 SpinLoading 应有 RoleProgress", tc.name)
			}
			// 三点跳动是 p.Now 驱动的确定性 SMIL 等效动画；两个独立 Tester 时钟相同，
			// 同时推进后也应逐字节一致（包括文本/颜色/尺寸选项）。
			ttL.Advance(300 * time.Millisecond)
			ttD.Advance(300 * time.Millisecond)
			if !bytes.Equal(ttL.Image().Pix, ttD.Image().Pix) {
				t.Errorf("%s: +316ms 后 Loading 与 DotLoading 仍应逐像素一致", tc.name)
			}
		})
	}
}
