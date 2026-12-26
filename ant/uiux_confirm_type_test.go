package ant_test

import (
	"bytes"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
)

// TestUIUXConfirmType：antd 6.7.2 modal/ConfirmDialog.js:53-69 按 type 选择
// Filled 图标：info→InfoCircleFilled、success→CheckCircleFilled、
// error→CloseCircleFilled，其余（warning/confirm）→ExclamationCircleFilled；
// modal/style/confirm.js:84-94 给 body > icon 按类型上 colorError/
// colorWarning/colorInfo/colorSuccess。本地 Confirm 原固定 Warning，新增
// ConfirmType(Status) 复用 Alert 的 alertGlyph/alertColor 四语义图标：
// Info 用主色（antd colorInfo 同向）、Success/Warning/Error 分别主题 Success/
// Warning/Error。默认/零值/未知值仍 Warning，普通 Modal 忽略。
func TestUIUXConfirmType(t *testing.T) {
	render := func(t *testing.T, typ ...ant.Status) (*ui.Tester, *ui.Signal[bool]) {
		t.Helper()
		open := ui.NewSignal(true)
		opts := []ant.ModalOption{}
		if len(typ) > 0 {
			opts = append(opts, ant.ConfirmType(typ[0]))
		}
		tt := ui.NewTester(func() {
			ant.Apply(ant.Light())
			ant.Confirm(open, "删除项目", append([]ant.ModalOption{ant.ConfirmContent("此操作不可撤销，是否继续？")}, opts...)...)
		}, 900, 600)
		tt.SetLocale("zh-Hans")
		tt.Frame()
		tt.Frame()
		fbuxSettle(tt, 500*time.Millisecond)
		return tt, open
	}
	defaultTT, _ := render(t)
	defer defaultTT.Close()
	defaultImg := append([]byte(nil), defaultTT.Image().Pix...)

	for _, tc := range []struct {
		name string
		typ  ant.Status
		// info 在 ui 主题用 Accent/Primary；Light 默认与 AntToken.Info 同值。
		want func() s.Color
	}{
		{"info", ant.StatusInfo, func() s.Color { return ant.Light().Info }},
		{"success", ant.StatusSuccess, func() s.Color { return ant.Light().Success }},
		{"error", ant.StatusError, func() s.Color { return ant.Light().Error }},
		{"warning", ant.StatusWarning, func() s.Color { return ant.Light().Warning }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tt, _ := render(t, tc.typ)
			defer tt.Close()
			title := fbuxRect(t, tt, "删除项目")
			// 与既有 FB-03 默认 Confirm 相同采样点：图标左侧内缘（避开中间
			// 白色勾/叉/感叹号/信息点），语义圆盘应是对应主题色。
			r, g, b := fbuxPixel(tt, title.X-29, title.Y+title.H/2)
			want := tc.want()
			if !fbuxNearRGB(r, g, b, want, 14) {
				t.Errorf("ConfirmType(%s) 图标像素=(%d,%d,%d)，want 语义色=(%d,%d,%d)", tc.name, r, g, b, want.R, want.G, want.B)
			}
			if tc.typ == ant.StatusWarning {
				if !bytes.Equal(tt.Image().Pix, defaultImg) {
					t.Error("显式 StatusWarning 应与默认 Confirm 逐字节一致")
				}
			} else if bytes.Equal(tt.Image().Pix, defaultImg) {
				t.Errorf("ConfirmType(%s) 视觉应与默认 warning 不同", tc.name)
			}
			// 图标仍为 22px；标题位置不应因类型切换变化（共用同一 badge 容器）。
			if title.X < 294 || title.X > 306 || title.Y < 108 || title.Y > 134 {
				t.Errorf("ConfirmType(%s) 标题位置=(%.1f,%.1f)，不应偏离默认≈(300,120)", tc.name, title.X, title.Y)
			}
		})
	}

	t.Run("zero-and-unknown-fall-back-to-warning", func(t *testing.T) {
		zero, _ := render(t, "")
		defer zero.Close()
		if !bytes.Equal(zero.Image().Pix, defaultImg) {
			t.Error("零值 ConfirmType 应与默认 warning 视觉一致")
		}
		unknown, _ := render(t, ant.Status("bogus"))
		defer unknown.Close()
		if !bytes.Equal(unknown.Image().Pix, defaultImg) {
			t.Error("未知 ConfirmType 应回退默认 warning")
		}
	})
}
