package main

import "github.com/egoist/mygo/ui"

// Line icons in the style of Lucide, drawn in the text color.
var icons = map[string]*ui.SVG{}

func init() {
	for name, body := range map[string]string{
		"plus":               `<path d="M5 12h14"/><path d="M12 5v14"/>`,
		"search":             `<circle cx="11" cy="11" r="8"/><path d="m21 21-4.3-4.3"/>`,
		"x":                  `<path d="M18 6 6 18"/><path d="m6 6 12 12"/>`,
		"minus":              `<path d="M5 12h14"/>`,
		"sparkles":           `<path d="M9.5 2.5C10 7 12 9 16.5 9.5 12 10 10 12 9.5 16.5 9 12 7 10 2.5 9.5 7 9 9 7 9.5 2.5Z"/><path d="M18 14.5c.25 2 1.5 3.25 3.5 3.5-2 .25-3.25 1.5-3.5 3.5-.25-2-1.5-3.25-3.5-3.5 2-.25 3.25-1.5 3.5-3.5Z"/>`,
		"check":              `<path d="M20 6 9 17l-5-5"/>`,
		"edit":               `<path d="M12 20h9"/><path d="M16.5 3.5a2.12 2.12 0 0 1 3 3L7 19l-4 1 1-4Z"/>`,
		"circle":             `<circle cx="12" cy="12" r="9"/>`,
		"maximize":           `<path d="M15 3h6v6"/><path d="M9 21H3v-6"/><path d="m21 3-7 7"/><path d="m3 21 7-7"/>`,
		"file":               `<path d="M15 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V7Z"/><path d="M14 2v4a2 2 0 0 0 2 2h4"/>`,
		"undo":               `<path d="M9 14 4 9l5-5"/><path d="M4 9h10.5a5.5 5.5 0 0 1 0 11H11"/>`,
		"rows":               `<rect width="18" height="7" x="3" y="3" rx="1"/><rect width="18" height="7" x="3" y="14" rx="1"/>`,
		"list":               `<path d="M3 12h.01"/><path d="M3 18h.01"/><path d="M3 6h.01"/><path d="M8 12h13"/><path d="M8 18h13"/><path d="M8 6h13"/>`,
		"list-tree":          `<path d="M21 12h-8"/><path d="M21 6H8"/><path d="M21 18h-8"/><path d="M3 6v4c0 1.1.9 2 2 2h3"/><path d="M3 10v6c0 1.1.9 2 2 2h3"/>`,
		"panel-left":         `<rect width="18" height="18" x="3" y="3" rx="2"/><path d="M9 3v18"/>`,
		"folder":             `<path d="M20 20a2 2 0 0 0 2-2V8a2 2 0 0 0-2-2h-7.9a2 2 0 0 1-1.69-.9L9.6 3.9A2 2 0 0 0 7.93 3H4a2 2 0 0 0-2 2v13a2 2 0 0 0 2 2Z"/>`,
		"repo":               `<circle cx="6" cy="6" r="3"/><circle cx="6" cy="18" r="3"/><circle cx="18" cy="6" r="3"/><path d="M6 9v6"/><path d="M18 9a9 9 0 0 1-9 9"/>`,
		"server":             `<rect width="20" height="8" x="2" y="2" rx="2"/><rect width="20" height="8" x="2" y="14" rx="2"/><path d="M6 6h.01"/><path d="M6 18h.01"/>`,
		"chevron-down":       `<path d="m6 9 6 6 6-6"/>`,
		"chevron-right":      `<path d="m9 18 6-6-6-6"/>`,
		"switch":             `<path d="M3 7h18l-4-4M21 17H3l4 4"/>`,
		"refresh":            `<path d="M3 12a9 9 0 0 1 9-9 9.75 9.75 0 0 1 6.74 2.74L21 8"/><path d="M21 3v5h-5"/><path d="M21 12a9 9 0 0 1-9 9 9.75 9.75 0 0 1-6.74-2.74L3 16"/><path d="M8 16H3v5"/>`,
		"more":               `<circle cx="5" cy="12" r="1"/><circle cx="12" cy="12" r="1"/><circle cx="19" cy="12" r="1"/>`,
		"up":                 `<path d="m18 15-6-6-6 6"/>`,
		"wand":               `<path d="m21.64 3.64-1.28-1.28a1.21 1.21 0 0 0-1.72 0L2.36 18.64a1.21 1.21 0 0 0 0 1.72l1.28 1.28a1.2 1.2 0 0 0 1.72 0L21.64 5.36a1.2 1.2 0 0 0 0-1.72"/><path d="m14 7 3 3"/><path d="M5 6v4"/><path d="M19 14v4"/><path d="M10 2v2"/><path d="M7 8H3"/><path d="M21 16h-4"/><path d="M11 3H9"/>`,
		"open":               `<path d="M15 3h6v6"/><path d="M10 14 21 3"/><path d="M18 13v6a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2V8a2 2 0 0 1 2-2h6"/>`,
		"chevrons-down-up":   `<path d="m7 20 5-5 5 5"/><path d="m7 4 5 5 5-5"/>`,
		"chevrons-up-down":   `<path d="m7 15 5 5 5-5"/><path d="m7 9 5-5 5 5"/>`,
		"history":            `<path d="M3 12a9 9 0 1 0 9-9 9.75 9.75 0 0 0-6.74 2.74L3 8"/><path d="M3 3v5h5"/><path d="M12 7v5l4 2"/>`,
		"download":           `<path d="M21 15v4a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2v-4"/><path d="m7 10 5 5 5-5"/><path d="M12 15V3"/>`,
		"upload":             `<path d="M21 15v4a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2v-4"/><path d="m17 8-5-5-5 5"/><path d="M12 3v12"/>`,
		"arrow-down-to-line": `<path d="M12 17V3"/><path d="m6 11 6 6 6-6"/><path d="M19 21H5"/>`,
		"git-merge":          `<circle cx="18" cy="18" r="3"/><circle cx="6" cy="6" r="3"/><path d="M6 21V9a9 9 0 0 0 9 9"/>`,
		"trash":              `<path d="M3 6h18M9 6V3h6v3M5 6l1 15h12l1-15M10 10v7M14 10v7"/>`,
		"copy":               `<rect width="14" height="14" x="8" y="8" rx="2" ry="2"/><path d="M4 16c-1.1 0-2-.9-2-2V4c0-1.1.9-2 2-2h10c1.1 0 2 .9 2 2"/>`,
	} {
		icons[name] = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">` + body + `</svg>`))
	}
	icons["props"] = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 1024 1024" fill="currentColor"><path d="M859.755941 1024H164.244059C73.680793 1024 0 950.319207 0 859.755941V164.244059C0 73.680793 73.680793 0 164.244059 0h695.511882c90.563266 0 164.244059 73.680793 164.244059 164.244059v695.511882c0 90.563266-73.680793 164.244059-164.244059 164.244059zM164.244059 86.132617a78.201455 78.201455 0 0 0-78.111442 78.111442v695.511882a78.201455 78.201455 0 0 0 78.111442 78.111442h695.511882a78.201455 78.201455 0 0 0 78.111442-78.111442V164.244059a78.201455 78.201455 0 0 0-78.111442-78.111442z"/><path d="M350.791385 479.210197c-78.101441 0-141.640748-63.539308-141.640748-141.640748s63.539308-141.630747 141.640748-141.630747 141.630747 63.539308 141.630747 141.630747-63.529306 141.640748-141.630747 141.640748z m0-197.138878a55.508131 55.508131 0 1 0 55.49813 55.49813A55.56814 55.56814 0 0 0 350.791385 282.041315zM665.857538 794.436373c-78.091439 0-141.630747-63.539308-141.630747-141.630747s63.539308-141.640748 141.630747-141.640748 141.640748 63.539308 141.640748 141.640748-63.539308 141.630747-141.640748 141.630747z m0-197.138878a55.508131 55.508131 0 1 0 55.508131 55.508131 55.56814 55.56814 0 0 0-55.508131-55.508131z"/><path d="M239.95515 380.645759h-45.25663a43.07631 43.07631 0 0 1 0-86.142619h45.25663a43.07631 43.07631 0 0 1 0 86.142619zM841.853318 695.871934h-45.246628a43.07631 43.07631 0 1 1 0-86.142618h45.246628a43.07631 43.07631 0 0 1 0 86.142618zM521.07633 695.871934H194.69852a43.07631 43.07631 0 0 1 0-86.142618H521.07633a43.07631 43.07631 0 0 1 0 86.142618zM844.953773 380.645759h-371.754457a43.07631 43.07631 0 0 1 0-86.142619h371.754457a43.07631 43.07631 0 0 1 0 86.142619z"/></svg>`))
}

// iconButton is a small borderless button of an icon, as the actions on
// a row of VS Code's changes; its label names it to assistive technology
// and shows as its tooltip, or tip does when given. It is known by its
// icon and label both, so two buttons of one icon side by side, as the
// tree's and the commit's toggles can be, stay apart (#48).
func iconButton(c *ui.Context, name, label string, tip ...string) bool {
	tooltip := label
	if len(tip) > 0 {
		tooltip = tip[0]
	}
	return iconBase(c, name, label, tooltip, false).Clicked()
}

// iconToggle is an iconButton that stays highlighted while on, which a
// click turns off and on, telling whether it did.
func iconToggle(c *ui.Context, name, label, tip string, on *bool) bool {
	if !iconBase(c, name, label, tip, *on).Checked(*on).Clicked() {
		return false
	}
	*on = !*on
	return true
}

func iconBase(c *ui.Context, name, label, tip string, on bool) ui.Element {
	t := c.Theme()
	btnSz, iconSz := uiDim(22), uiDim(14)
	b := ui.ButtonBase(c.Key(name+"\x00"+label)).Size(btnSz, btnSz).Radius(uiDim(5)).Center().Tooltip(tip).Label(label).Cursor(ui.CursorPointer)
	color := t.Text
	switch {
	case on:
		b.Background(t.Accent.Alpha(0.18))
		color = t.Accent
	case b.Hovered():
		b.Background(t.Text.Alpha(0.12))
	}
	b.Children(func() { ui.Icon(c, icons[name]).Size(iconSz, iconSz).TextColor(color) })
	return b
}

// iconMenu is an icon button opening a menu, as iconButton looks.
func iconMenu(c *ui.Context, name, label string, build func(m *ui.Menu)) {
	btnSz, iconSz := uiDim(22), uiDim(14)
	b := ui.ButtonBase(c.Key(name)).Size(btnSz, btnSz).Radius(uiDim(5)).Center().Tooltip(label).Label(label).Cursor(ui.CursorPointer)
	if b.Hovered() {
		b.Background(c.Theme().Text.Alpha(0.12))
	}
	b.Children(func() { ui.Icon(c, icons[name]).Size(iconSz, iconSz) })
	b.Menu(build)
}
