package main

import (
	"math"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	loc "mygit/locales"
)

const (
	windowMenuCloseDelay = 150 * time.Millisecond
	captionButtonWidth   = 46
	captionButtonHeight  = 40
	windowMenuButtonSize = 34
	windowMenuGap        = 9
	windowMenuIconSize   = 16
)

// windowMenuState is the maximize button's hover panel within one window.
type windowMenuState struct {
	open         bool
	closeAt      time.Time
	panelHovered bool
}

func (s *windowMenuState) close() {
	s.open = false
	s.closeAt = time.Time{}
	s.panelHovered = false
}

// windowMenuState returns the state of the window the repository belongs to.
func (a *app) windowMenuState() *windowMenuState {
	if a.ws != nil {
		return &a.ws.windowMenu
	}
	return &a.windowMenu
}

func windowMaximized(w *mygo.Window) bool { return w != nil && w.IsMaximized() }
func windowAlwaysOnTop(w *mygo.Window) bool {
	return w != nil && w.IsAlwaysOnTop()
}

// windowCaptionButtons draws the minimize, maximize and close buttons and,
// while the maximize button is hovered, its window menu.
func (a *app) windowCaptionButtons(c *ui.Context) {
	t := c.Theme()
	win := a.win
	maximized := windowMaximized(win)
	var maxButton ui.Element
	controls := ui.Row(c.Key("window-caption-buttons")).Gap(0).AlignItems(ui.Center).Shrink(0)
	controls.Children(func() {
		minButton := captionButton(c, "window-minimize", loc.Minimize(), loc.Minimize())
		bg, fg := captionButtonColors(minButton, t, false)
		minButton.Background(bg)
		minButton.Children(func() {
			ui.Icon(c, windowMenuIcons["caption-minimize"]).Size(10, 10).TextColor(fg)
		})
		minButton.OnClick(func() {
			if win != nil {
				win.Minimize()
			}
		})

		maxLabel := loc.Maximize()
		if maximized {
			maxLabel = loc.Restore()
		}
		maxButton = captionButton(c, "window-maximize", maxLabel, "")
		bg, fg = captionButtonColors(maxButton, t, false)
		maxButton.Background(bg)
		iconName := "caption-maximize"
		if maximized {
			iconName = "caption-restore"
		}
		maxButton.Children(func() {
			ui.Icon(c, windowMenuIcons[iconName]).Size(10, 10).TextColor(fg)
		})
		maxButton.OnClick(func() {
			if win != nil {
				win.ToggleMaximize()
			}
		})

		closeButton := captionButton(c, "window-close", loc.CloseWindow(), loc.Close())
		bg, fg = captionButtonColors(closeButton, t, true)
		closeButton.Background(bg)
		closeButton.Children(func() {
			ui.Icon(c, windowMenuIcons["caption-close"]).Size(10, 10).TextColor(fg)
		})
		closeButton.OnClick(func() {
			if win != nil {
				win.Close()
			}
		})
	})
	a.windowMenuOverlay(c, maxButton)
}

func captionButton(c *ui.Context, key, label, tip string) ui.Element {
	b := ui.ButtonBase(c.Key(key)).Size(captionButtonWidth, captionButtonHeight).TabStop(false).Center().
		Cursor(ui.CursorPointer).Label(label)
	if tip != "" {
		b.Tooltip(tip)
	}
	return b
}

func captionButtonColors(b ui.Element, t *ui.Theme, close bool) (ui.Color, ui.Color) {
	if close {
		switch {
		case b.Pressed():
			return ui.Hex("#9E2317"), ui.Hex("#FFFFFF")
		case b.Hovered():
			return ui.Hex("#C42B1C"), ui.Hex("#FFFFFF")
		}
		return ui.Color{}, t.Text
	}
	switch {
	case b.Pressed():
		return t.Accent.Alpha(0.18), t.Text
	case b.Hovered():
		return t.SurfaceHover, t.Text
	}
	return ui.Color{}, t.Text
}

// windowMenuOverlay opens on entering the maximize button and closes 150 ms
// after both the button and the panel are left.
func (a *app) windowMenuOverlay(c *ui.Context, anchor ui.Element) {
	s := a.windowMenuState()
	now := c.Now()
	hovered := anchor.Hovered()
	if hovered {
		s.open = true
		s.closeAt = time.Time{}
	} else if s.open && !s.closeAt.IsZero() && !now.Before(s.closeAt) && !s.panelHovered {
		s.close()
		return
	}
	if !s.open {
		return
	}

	var panel ui.Element
	ui.Overlay(c, func() {
		panel = s.panel(c, a)
		panel = panel.AttachTo(anchor, ui.AnchorBottomEnd, ui.AnchorTopEnd).Margin(2, 0, 0, 0)
	})
	if !s.open {
		return
	}
	panelHovered := panel.Hovered()
	s.panelHovered = panelHovered
	if hovered || panelHovered {
		s.closeAt = time.Time{}
		return
	}
	if s.closeAt.IsZero() {
		s.closeAt = now.Add(windowMenuCloseDelay)
	}
	if !now.Before(s.closeAt) {
		s.close()
		c.Invalidate()
		return
	}
	// Another widget's After may fire first and clear the runtime's single
	// wake time, so keep this deadline armed on every frame until it passes.
	c.After(s.closeAt.Sub(now))
}

func (s *windowMenuState) panel(c *ui.Context, a *app) ui.Element {
	t := c.Theme()
	panel := ui.Column(c.Key("window-menu-panel")).Padding(4).Radius(4).
		Background(t.Surface).Border(1, t.Border).Shrink(0)
	panel.Children(func() {
		grid := ui.Grid(c.Key("window-menu-grid")).Shrink(0)
		grid.ColumnTracks(
			ui.Fixed(windowMenuButtonSize), ui.Fixed(windowMenuGap),
			ui.Fixed(windowMenuButtonSize), ui.Fixed(windowMenuButtonSize), ui.Fixed(windowMenuButtonSize),
			ui.Fixed(windowMenuGap), ui.Fixed(windowMenuButtonSize),
		)
		grid.RowTracks(ui.Fixed(windowMenuButtonSize), ui.Fixed(windowMenuButtonSize), ui.Fixed(windowMenuButtonSize))
		grid.Children(func() {
			ui.Box(c).ColumnStart(2).RowStart(1).RowSpan(3).Width(1).JustifySelf(ui.Center).Background(t.Border)
			ui.Box(c).ColumnStart(6).RowStart(1).RowSpan(3).Width(1).JustifySelf(ui.Center).Background(t.Border)

			s.themeChoice(c, t, "window-theme-auto", loc.ThemeAuto(), loc.ThemeAuto(), "window-theme-auto", mygo.ThemeSource(""), 1, 1)
			s.themeChoice(c, t, "window-theme-light", loc.ThemeLight(), loc.ThemeLightTip(), "window-theme-light", mygo.ThemeLight, 1, 2)
			s.themeChoice(c, t, "window-theme-dark", loc.ThemeDark(), loc.ThemeDarkTip(), "window-theme-dark", mygo.ThemeDark, 1, 3)

			s.button(c, t, "window-sidebar", loc.ToggleSidebar(), loc.ToggleSidebar(), "window-sidebar", 3, 1, func() {
				a.toggleSidebar()
				s.close()
			})
			s.button(c, t, "window-top", loc.WindowTop(), loc.WindowTop(), "window-snap-top", 4, 1, func() {
				placeWindow(a.win, snapTop)
				s.close()
			}).Translate(0, 20)
			s.button(c, t, "window-settings", loc.SystemSettings(), loc.SystemSettings(), "window-settings", 5, 1, func() {
				a.settings.open = true
				s.close()
			})
			s.button(c, t, "window-left", loc.WindowLeft(), loc.WindowLeft(), "window-snap-left", 3, 2, func() {
				placeWindow(a.win, snapLeft)
				s.close()
			}).Translate(10, 10)
			s.button(c, t, "window-right", loc.WindowRight(), loc.WindowRight(), "window-snap-right", 5, 2, func() {
				placeWindow(a.win, snapRight)
				s.close()
			}).Translate(-10, 10)
			s.button(c, t, "window-bottom", loc.WindowBottom(), loc.WindowBottom(), "window-snap-bottom", 4, 3, func() {
				placeWindow(a.win, snapBottom)
				s.close()
			})
			s.topmostButton(c, t, a, 7, 1)
			s.button(c, t, "window-small", loc.WindowSmall(), loc.WindowSmall(), "window-small", 7, 2, func() {
				placeWindow(a.win, snapSmall)
				s.close()
			})
			s.button(c, t, "window-large", loc.WindowLarge(), loc.WindowLarge(), "window-large", 7, 3, func() {
				placeWindow(a.win, snapLarge)
				s.close()
			})
		})
	})
	return panel
}

func (s *windowMenuState) themeChoice(c *ui.Context, t *ui.Theme, key, label, tip, icon string, value mygo.ThemeSource, col, row int) {
	selected := prefs.Theme == value || value == "" && prefs.Theme == mygo.ThemeSystem
	b := ui.RadioBase(c.Key(key), &prefs.Theme, value).Size(windowMenuButtonSize, windowMenuButtonSize).TabStop(false).
		Radius(6).Center().Cursor(ui.CursorPointer).Label(label).Tooltip(tip).
		ColumnStart(col).RowStart(row).Shrink(0)
	styleWindowMenuButton(b, t, selected)
	b.Children(func() {
		ui.Icon(c, windowMenuIcons[icon]).Size(windowMenuIconSize, windowMenuIconSize).TextColor(t.Text)
	})
	if b.Changed() {
		prefs.save()
		applyTheme(prefs.Theme)
	}
}

func (s *windowMenuState) topmostButton(c *ui.Context, t *ui.Theme, a *app, col, row int) {
	on := windowAlwaysOnTop(a.win)
	b := ui.ToggleBase(c.Key("window-topmost"), &on).Size(windowMenuButtonSize, windowMenuButtonSize).TabStop(false).
		Radius(6).Center().Cursor(ui.CursorPointer).Label(loc.AlwaysOnTop()).Tooltip(loc.AlwaysOnTop()).
		ColumnStart(col).RowStart(row).Shrink(0)
	styleWindowMenuButton(b, t, on)
	iconName := "window-pin"
	if on {
		iconName = "window-pin-on"
	}
	b.Children(func() {
		ui.Icon(c, windowMenuIcons[iconName]).Size(windowMenuIconSize, windowMenuIconSize).TextColor(t.Text)
	})
	if b.Changed() {
		if a.win != nil {
			a.win.SetAlwaysOnTop(on)
		}
		s.close()
	}
}

func (s *windowMenuState) button(c *ui.Context, t *ui.Theme, key, label, tip, icon string, col, row int, action func()) ui.Element {
	b := ui.ButtonBase(c.Key(key)).Size(windowMenuButtonSize, windowMenuButtonSize).Radius(6).TabStop(false).
		Center().Cursor(ui.CursorPointer).Label(label).Tooltip(tip).
		ColumnStart(col).RowStart(row).Shrink(0)
	styleWindowMenuButton(b, t, false)
	b.Children(func() {
		ui.Icon(c, windowMenuIcons[icon]).Size(windowMenuIconSize, windowMenuIconSize).TextColor(t.Text)
	})
	b.OnClick(action)
	return b
}

func styleWindowMenuButton(b ui.Element, t *ui.Theme, selected bool) {
	switch {
	case b.Pressed() || selected:
		b.Background(t.Accent.Alpha(0.18))
	case b.Hovered():
		b.Background(t.SurfaceHover)
	default:
		b.Background(ui.Color{})
	}
}

type snapKind uint8

const (
	snapLeft snapKind = iota
	snapRight
	snapTop
	snapBottom
	snapSmall
	snapLarge
)

// snapBounds places a window in workArea: one of its halves (taking the
// window off the maximized state first), a centered 65% x 50% window, or
// a large window 10 DIPs in from every edge.
func snapBounds(workArea mygo.Rectangle, kind snapKind) mygo.Rectangle {
	wa := workArea
	halfW := int(math.Round(float64(wa.Width) / 2))
	halfH := int(math.Round(float64(wa.Height) / 2))
	switch kind {
	case snapLeft:
		return mygo.Rectangle{X: wa.X, Y: wa.Y, Width: halfW, Height: wa.Height}
	case snapRight:
		return mygo.Rectangle{X: wa.X + wa.Width - halfW, Y: wa.Y, Width: halfW, Height: wa.Height}
	case snapTop:
		return mygo.Rectangle{X: wa.X, Y: wa.Y, Width: wa.Width, Height: halfH}
	case snapBottom:
		return mygo.Rectangle{X: wa.X, Y: wa.Y + wa.Height - halfH, Width: wa.Width, Height: halfH}
	case snapSmall:
		width := int(math.Round(float64(wa.Width) * 0.65))
		return mygo.Rectangle{
			X:      wa.X + int(math.Round(float64(wa.Width-width)/2)),
			Y:      wa.Y + int(math.Round(float64(wa.Height-halfH)/2)),
			Width:  width,
			Height: halfH,
		}
	default:
		const gap = 10
		return mygo.Rectangle{
			X:      wa.X + gap,
			Y:      wa.Y + gap,
			Width:  wa.Width - 2*gap,
			Height: wa.Height - 2*gap,
		}
	}
}

func placeWindow(win *mygo.Window, kind snapKind) {
	if win == nil {
		return
	}
	if win.IsMaximized() {
		win.Unmaximize()
	}
	display := mygo.Screen.DisplayMatching(win.Bounds())
	wa := display.WorkArea
	if wa.Width <= 0 || wa.Height <= 0 {
		wa = mygo.Screen.PrimaryDisplay().WorkArea
	}
	if wa.Width <= 0 || wa.Height <= 0 {
		return
	}
	win.SetBounds(snapBounds(wa, kind))
}

var windowMenuIcons = buildWindowMenuIcons("M562.102857 15.945143A97.28 97.28 0 0 1 634.88 1.974857a100.425143 100.425143 0 0 1 44.251429 23.04c10.313143 8.630857 21.942857 20.114286 34.304 32.621714l253.001142 253.001143c12.434286 12.434286 23.990857 23.990857 32.621715 34.304a100.425143 100.425143 0 0 1 23.04 44.251429 97.28 97.28 0 0 1-13.970286 72.704 100.352 100.352 0 0 1-37.888 32.548571 546.962286 546.962286 0 0 1-43.081143 19.748572l-123.099428 52.809143-5.12 2.194285-3.949715 3.876572L718.994286 648.996571l-6.144 6.217143-1.755429 8.484572-36.132571 180.370285c-4.315429 21.430857-8.118857 40.594286-12.580572 55.734858a102.4 102.4 0 0 1-28.525714 49.371428 97.353143 97.353143 0 0 1-77.970286 23.552 102.4 102.4 0 0 1-51.2-25.307428q-21.504-18.797714-41.472-39.350858l-139.337143-139.117714-240.786285 240.786286a48.64 48.64 0 0 1-68.827429-68.827429l240.786286-240.859428L115.565714 560.64q-20.48-19.456-39.350857-41.398857a103.497143 103.497143 0 0 1-25.014857-51.2 97.28 97.28 0 0 1 23.405714-77.824 102.912 102.912 0 0 1 49.371429-28.525714c15.067429-4.461714 34.377143-8.265143 55.734857-12.580572l180.370286-36.059428 8.484571-1.828572 6.217143-6.070857 76.068571-76.068571c2.121143-2.121143 3.218286-3.145143 3.876572-3.949715 0.512-0.950857 1.024-2.267429 2.267428-5.046857l52.809143-123.245714c7.314286-16.164571 13.385143-31.232 19.748572-43.081143a100.571429 100.571429 0 0 1 32.621714-37.888z", "M658.88 3.584a112 112 0 0 1 57.856 208l-11.712 9.344a126.272 126.272 0 0 0 8.384 202.624l62.72 42.688a208.32 208.32 0 0 1 89.6 146.368l2.752 21.568a64 64 0 0 1-63.552 71.936l-178.56-0.064-82.176 270.144a64 64 0 0 1-35.2 39.872l-7.424 2.752a64 64 0 0 1-79.872-42.624l-82.048-270.144h-175.36a64 64 0 0 1-63.552-71.488l3.84-32.064a196.352 196.352 0 0 1 104.96-151.424l38.656-19.968a114.112 114.112 0 0 0 32.64-177.728l-50.624-56.192A112 112 0 0 1 306.88 3.584h352z")

func buildWindowMenuIcons(pin, pinOn string) map[string]*ui.SVG {
	const lineAttrs = `fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"`
	line := func(body string) *ui.SVG {
		return ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" ` + lineAttrs + `>` + body + `</svg>`))
	}
	raw := func(viewBox, attrs, body string) *ui.SVG {
		return ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="` + viewBox + `" ` + attrs + `>` + body + `</svg>`))
	}
	const snap = `<path d="M12 2H6.5A4.5 4.5 0 0 0 2 6.5v11A4.5 4.5 0 0 0 6.5 22H12z" fill="currentColor" stroke="none"/>` +
		`<rect x="2" y="2" width="20" height="20" rx="4.5" fill="none" stroke="currentColor" stroke-width="2"/>`
	return map[string]*ui.SVG{
		"caption-minimize":   raw("0 0 10 10", `fill="none" stroke="currentColor" stroke-width="1"`, `<path d="M0 5h10"/>`),
		"caption-maximize":   raw("0 0 10 10", `fill="none" stroke="currentColor" stroke-width="1"`, `<rect x="0.5" y="0.5" width="9" height="9"/>`),
		"caption-restore":    raw("0 0 10 10", `fill="none" stroke="currentColor" stroke-width="1"`, `<path d="M2.5 0.5H9.5V7.5M0.5 2.5H7.5V9.5H0.5Z"/>`),
		"caption-close":      raw("0 0 10 10", `fill="none" stroke="currentColor" stroke-width="1"`, `<path d="M0.5 0.5l9 9M9.5 0.5l-9 9"/>`),
		"window-theme-auto":  line(`<circle cx="12" cy="12" r="10"/><path d="M12 4a8 8 0 0 1 0 16Z" fill="currentColor" stroke="none"/>`),
		"window-theme-light": line(`<circle cx="12" cy="12" r="5"/><path d="M12 1v3M12 20v3M1 12h3M20 12h3M4.2 4.2l2.1 2.1M17.7 17.7l2.1 2.1M19.8 4.2l-2.1 2.1M6.3 17.7l-2.1 2.1"/>`),
		"window-theme-dark":  line(`<path d="M21 12.79A9 9 0 1 1 11.21 3 7 7 0 0 0 21 12.79Z"/>`),
		"window-sidebar":     line(`<rect x="2.2" y="2.2" width="19.6" height="8.2" rx="1.8"/><rect x="6" y="5.3" width="4.6" height="2" rx="0.7" fill="currentColor" stroke="none"/><rect x="2.2" y="13.6" width="19.6" height="8.2" rx="1.8"/><rect x="6" y="16.7" width="4.6" height="2" rx="0.7" fill="currentColor" stroke="none"/>`),
		"window-snap-left":   line(snap),
		"window-snap-right":  line(`<g transform="translate(24 0) scale(-1 1)">` + snap + `</g>`),
		"window-snap-top":    line(`<g transform="rotate(90 12 12)">` + snap + `</g>`),
		"window-snap-bottom": line(`<g transform="rotate(-90 12 12)">` + snap + `</g>`),
		"window-settings":    line(`<path d="M12.22 2h-.44a2 2 0 0 0-2 2v.18a2 2 0 0 1-1 1.73l-.43.25a2 2 0 0 1-2 0l-.15-.08a2 2 0 0 0-2.73.73l-.22.38a2 2 0 0 0 .73 2.73l.15.1a2 2 0 0 1 1 1.72v.51a2 2 0 0 1-1 1.74l-.15.09a2 2 0 0 0-.73 2.73l.22.38a2 2 0 0 0 2.73.73l.15-.08a2 2 0 0 1 2 0l.43.25a2 2 0 0 1 1 1.73V20a2 2 0 0 0 2 2h.44a2 2 0 0 0 2-2v-.18a2 2 0 0 1 1-1.73l.43-.25a2 2 0 0 1 2 0l.15.08a2 2 0 0 0 2.73-.73l.22-.39a2 2 0 0 0-.73-2.73l-.15-.08a2 2 0 0 1-1-1.74v-.5a2 2 0 0 1 1-1.74l.15-.09a2 2 0 0 0 .73-2.73l-.22-.38a2 2 0 0 0-2.73-.73l-.15.08a2 2 0 0 1-2 0l-.43-.25a2 2 0 0 1-1-1.73V4a2 2 0 0 0-2-2z"/><circle cx="12" cy="12" r="3"/>`),
		"window-pin":         raw("0 0 1024 1024", `fill="currentColor"`, `<path d="`+pin+`"/>`),
		"window-pin-on":      raw("0 0 1024 1024", `fill="currentColor"`, `<path d="`+pinOn+`"/>`),
		"window-small":       line(`<rect x="0.5" y="1.2" width="23" height="21.6" rx="4.4" stroke-width="2.2"/><rect x="6.25" y="7.6" width="11.5" height="8.8" rx="0.7" fill="currentColor" stroke="none"/>`),
		"window-large":       line(`<rect x="0.5" y="1.2" width="23" height="21.6" rx="4.4" stroke-width="2.2"/><rect x="4.25" y="6.5" width="15.5" height="11" rx="1.1" fill="currentColor" stroke="none"/>`),
	}
}
