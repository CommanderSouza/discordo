package ui

import (
	"github.com/ayn2op/discordo/internal/config"
	"github.com/ayn2op/tview"
	"github.com/ayn2op/tview/box"
	"github.com/ayn2op/tview/column"
	"github.com/ayn2op/tview/layout"
	"github.com/ayn2op/tview/text"
	"github.com/gdamore/tcell/v3"
)

// Frame is the chrome around a pane. With ui.border.enabled it is a box with the title and footer in its border.
// Otherwise it is a header row with the title over a rule, the pane, and a footer row, so panes sit side by side
// with only a line between them; the rule takes the accent color while the pane has the focus.
type Frame struct {
	child   tview.Widget
	cfg     *config.Config
	focused bool

	title, footer tview.Widget
	width, height layout.Length
	// padding is top, bottom, left and right.
	padding    [4]int
	background tcell.Color
	borderSet  *tview.BorderSet
	// rule reports whether a rule is drawn under the header of a frame without a border, and footerRule above its footer.
	rule, footerRule bool
}

var _ tview.Widget = Frame{}

// Box returns child in a frame laid out and styled by cfg, highlighted while focused.
func Box(child tview.Widget, cfg *config.Config, focused bool) Frame {
	return Frame{
		child:   child,
		cfg:     cfg,
		focused: focused,
		width:   layout.Fill,
		height:  layout.Fill,
		padding: cfg.UI.Border.Padding,
		rule:    true,
	}
}

// Title sets the widget in the header, or nil for none.
func (f Frame) Title(title tview.Widget) Frame { f.title = title; return f }

// Footer sets the widget in the footer, or nil for none.
func (f Frame) Footer(footer tview.Widget) Frame { f.footer = footer; return f }

// Width sets the width of the frame.
func (f Frame) Width(width layout.Length) Frame { f.width = width; return f }

// Height sets the height of the frame.
func (f Frame) Height(height layout.Length) Frame { f.height = height; return f }

// Padding sets the empty cells between the frame and the child.
func (f Frame) Padding(top, bottom, left, right int) Frame {
	f.padding = [4]int{top, bottom, left, right}
	return f
}

// Background sets the color behind the child.
func (f Frame) Background(color tcell.Color) Frame { f.background = color; return f }

// BorderSet sets the characters of the border, which only a frame with ui.border.enabled has.
func (f Frame) BorderSet(set tview.BorderSet) Frame { f.borderSet = &set; return f }

// Rule sets whether a frame without a border draws a rule under its header.
func (f Frame) Rule(rule bool) Frame { f.rule = rule; return f }

// FooterRule sets whether a frame without a border draws a rule above its footer.
func (f Frame) FooterRule(rule bool) Frame { f.footerRule = rule; return f }

// Bordered reports whether frames are drawn as boxes.
func Bordered(cfg *config.Config) bool { return cfg.UI.Border.Enabled }

func (f Frame) widget() tview.Widget {
	if Bordered(f.cfg) {
		return f.box()
	}

	var rows []tview.Widget
	if f.title != nil {
		rows = append(rows, box.New(f.title).Padding(0, 0, 1, 1).Background(f.background).Height(layout.Fixed(1)))
		if f.rule {
			rows = append(rows, Rule(f.cfg, f.focused))
		}
	}

	top, bottom, left, right := f.padding[0], f.padding[1], f.padding[2], f.padding[3]
	rows = append(rows, box.New(f.child).Padding(top, bottom, left, right).Background(f.background).Height(f.childHeight()))
	if f.footer != nil {
		if f.footerRule {
			rows = append(rows, Rule(f.cfg, false))
		}
		rows = append(rows, box.New(f.footer).Padding(0, 0, 1, 1).Background(f.background).Height(layout.Fixed(1)))
	}
	return column.New(rows...).Width(f.width).Height(f.height)
}

// childHeight is Shrink for a frame that shrinks to its content, so the child is measured rather than stretched.
func (f Frame) childHeight() layout.Length {
	if f.height.IsShrink() {
		return layout.Shrink
	}
	return layout.Fill
}

func (f Frame) box() box.Widget {
	ui, theme := f.cfg.UI, f.cfg.Theme
	padding := f.padding
	widget := box.New(f.child).
		Padding(padding[0], padding[1], padding[2], padding[3]).
		Width(f.width).
		Height(f.height).
		Background(f.background).
		TitleAlignment(ui.Title.Alignment.HorizontalAlignment).
		FooterAlignment(ui.Footer.Alignment.HorizontalAlignment).
		Title(f.title).
		Footer(f.footer).
		Borders(tview.BordersAll)

	style, set := theme.Border.NormalStyle.Style, ui.Border.NormalSet.BorderSet
	if f.focused {
		style, set = theme.Border.ActiveStyle.Style, ui.Border.ActiveSet.BorderSet
	}
	if f.borderSet != nil {
		set = *f.borderSet
	}
	return widget.BorderStyle(style).BorderSet(set)
}

// InnerArea returns the part of area where the child is drawn.
func (f Frame) InnerArea(area tview.Rectangle) tview.Rectangle {
	if Bordered(f.cfg) {
		return f.box().InnerArea(area)
	}

	if f.title != nil {
		area.Y++
		area.Height--
		if f.rule {
			area.Y++
			area.Height--
		}
	}
	if f.footer != nil {
		area.Height--
		if f.footerRule {
			area.Height--
		}
	}
	area.X += f.padding[2]
	area.Y += f.padding[0]
	area.Width = max(area.Width-f.padding[2]-f.padding[3], 0)
	area.Height = max(area.Height-f.padding[0]-f.padding[1], 0)
	return area
}

func (f Frame) Size() (width, height layout.Length) { return f.width, f.height }

func (f Frame) Layout(limits layout.Limits) layout.Size { return f.widget().Layout(limits) }

func (f Frame) Draw(screen tview.Screen, area tview.Rectangle) { f.widget().Draw(screen, area) }

func (f Frame) Handle(msg tview.Msg, area tview.Rectangle) tview.Msg {
	return f.widget().Handle(msg, area)
}

// Label returns label on one line in the style of theme for whether its pane is focused, as the title or footer of a box, or nil if label is empty, so the box keeps no row for it.
func Label(label string, theme config.StyleThemeConfig, focused bool) tview.Widget {
	if label == "" {
		return nil
	}

	style := theme.NormalStyle.Style
	if focused {
		style = theme.ActiveStyle.Style
	}

	return text.New(label).Style(style).Wrapping(text.WrappingNone)
}

// line is a widget that fills its area with glyph, one row tall or one column wide.
type line struct {
	glyph    string
	style    tview.Style
	vertical bool
}

// Rule returns a horizontal line under a header, in the accent color while its pane is focused.
func Rule(cfg *config.Config, focused bool) tview.Widget {
	style := cfg.Theme.Border.NormalStyle.Style
	if focused {
		style = cfg.Theme.Border.ActiveStyle.Style
	}
	return line{glyph: "─", style: style}
}

// Separator returns the vertical line between two panes, or nil when panes are drawn as boxes.
func Separator(cfg *config.Config) tview.Widget {
	if Bordered(cfg) {
		return nil
	}
	return line{glyph: "│", style: cfg.Theme.Separator.Style, vertical: true}
}

func (l line) Size() (width, height layout.Length) {
	if l.vertical {
		return layout.Fixed(1), layout.Fill
	}
	return layout.Fill, layout.Fixed(1)
}

func (l line) Layout(limits layout.Limits) layout.Size {
	width, height := l.Size()
	return layout.Atomic(limits, width, height)
}

func (l line) Draw(screen tview.Screen, area tview.Rectangle) {
	for y := area.Y; y < area.Y+area.Height; y++ {
		for x := area.X; x < area.X+area.Width; x++ {
			screen.Put(x, y, l.glyph, l.style)
		}
	}
}

func (l line) Handle(msg tview.Msg, _ tview.Rectangle) tview.Msg { return msg }
