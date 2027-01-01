package main

import (
	"math"
	"testing"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	loc "mygit/locales"
)

func newWindowMenuTester(t *testing.T) (*tester, *[]mygo.ThemeSource) {
	t.Helper()
	oldMacOS := macOS
	oldTheme, oldSidebar, oldApply := prefs.Theme, prefs.SidebarHidden, applyTheme
	t.Cleanup(func() {
		macOS = oldMacOS
		prefs.Theme = oldTheme
		prefs.SidebarHidden = oldSidebar
		applyTheme = oldApply
	})
	macOS = false
	prefs.Theme = mygo.ThemeDark
	prefs.SidebarHidden = false
	var applied []mygo.ThemeSource
	applyTheme = func(source mygo.ThemeSource) { applied = append(applied, source) }
	return newTester(t), &applied
}

func windowMenuRect(t *testing.T, tt *tester, label string) ui.Rect {
	t.Helper()
	r, ok := tt.Find(label)
	if !ok {
		t.Fatalf("no %q in %q", label, tt.Texts())
	}
	return r
}

func moveToRect(tt *tester, r ui.Rect) (float32, float32) {
	x, y := r.X+r.W/2, r.Y+r.H/2
	tt.Move(x, y)
	return x, y
}

func clickWindowMenuRect(t *testing.T, tt *tester, label string) {
	t.Helper()
	x, y := moveToRect(tt, windowMenuRect(t, tt, label))
	tt.ClickAt(x, y)
}

func near(a, b float32) bool { return math.Abs(float64(a-b)) <= 0.6 }

func TestWindowMenuHoverAndLayout(t *testing.T) {
	tt, _ := newWindowMenuTester(t)
	maxR := windowMenuRect(t, tt, loc.Maximize())
	windowMenuRect(t, tt, loc.Minimize())
	windowMenuRect(t, tt, loc.CloseWindow())
	if _, ok := tt.Find(loc.WindowLeft()); ok {
		t.Fatal("the window menu is open before the pointer reaches maximize")
	}

	moveToRect(tt, maxR)
	entries := map[string]ui.Rect{
		"theme-auto":  windowMenuRect(t, tt, loc.ThemeAuto()),
		"theme-light": windowMenuRect(t, tt, loc.ThemeLight()),
		"theme-dark":  windowMenuRect(t, tt, loc.ThemeDark()),
		"sidebar":     windowMenuRect(t, tt, loc.ToggleSidebar()),
		"top":         windowMenuRect(t, tt, loc.WindowTop()),
		"settings":    windowMenuRect(t, tt, loc.SystemSettings()),
		"left":        windowMenuRect(t, tt, loc.WindowLeft()),
		"right":       windowMenuRect(t, tt, loc.WindowRight()),
		"bottom":      windowMenuRect(t, tt, loc.WindowBottom()),
		"topmost":     windowMenuRect(t, tt, loc.AlwaysOnTop()),
		"small":       windowMenuRect(t, tt, loc.WindowSmall()),
		"large":       windowMenuRect(t, tt, loc.WindowLarge()),
	}
	innerX, innerY := entries["theme-auto"].X, entries["theme-auto"].Y
	check := func(name string, col, row int, offsetX, offsetY float32) {
		t.Helper()
		r := entries[name]
		wantX := innerX + float32([]int{0, 43, 77, 111, 154}[col]) + offsetX
		wantY := innerY + float32(row*34) + offsetY
		if r.W != 34 || r.H != 34 || !near(r.X, wantX) || !near(r.Y, wantY) {
			t.Errorf("%s at %+v, want 34x34 at (%.1f, %.1f)", name, r, wantX, wantY)
		}
	}
	check("theme-auto", 0, 0, 0, 0)
	check("theme-light", 0, 1, 0, 0)
	check("theme-dark", 0, 2, 0, 0)
	check("sidebar", 1, 0, 0, 0)
	check("top", 2, 0, 0, 20)
	check("settings", 3, 0, 0, 0)
	check("topmost", 4, 0, 0, 0)
	check("left", 1, 1, 10, 10)
	check("right", 3, 1, -10, 10)
	check("small", 4, 1, 0, 0)
	check("bottom", 2, 2, 0, 0)
	check("large", 4, 2, 0, 0)

	maxRight, maxBottom := maxR.X+maxR.W, maxR.Y+maxR.H
	if !near(innerX+188+5, maxRight) {
		t.Errorf("panel right %.1f, maximize right %.1f", innerX+188+5, maxRight)
	}
	if !near(innerY-5, maxBottom+2) {
		t.Errorf("panel top %.1f, want %.1f", innerY-5, maxBottom+2)
	}
}

func TestWindowMenuHoverTransitions(t *testing.T) {
	tt, _ := newWindowMenuTester(t)
	maxR := windowMenuRect(t, tt, loc.Maximize())
	moveToRect(tt, maxR)
	leftR := windowMenuRect(t, tt, loc.WindowLeft())

	moveToRect(tt, leftR)
	tt.Advance(300 * time.Millisecond)
	if _, ok := tt.Find(loc.WindowLeft()); !ok {
		t.Fatal("the panel closed while the pointer was over it")
	}

	moveToRect(tt, maxR)
	tt.Advance(200 * time.Millisecond)
	if _, ok := tt.Find(loc.WindowLeft()); !ok {
		t.Fatal("the panel closed while the pointer was back on maximize")
	}

	tt.Move(10, 200)
	if _, ok := tt.Find(loc.WindowLeft()); !ok {
		t.Fatal("the panel closed before the 150 ms delay")
	}
	tt.Advance(80 * time.Millisecond)
	moveToRect(tt, leftR)
	tt.Advance(100 * time.Millisecond)
	if _, ok := tt.Find(loc.WindowLeft()); !ok {
		t.Fatal("re-entering before the delay did not cancel the pending close")
	}

	tt.Move(10, 200)
	tt.Frame() // an unrelated frame must keep the pending close armed
	tt.Advance(149 * time.Millisecond)
	if _, ok := tt.Find(loc.WindowLeft()); !ok {
		t.Fatal("the panel closed before 150 ms")
	}
	tt.Advance(time.Millisecond)
	if _, ok := tt.Find(loc.WindowLeft()); ok {
		t.Fatal("the panel stayed open after 150 ms")
	}
}

func TestWindowMenuActions(t *testing.T) {
	tt, applied := newWindowMenuTester(t)
	maxR := windowMenuRect(t, tt, loc.Maximize())
	moveToRect(tt, maxR)

	clickWindowMenuRect(t, tt, loc.ThemeLight())
	if prefs.Theme != mygo.ThemeLight || len(*applied) != 1 || (*applied)[0] != mygo.ThemeLight {
		t.Fatalf("theme after light: %q, applied %v", prefs.Theme, *applied)
	}
	if _, ok := tt.Find(loc.WindowLeft()); !ok {
		t.Fatal("choosing a theme closed the panel")
	}
	clickWindowMenuRect(t, tt, loc.ThemeAuto())
	if prefs.Theme != "" || len(*applied) != 2 || (*applied)[1] != "" {
		t.Fatalf("theme after automatic: %q, applied %v", prefs.Theme, *applied)
	}
	if _, ok := tt.Find(loc.WindowLeft()); !ok {
		t.Fatal("choosing automatic theme closed the panel")
	}

	clickWindowMenuRect(t, tt, loc.ToggleSidebar())
	if !prefs.SidebarHidden {
		t.Fatal("the sidebar button did not toggle the sidebar")
	}
	if _, ok := tt.Find(loc.WindowLeft()); ok {
		t.Fatal("the sidebar action left the panel open")
	}

	moveToRect(tt, windowMenuRect(t, tt, loc.Maximize()))
	clickWindowMenuRect(t, tt, loc.AlwaysOnTop())
	if _, ok := tt.Find(loc.WindowLeft()); ok {
		t.Fatal("the topmost action left the panel open")
	}

	moveToRect(tt, windowMenuRect(t, tt, loc.Maximize()))
	clickWindowMenuRect(t, tt, loc.SystemSettings())
	if !tt.a.settings.open {
		t.Fatal("the settings button did not open settings")
	}
	if _, ok := tt.Find(loc.WindowLeft()); ok {
		t.Fatal("the settings action left the panel open")
	}
}

func TestWindowMenuCaptionButtonsPlatform(t *testing.T) {
	old := macOS
	t.Cleanup(func() { macOS = old })

	macOS = false
	if o := customTitleBarWithControls(mygo.WindowOptions{}); !o.HideWindowButtons || o.TitleBarStyle != mygo.TitleBarHidden {
		t.Fatalf("Windows window options: %+v", o)
	}
	macOS = true
	if o := customTitleBarWithControls(mygo.WindowOptions{}); o.HideWindowButtons || o.TitleBarStyle != mygo.TitleBarHidden {
		t.Fatalf("macOS window options: %+v", o)
	}
	tt := newTester(t)
	for _, label := range []string{loc.Minimize(), loc.Maximize(), loc.CloseWindow()} {
		if _, ok := tt.Find(label); ok {
			t.Fatalf("macOS draws the caption button %q", label)
		}
	}
}

func TestWindowMenuSnapBounds(t *testing.T) {
	wa := mygo.Rectangle{X: 100, Y: 50, Width: 1001, Height: 701}
	cases := []struct {
		kind snapKind
		want mygo.Rectangle
	}{
		{snapLeft, mygo.Rectangle{X: 100, Y: 50, Width: 501, Height: 701}},
		{snapRight, mygo.Rectangle{X: 600, Y: 50, Width: 501, Height: 701}},
		{snapTop, mygo.Rectangle{X: 100, Y: 50, Width: 1001, Height: 351}},
		{snapBottom, mygo.Rectangle{X: 100, Y: 400, Width: 1001, Height: 351}},
		{snapSmall, mygo.Rectangle{X: 275, Y: 225, Width: 651, Height: 351}},
		{snapLarge, mygo.Rectangle{X: 110, Y: 60, Width: 981, Height: 681}},
	}
	for _, tc := range cases {
		if got := snapBounds(wa, tc.kind); got != tc.want {
			t.Errorf("snap %d: %+v, want %+v", tc.kind, got, tc.want)
		}
	}
}

func TestWindowMenuIcons(t *testing.T) {
	names := []string{
		"caption-minimize", "caption-maximize", "caption-restore", "caption-close",
		"window-theme-auto", "window-theme-light", "window-theme-dark", "window-sidebar",
		"window-snap-left", "window-snap-right", "window-snap-top", "window-snap-bottom",
		"window-settings", "window-pin", "window-pin-on", "window-small", "window-large",
	}
	for _, name := range names {
		icon := windowMenuIcons[name]
		if icon == nil {
			t.Errorf("missing icon %q", name)
			continue
		}
		if unsupported := icon.Unsupported(); len(unsupported) > 0 {
			t.Errorf("icon %q uses unsupported SVG features: %v", name, unsupported)
		}
	}
}
