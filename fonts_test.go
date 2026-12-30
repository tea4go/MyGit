package main

import (
	"encoding/json"
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"

	"mygit/internal/git"
)

func setTestFontFamilies(t *testing.T, fams []ui.FontFamily) {
	t.Helper()
	fontListMu.Lock()
	oldLoaded, oldLoading, oldCache, oldFn := fontListLoaded, fontListLoading, fontListCache, listFontFamilies
	fontListCache = slices.Clone(fams)
	fontListLoaded = true
	fontListLoading = false
	listFontFamilies = func() []ui.FontFamily { return slices.Clone(fams) }
	fontListMu.Unlock()
	t.Cleanup(func() {
		fontListMu.Lock()
		fontListLoaded, fontListLoading, fontListCache, listFontFamilies = oldLoaded, oldLoading, oldCache, oldFn
		fontListMu.Unlock()
	})
}

func saveAndRestoreFontPrefs(t *testing.T) {
	t.Helper()
	oldUIFont, oldUISize := prefs.UIFont, prefs.UIFontSize
	oldCodeFont, oldCodeSize, oldCodeBold := prefs.CodeFont, prefs.CodeFontSize, prefs.CodeFontBold
	t.Cleanup(func() {
		prefs.UIFont, prefs.UIFontSize = oldUIFont, oldUISize
		prefs.CodeFont, prefs.CodeFontSize, prefs.CodeFontBold = oldCodeFont, oldCodeSize, oldCodeBold
	})
}

func TestFontSettingsPersistence(t *testing.T) {
	s := settings{
		UIFont:       "Microsoft YaHei UI",
		UIFontSize:   22,
		CodeFont:     "Microsoft YaHei Mono",
		CodeFontSize: 22,
		CodeFontBold: true,
	}
	data, err := json.Marshal(&s)
	if err != nil {
		t.Fatal(err)
	}
	var got settings
	got.read(data)
	if got.UIFont != s.UIFont || got.UIFontSize != s.UIFontSize ||
		got.CodeFont != s.CodeFont || got.CodeFontSize != s.CodeFontSize || got.CodeFontBold != s.CodeFontBold {
		t.Fatalf("round-trip mismatch: got %+v, want %+v", got, s)
	}
}

func TestFontFamilyOptionsOrder(t *testing.T) {
	fams := []ui.FontFamily{
		{Name: "Arial", Monospaced: false},
		{Name: "Consolas", Monospaced: true},
		{Name: "Microsoft YaHei Mono", Monospaced: false},
		{Name: "Microsoft YaHei UI", Monospaced: false},
	}
	uiOpts := fontFamilyOptions(fams, "", false)
	if uiOpts[1] != "Arial" || !slices.Contains(uiOpts, "Microsoft YaHei UI") {
		t.Fatalf("unexpected UI font order: %v", uiOpts)
	}
	codeOpts := fontFamilyOptions(fams, "CustomFont", true)
	// Monospaced and *Mono* fonts come ahead of proportional fonts, while
	// proportional fonts and unknown current values remain selectable.
	if codeOpts[1] != "Consolas" || codeOpts[2] != "Microsoft YaHei Mono" {
		t.Fatalf("monospaced fonts should come first: %v", codeOpts)
	}
	if !slices.Contains(codeOpts, "Microsoft YaHei UI") || !slices.Contains(codeOpts, "CustomFont") {
		t.Fatalf("missing fallback/current fonts: %v", codeOpts)
	}
}

func TestFontSizeOptionsAndMetrics(t *testing.T) {
	saveAndRestoreFontPrefs(t)
	prefs.UIFont, prefs.UIFontSize = "", 0
	prefs.CodeFont, prefs.CodeFontSize, prefs.CodeFontBold = "", 0, false

	if uiSize(12) != 12 || uiSize(11) != 11 || uiRowHeight() != rowHeight {
		t.Fatalf("defaults changed: uiSize(12)=%v uiSize(11)=%v rowHeight=%v", uiSize(12), uiSize(11), uiRowHeight())
	}
	if cf := codeFont(); cf.Family != "monospace" || cf.Size != defaultCodeFontSize || cf.Weight != 0 {
		t.Fatalf("default codeFont=%+v", cf)
	}

	prefs.UIFontSize = 22
	prefs.CodeFont = "Microsoft YaHei Mono"
	prefs.CodeFontSize = 22
	prefs.CodeFontBold = true
	if uiSize(12) != 22 || uiRowHeight() <= rowHeight {
		t.Fatalf("scaled UI metrics unexpected: uiSize(12)=%v rowHeight=%v", uiSize(12), uiRowHeight())
	}
	if cf := codeFont(); cf.Family != "Microsoft YaHei Mono" || cf.Size != 22 || cf.Weight != 700 {
		t.Fatalf("custom codeFont=%+v", cf)
	}

	opts := fontSizeOptions(17)
	if !slices.Contains(opts, "17") || !slices.Contains(opts, "22") {
		t.Fatalf("custom size missing from options: %v", opts)
	}
}

func TestFontSettingsUI(t *testing.T) {
	saveAndRestoreFontPrefs(t)
	setTestFontFamilies(t, []ui.FontFamily{
		{Name: "Consolas", Monospaced: true},
		{Name: "Microsoft YaHei Mono", Monospaced: false},
		{Name: "Microsoft YaHei UI", Monospaced: false},
	})
	prefs.UIFont, prefs.UIFontSize = "", 0
	prefs.CodeFont, prefs.CodeFontSize, prefs.CodeFontBold = "", 0, false

	tt := newTester(t)
	tt.SetSize(1200, 1400)
	// Show a diff so we can verify codeFont propagates immediately.
	tt.a.detail.change = &git.Change{Path: "main.go"}
	tt.a.detail.diff = textDiff("main.go", "package main\n", "package main\n// hi\n")
	tt.a.settings.open = true
	tt.Frame()
	if err := tt.Click("外观"); err != nil {
		t.Fatalf("click appearance tab: %v; texts %q", err, tt.Texts())
	}
	tt.Frame()

	for _, want := range []string{"界面字体", "代码字体", "粗体"} {
		if !tt.HasText(want) {
			t.Fatalf("missing %q in settings texts: %q", want, tt.Texts())
		}
	}

	clickCombo := func(label string) {
		t.Helper()
		info, ok := tt.AccessByRole(ui.RoleComboBox, label)
		if !ok {
			t.Fatalf("no combobox %q", label)
		}
		tt.ClickAt(info.Bounds.X+info.Bounds.W/2, info.Bounds.Y+info.Bounds.H/2)
		tt.Frame()
	}

	// Pick UI font family via combobox (including typing to filter).
	clickCombo("界面字体")
	tt.Type("YaHei UI")
	tt.Frame()
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if prefs.UIFont != "Microsoft YaHei UI" {
		t.Fatalf("prefs.UIFont = %q, want Microsoft YaHei UI", prefs.UIFont)
	}

	// Pick UI font size = 22.
	if err := tt.Click("界面字号"); err != nil {
		t.Fatalf("click ui font size: %v", err)
	}
	tt.Frame()
	if err := tt.Click("22"); err != nil {
		t.Fatalf("pick ui font size 22: %v; texts %q", err, tt.Texts())
	}
	tt.Frame()
	if prefs.UIFontSize != 22 {
		t.Fatalf("prefs.UIFontSize = %d, want 22", prefs.UIFontSize)
	}

	// Pick code font family via combobox click.
	clickCombo("代码字体")
	if err := tt.Click("Microsoft YaHei Mono"); err != nil {
		t.Fatalf("pick code font: %v; texts %q", err, tt.Texts())
	}
	tt.Frame()
	if prefs.CodeFont != "Microsoft YaHei Mono" {
		t.Fatalf("prefs.CodeFont = %q, want Microsoft YaHei Mono", prefs.CodeFont)
	}

	// Pick code font size = 22.
	if err := tt.Click("代码字号"); err != nil {
		t.Fatalf("click code font size: %v", err)
	}
	tt.Frame()
	if err := tt.Click("22"); err != nil {
		t.Fatalf("pick code font size 22: %v; texts %q", err, tt.Texts())
	}
	tt.Frame()
	if prefs.CodeFontSize != 22 {
		t.Fatalf("prefs.CodeFontSize = %d, want 22", prefs.CodeFontSize)
	}

	// Toggle bold checkbox.
	if err := tt.Click("粗体"); err != nil {
		t.Fatalf("click bold: %v", err)
	}
	tt.Frame()
	if !prefs.CodeFontBold {
		t.Fatal("prefs.CodeFontBold should be true")
	}

	// Diff view receives the configured code font immediately.
	got := tt.a.detail.diff.Font
	if got.Family != "Microsoft YaHei Mono" || got.Size != 22 || got.Weight != 700 {
		t.Fatalf("diff Font = %+v, want Microsoft YaHei Mono / 22 / 700", got)
	}

	// Close and reopen settings across frames to verify widget stability.
	tt.a.settings.open = false
	tt.Frame()
	tt.a.settings.open = true
	tt.Frame()
	if info, ok := tt.AccessByRole(ui.RoleComboBox, "界面字体"); !ok || info.Value != "Microsoft YaHei UI" {
		t.Fatalf("reopened UI font combobox = %+v (ok=%v)", info, ok)
	}
	if info, ok := tt.AccessByRole(ui.RoleComboBox, "代码字体"); !ok || info.Value != "Microsoft YaHei Mono" {
		t.Fatalf("reopened code font combobox = %+v (ok=%v)", info, ok)
	}

	// Reset UI font size back to default.
	if err := tt.Click("界面字号"); err != nil {
		t.Fatalf("re-open ui font size: %v", err)
	}
	tt.Frame()
	if err := tt.Click("默认"); err != nil {
		t.Fatalf("pick default ui font size: %v; texts %q", err, tt.Texts())
	}
	tt.Frame()
	if prefs.UIFontSize != 0 {
		t.Fatalf("prefs.UIFontSize = %d, want 0 after reset", prefs.UIFontSize)
	}
}

func TestFontScaleTitleBarAndIcons(t *testing.T) {
	saveAndRestoreFontPrefs(t)
	prefs.UIFont, prefs.UIFontSize = "", 22
	tt := newTester(t)
	tt.SetTitleBar(ui.TitleBar{Right: 138, Height: 40})
	tt.Frame()

	// Toolbar buttons must stay completely below the top edge (not clipped).
	for _, label := range []string{"获取", "拉取", "拉取并合并", "推送", "刷新", "仓库"} {
		info, ok := tt.Access(label)
		if !ok {
			t.Fatalf("toolbar button %q not found", label)
		}
		if info.Bounds.Y < 2 {
			t.Errorf("toolbar button %q clipped at top: bounds=%+v", label, info.Bounds)
		}
	}

	// Icon buttons must scale proportionally with UI font size (not stay at 22px).
	wantMin := uiDim(22) - 1
	for _, label := range []string{"隐藏侧边栏", "连续查看全部改动", "全部暂存"} {
		info, ok := tt.Access(label)
		if !ok {
			t.Fatalf("icon button %q not found", label)
		}
		if info.Bounds.W < wantMin || info.Bounds.H < wantMin {
			t.Errorf("icon button %q did not scale: bounds=%+v, want >= %.0f", label, info.Bounds, wantMin)
		}
	}
}
