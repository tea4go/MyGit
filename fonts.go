package main

import (
	"math"
	"slices"
	"strconv"
	"strings"
	"sync"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	loc "mygit/locales"
)

const (
	defaultUIFontSize   = 12
	defaultCodeFontSize = 13
)

// fontSizeChoices are the selectable font sizes in DIPs for UI and code fonts.
var fontSizeChoices = []int{10, 11, 12, 13, 14, 15, 16, 18, 20, 22, 24, 26, 28, 30, 32}

var (
	fontListMu      sync.Mutex
	fontListLoaded  bool
	fontListLoading bool
	fontListCache   []ui.FontFamily
	// listFontFamilies is ui.FontFamilies; tests can replace it.
	listFontFamilies = ui.FontFamilies
)

// preloadFontFamilies queries installed font families off the UI thread so
// opening Settings has the list ready without stalling a frame.
func preloadFontFamilies() {
	ensureFontFamilies(ui.Services{})
}

func ensureFontFamilies(svc ui.Services) []ui.FontFamily {
	fontListMu.Lock()
	if fontListLoaded {
		out := fontListCache
		fontListMu.Unlock()
		return out
	}
	if fontListLoading {
		fontListMu.Unlock()
		return nil
	}
	fontListLoading = true
	fn := listFontFamilies
	fontListMu.Unlock()

	go func() {
		fams := fn()
		fontListMu.Lock()
		fontListCache = fams
		fontListLoaded = true
		fontListLoading = false
		fontListMu.Unlock()
		svc.Invalidate()
	}()
	return nil
}

// uiScale returns the UI font scale relative to MyGit's default 12 DIP base.
func uiScale() float32 {
	if prefs.UIFontSize <= 0 {
		return 1
	}
	return float32(prefs.UIFontSize) / defaultUIFontSize
}

// uiSize scales a base font size in DIPs with the configured UI font size.
// When no UI font size is configured, n is returned unchanged.
func uiSize(n float32) float32 {
	if prefs.UIFontSize <= 0 {
		return n
	}
	return max(8, float32(math.Round(float64(n*uiScale()))))
}

// uiDim scales a fixed layout length (such as a row height or text column width)
// proportionally when a custom UI font size is configured.
func uiDim(n float32) float32 {
	if prefs.UIFontSize <= 0 {
		return n
	}
	return float32(math.Round(float64(n * uiScale())))
}

// uiRowHeight returns the commit history row height scaled for the UI font size.
func uiRowHeight() float32 {
	if prefs.UIFontSize <= 0 {
		return rowHeight
	}
	return max(22, uiDim(rowHeight))
}

// applyFontTheme applies the configured UI font family and size to the frame's
// theme while preserving light/dark appearance.
func applyFontTheme(c *ui.Context) {
	if prefs.UIFont == "" && prefs.UIFontSize <= 0 {
		return
	}
	t := *c.Theme()
	if prefs.UIFont != "" {
		t.Font = prefs.UIFont
	}
	if prefs.UIFontSize > 0 {
		t.FontSize = float32(prefs.UIFontSize)
		// Scale widget spacing proportionally so checkboxes, inputs and paddings
		// stay balanced next to larger or smaller text.
		scale := min(max(float32(prefs.UIFontSize)/14, 0.85), 1.6)
		s := t.Spacing
		if s <= 0 {
			s = 4
		}
		t.Spacing = s * scale
	}
	c.SetTheme(&t)
}

// codeFontFamily returns the configured code font family, or "monospace".
func codeFontFamily() string {
	if prefs.CodeFont != "" {
		return prefs.CodeFont
	}
	return "monospace"
}

// codeFontSize returns the configured code font size in DIPs.
func codeFontSize() float32 {
	if prefs.CodeFontSize > 0 {
		return float32(prefs.CodeFontSize)
	}
	return defaultCodeFontSize
}

// codeFont returns the ui.Font used by diff views and code editors.
func codeFont() ui.Font {
	f := ui.Font{
		Family: codeFontFamily(),
		Size:   codeFontSize(),
	}
	if prefs.CodeFontBold {
		f.Weight = 700
	}
	return f
}

// invalidateAllWindows asks every open window to redraw after a shared font
// setting changes.
func invalidateAllWindows() {
	seen := map[*mygo.Window]bool{}
	inv := func(w *mygo.Window) {
		if w != nil && !seen[w] {
			seen[w] = true
			w.Invalidate()
		}
	}
	for _, a := range allApps() {
		inv(a.win)
	}
	if welcomeWin != nil {
		inv(welcomeWin.win)
	}
	for w := range popouts {
		inv(w)
	}
}

func isMonoLike(f ui.FontFamily) bool {
	return f.Monospaced || strings.Contains(strings.ToLower(f.Name), "mono")
}

// fontFamilyOptions builds the choices for a font family combobox, with the
// default choice first. When preferMono is true, monospaced fonts are placed
// ahead of proportional fonts so code fonts are easy to spot while still
// keeping every installed font selectable.
func fontFamilyOptions(fams []ui.FontFamily, current string, preferMono bool) []string {
	def := loc.FontDefault()
	opts := make([]string, 0, len(fams)+2)
	opts = append(opts, def)
	if preferMono {
		for _, f := range fams {
			if isMonoLike(f) {
				opts = append(opts, f.Name)
			}
		}
		for _, f := range fams {
			if !isMonoLike(f) {
				opts = append(opts, f.Name)
			}
		}
	} else {
		for _, f := range fams {
			opts = append(opts, f.Name)
		}
	}
	if current != "" && !slices.Contains(opts, current) {
		opts = append(opts, current)
	}
	return opts
}

func fontSizeOptions(current int) []string {
	opts := make([]string, 0, len(fontSizeChoices)+2)
	opts = append(opts, loc.FontDefault())
	inserted := current <= 0
	for _, sz := range fontSizeChoices {
		if !inserted && current < sz {
			opts = append(opts, strconv.Itoa(current))
			inserted = true
		}
		opts = append(opts, strconv.Itoa(sz))
		if sz == current {
			inserted = true
		}
	}
	if !inserted {
		opts = append(opts, strconv.Itoa(current))
	}
	return opts
}

func fontSizeLabel(size int) string {
	if size <= 0 {
		return loc.FontDefault()
	}
	return strconv.Itoa(size)
}

func parseFontSize(choice string) int {
	if choice == loc.FontDefault() {
		return 0
	}
	n, err := strconv.Atoi(choice)
	if err != nil || n <= 0 {
		return 0
	}
	return n
}

// fontSettings renders the UI font and code font controls inside Settings.
func fontSettings(c *ui.Context) {
	t := c.Theme()
	fams := ensureFontFamilies(c.Services())
	def := loc.FontDefault()

	ui.Text(c, loc.UiFont()).Bold().TextColor(t.TextMuted)
	uiChoice := prefs.UIFont
	if uiChoice == "" {
		uiChoice = def
	}
	uiOpts := fontFamilyOptions(fams, prefs.UIFont, false)
	uiSizeChoice := fontSizeLabel(prefs.UIFontSize)
	uiSizeOpts := fontSizeOptions(prefs.UIFontSize)
	ui.Row(c.Key("ui-font-row")).Gap(8).AlignItems(ui.Center).Children(func() {
		if ui.Combobox(c.Key("ui-font"), &uiChoice, uiOpts).Label(loc.UiFont()).Grow(1).Basis(0).Changed() {
			if uiChoice == def {
				prefs.UIFont = ""
			} else {
				prefs.UIFont = uiChoice
			}
			prefs.save()
			invalidateAllWindows()
		}
		if ui.Select(c.Key("ui-font-size"), &uiSizeChoice, uiSizeOpts).Label(loc.UiFontSize()).MinWidth(0).Width(uiDim(84)).Changed() {
			prefs.UIFontSize = parseFontSize(uiSizeChoice)
			prefs.save()
			invalidateAllWindows()
		}
	})

	ui.Divider(c)

	ui.Row(c.Key("code-font-head")).Gap(8).AlignItems(ui.Center).Children(func() {
		ui.Text(c, loc.CodeFont()).Bold().TextColor(t.TextMuted).Grow(1)
		if ui.Checkbox(c.Key("code-font-bold"), &prefs.CodeFontBold, loc.CodeFontBold()).Changed() {
			prefs.save()
			invalidateAllWindows()
		}
	})
	codeChoice := prefs.CodeFont
	if codeChoice == "" {
		codeChoice = def
	}
	codeOpts := fontFamilyOptions(fams, prefs.CodeFont, true)
	codeSizeChoice := fontSizeLabel(prefs.CodeFontSize)
	codeSizeOpts := fontSizeOptions(prefs.CodeFontSize)
	ui.Row(c.Key("code-font-row")).Gap(8).AlignItems(ui.Center).Children(func() {
		if ui.Combobox(c.Key("code-font"), &codeChoice, codeOpts).Label(loc.CodeFont()).Grow(1).Basis(0).Changed() {
			if codeChoice == def {
				prefs.CodeFont = ""
			} else {
				prefs.CodeFont = codeChoice
			}
			prefs.save()
			invalidateAllWindows()
		}
		if ui.Select(c.Key("code-font-size"), &codeSizeChoice, codeSizeOpts).Label(loc.CodeFontSize()).MinWidth(0).Width(uiDim(84)).Changed() {
			prefs.CodeFontSize = parseFontSize(codeSizeChoice)
			prefs.save()
			invalidateAllWindows()
		}
	})
}
