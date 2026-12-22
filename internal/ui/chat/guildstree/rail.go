package guildstree

import (
	"bytes"
	_ "embed"
	"image"
	imagecolor "image/color"
	"image/png"
	"io"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/ayn2op/arikawa/v3/discord"
	"github.com/ayn2op/discordo/internal/ui"
	"github.com/ayn2op/ningen/v3"
	"github.com/ayn2op/tview"
	"github.com/ayn2op/tview/button"
	"github.com/ayn2op/tview/cmd"
	"github.com/ayn2op/tview/column"
	tviewimage "github.com/ayn2op/tview/image"
	"github.com/ayn2op/tview/keybind"
	"github.com/ayn2op/tview/layout"
	"github.com/ayn2op/tview/text"
	"github.com/ayn2op/tview/tree"
	"github.com/ayn2op/tview/viewport"
	"github.com/gdamore/tcell/v3"
	"github.com/gdamore/tcell/v3/color"
)

const (
	RailWidth = 8
	railInner = RailWidth - 2
	tileRows  = 3
	iconCols  = railInner - 2
	dmIconURL = "embedded:direct-messages"
)

//go:generate rsvg-convert -w 64 -h 64 dm.svg -o dm.png
//go:embed dm.png
var dmIconPNG []byte

type railEntry struct {
	node *tree.Node
	name string
	url  string
	icon *tviewimage.Widget
	// What is unread in the guild or the direct messages, kept by refreshRailEntry.
	unread   ningen.UnreadIndication
	mentions int
}

type rail struct {
	entries []railEntry
	cursor  int
	scroll  viewport.ScrollState
}

type railSelection int
type railScroll viewport.ScrollState

type IconLoadedMsg struct {
	url  string
	icon image.Image
}

var iconClient = &http.Client{
	Timeout: 8 * time.Second,
	Transport: &http.Transport{
		Proxy:               http.ProxyFromEnvironment,
		MaxConnsPerHost:     4,
		IdleConnTimeout:     30 * time.Second,
		TLSHandshakeTimeout: 5 * time.Second,
	},
}

// dmIcon returns the Discord logo of the direct messages tile in tint.
func dmIcon(tint color.Color) (image.Image, error) {
	logo, err := png.Decode(bytes.NewReader(dmIconPNG))
	if err != nil {
		return nil, err
	}

	red, green, blue := tint.RGB()
	if red < 0 {
		return logo, nil
	}

	// The logo is a shape: only its alpha is kept, under the color of tint.
	bounds := logo.Bounds()
	icon := image.NewNRGBA(bounds)
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			_, _, _, alpha := logo.At(x, y).RGBA()
			icon.SetNRGBA(x, y, imagecolor.NRGBA{uint8(red), uint8(green), uint8(blue), uint8(alpha >> 8)})
		}
	}
	return icon, nil
}

// ReloadDMIcon draws the Discord logo of the direct messages tile again, in the color of the theme, after it changed.
func (m Model) ReloadDMIcon() tview.Cmd {
	if !slices.ContainsFunc(m.rail.entries, func(entry railEntry) bool { return entry.url == dmIconURL }) {
		return nil
	}

	tint := m.cfg.Theme.GuildsTree.RailDMIconStyle.GetForeground()
	return cmd.Task(func() tview.Msg {
		icon, err := dmIcon(tint)
		if err != nil {
			return nil
		}
		return IconLoadedMsg{url: dmIconURL, icon: icon}
	})
}

func (r rail) loadIcons(dmTint color.Color) tview.Cmd {
	var tasks []tview.Cmd
	for _, entry := range r.entries {
		if entry.url == "" {
			continue
		}
		tasks = append(tasks, cmd.Task(func() tview.Msg {
			if entry.url == dmIconURL {
				icon, err := dmIcon(dmTint)
				if err != nil {
					return nil
				}
				return IconLoadedMsg{url: entry.url, icon: icon}
			}
			resp, err := iconClient.Get(entry.url + "?size=32")
			if err != nil {
				return nil
			}
			defer resp.Body.Close()
			if resp.StatusCode != http.StatusOK {
				return nil
			}
			icon, _, err := image.Decode(io.LimitReader(resp.Body, 128*1024))
			if err != nil {
				return nil
			}
			return IconLoadedMsg{url: entry.url, icon: icon}
		}))
	}
	return cmd.Batch(tasks)
}

func (r rail) deleteIcons() tview.Cmd {
	var tasks []tview.Cmd
	for _, entry := range r.entries {
		if entry.icon != nil {
			tasks = append(tasks, entry.icon.Delete())
		}
	}
	return cmd.Batch(tasks)
}

func (m Model) ReplayIcons() tview.Cmd {
	var tasks []tview.Cmd
	for _, entry := range m.rail.entries {
		if entry.icon != nil {
			tasks = append(tasks, entry.icon.Transmit())
		}
	}
	return cmd.Batch(tasks)
}

func (m *Model) SetRailIcon(msg IconLoadedMsg, kittyID int, compressor tviewimage.Compressor) tview.Cmd {
	for index := range m.rail.entries {
		entry := &m.rail.entries[index]
		if entry.url == msg.url {
			var deleteOld tview.Cmd
			if entry.icon != nil {
				deleteOld = entry.icon.Delete()
			}
			icon := tviewimage.New(msg.icon).Width(iconCols)
			if kittyID != 0 {
				icon = icon.Kitty(kittyID).Compressor(compressor)
			}
			entry.icon = &icon
			return cmd.Batch{deleteOld, icon.Transmit()}
		}
	}
	return nil
}

// refreshRailEntry recounts what is unread in the guild or the direct messages of node for its tile.
func (m Model) refreshRailEntry(node *tree.Node) {
	index := slices.IndexFunc(m.rail.entries, func(entry railEntry) bool { return entry.node == node })
	if node == nil || index < 0 {
		return
	}
	entry := &m.rail.entries[index]
	switch ref := node.Reference().(type) {
	case discord.GuildID:
		entry.unread = m.state.GuildIsUnread(ref, ningen.GuildUnreadOpts{IncludeMutedCategories: true})
		channels, _ := m.state.Cabinet.Channels(ref)
		entry.mentions = m.mentions(channels...)
	case dmNode:
		channels, _ := m.state.Cabinet.PrivateChannels()
		entry.unread = ningen.ChannelRead
		for _, channel := range channels {
			entry.unread = max(entry.unread, m.channelUnread(channel.ID))
		}
		entry.mentions = m.mentions(channels...)
	}
}

// UpdateRail returns true when a tile was activated and the channels pane should take focus.
func (m *Model) UpdateRail(msg tview.Msg) bool {
	r := &m.rail
	if len(r.entries) == 0 {
		return false
	}
	keys := m.cfg.Keybinds.GuildsTree.TreeKeybinds
	switch msg := msg.(type) {
	case railSelection:
		// A click can arrive after the guild list shrank (left or removed guild).
		if int(msg) < 0 || int(msg) >= len(r.entries) {
			return false
		}
		m.showChannels(r.entries[int(msg)].node)
		return true
	case railScroll:
		r.scroll = viewport.ScrollState(msg)
	case tview.KeyMsg:
		switch {
		case keybind.Matches(msg, keys.SelectUp.Keybind):
			r.cursor = max(0, r.cursor-1)
		case keybind.Matches(msg, keys.SelectDown.Keybind):
			r.cursor = min(len(r.entries)-1, r.cursor+1)
		case keybind.Matches(msg, keys.SelectTop.Keybind):
			r.cursor = 0
		case keybind.Matches(msg, keys.SelectBottom.Keybind):
			r.cursor = len(r.entries) - 1
		case keybind.Matches(msg, keys.SelectCurrent.Keybind):
			return m.UpdateRail(railSelection(r.cursor))
		default:
			return false
		}
		r.scroll.ScrollToTarget()
	}
	return false
}

// RailView shows a tile per workspace: a square behind the icon of the open one (blue where the rail's cursor is),
// and in its corner a dot when it has unread messages or a badge counting unread mentions.
func (m Model) RailView(focused bool) tview.Widget {
	theme := m.cfg.Theme.GuildsTree
	// Tiles with no square of their own take the background of the rail.
	base := theme.RailStyle.GetBackground()
	tiles := make([]railTile, len(m.rail.entries))
	for index, entry := range m.rail.entries {
		tile := railTile{box: base, above: base, base: base}
		switch {
		case focused && index == m.rail.cursor:
			tile.box = theme.RailCursorStyle.GetBackground()
		case entry.node == m.channelsRoot:
			tile.box = theme.RailActiveStyle.GetBackground()
		}
		// The DM tile has its own bottom edge, so the first guild has no square above it.
		if index > 1 {
			tile.above = tiles[index-1].box
		}

		boxed := tcell.StyleDefault.Background(tile.box)
		tile.icon = text.New(railInitials(entry.name)).
			Width(layout.Fixed(iconCols)).AlignX(tview.HorizontalAlignmentCenter).
			Style(boxed.Foreground(m.cfg.Theme.Title.NormalStyle.GetForeground()).Bold(true))
		if entry.icon != nil {
			tile.icon = *entry.icon
		}
		switch {
		case entry.mentions > 9:
			tile.corner, tile.cornerStyle = "+", theme.MentionBadgeStyle.Style
		case entry.mentions > 0:
			tile.corner, tile.cornerStyle = strconv.Itoa(entry.mentions), theme.MentionBadgeStyle.Style
		case entry.unread != ningen.ChannelRead:
			tile.corner, tile.cornerStyle = unreadGlyph, tview.MergeStyle(boxed, theme.UnreadMarkerStyle.Style)
		}
		tiles[index] = tile
	}

	var content tview.Widget = column.New()
	if len(tiles) > 0 {
		tileButton := func(index int) tview.Widget {
			return button.New(tiles[index]).Width(layout.Fill).Height(layout.Fixed(tileRows)).OnClick(railSelection(index))
		}
		guilds := []tview.Widget{}
		for index := 1; index < len(tiles); index++ {
			guilds = append(guilds, tileButton(index))
		}
		guilds = append(guilds, railEdge{above: tiles[len(tiles)-1].box, below: base})
		if len(tiles) == 1 {
			guilds = nil
		}
		servers := viewport.New(column.New(guilds...), m.rail.scroll).
			Axes(layout.Axes{Height: true}).
			Target(func(int) (int, int) { return max(0, m.rail.cursor-1) * tileRows, tileRows + 1 }).
			OnChange(func(s *viewport.ScrollState) tview.Msg { return railScroll(*s) })
		content = column.New(tileButton(0), railEdge{above: tiles[0].box, below: base}, servers).AlignX(tview.HorizontalAlignmentCenter)
	}
	frame := ui.Box(content, m.cfg, focused).Padding(0, 0, 0, 0).Background(base)
	if ui.Bordered(m.cfg) {
		return frame.Title(ui.Label("Guilds", m.cfg.Theme.Title, focused))
	}
	// Without a border the rail lines up with the rule under the headers of the other panes.
	return frame.Padding(1, 0, 0, 0)
}

// railTile draws a workspace on the rail: an edge row, then its icon two rows tall between a margin column and
// a corner column. A square of color box fills it from half of the edge row down to half of the next tile's edge row,
// so the icon sits in its middle; above is the color of the square of the tile before, whose bottom half-row it draws.
type railTile struct {
	icon             tview.Widget
	box, above, base tcell.Color
	corner           string
	cornerStyle      tview.Style
}

// Size returns a width that fills the rail, so the cells beside the square take the rail's background.
func (t railTile) Size() (width, height layout.Length) {
	return layout.Fill, layout.Fixed(tileRows)
}

func (t railTile) Layout(limits layout.Limits) layout.Size {
	width, height := t.Size()
	return layout.Atomic(limits, width, height)
}

func (t railTile) Draw(screen tview.Screen, area tview.Rectangle) {
	screen.FillArea(area.X, area.Y, area.Width, min(area.Height, tileRows), ' ', tcell.StyleDefault.Background(t.base))
	area = squareArea(area)
	boxed := tcell.StyleDefault.Background(t.box)
	edge, edgeStyle := halfEdge(t.above, t.box)
	for x := range area.Width {
		screen.Put(area.X+x, area.Y, edge, edgeStyle)
		for y := 1; y < min(area.Height, tileRows); y++ {
			screen.Put(area.X+x, area.Y+y, " ", boxed)
		}
	}
	if area.Height < tileRows {
		return
	}
	t.icon.Draw(screen, tview.Rectangle{X: area.X + 1, Y: area.Y + 1, Width: iconCols, Height: tileRows - 1})
	if t.corner != "" {
		screen.Put(area.X+area.Width-1, area.Y+1, t.corner, t.cornerStyle)
	}
}

// squareArea returns the columns of area that the square of a tile takes, in its middle.
func squareArea(area tview.Rectangle) tview.Rectangle {
	width := min(area.Width, railInner)
	area.X += (area.Width - width) / 2
	area.Width = width
	return area
}

func (t railTile) Handle(msg tview.Msg, _ tview.Rectangle) tview.Msg { return msg }

// railEdge is the row under the last tile of a list, which holds the bottom half-row of its square over below.
type railEdge struct{ above, below tcell.Color }

func (e railEdge) Size() (width, height layout.Length) {
	return layout.Fill, layout.Fixed(1)
}

func (e railEdge) Layout(limits layout.Limits) layout.Size {
	width, height := e.Size()
	return layout.Atomic(limits, width, height)
}

func (e railEdge) Draw(screen tview.Screen, area tview.Rectangle) {
	screen.FillArea(area.X, area.Y, area.Width, min(area.Height, 1), ' ', tcell.StyleDefault.Background(e.below))
	area = squareArea(area)
	edge, style := halfEdge(e.above, e.below)
	for x := range area.Width {
		screen.Put(area.X+x, area.Y, edge, style)
	}
}

func (e railEdge) Handle(msg tview.Msg, _ tview.Rectangle) tview.Msg { return msg }

// halfEdge returns the cell between a square of color above and one of color below, either of which may be Default for none.
func halfEdge(above, below tcell.Color) (string, tview.Style) {
	switch {
	case above != color.Default:
		return "▀", tcell.StyleDefault.Foreground(above).Background(below)
	case below != color.Default:
		return "▄", tcell.StyleDefault.Foreground(below)
	}
	return " ", tcell.StyleDefault
}

func railInitials(name string) string {
	var initials []rune
	for _, word := range strings.Fields(name) {
		for _, character := range word {
			if unicode.IsLetter(character) || unicode.IsDigit(character) {
				initials = append(initials, unicode.ToUpper(character))
				break
			}
		}
		if len(initials) == 2 {
			break
		}
	}
	if len(initials) == 0 {
		return "?"
	}
	return string(initials)
}

func (m Model) channelRoot() *tree.Node {
	if m.channelsRoot != nil {
		return m.channelsRoot
	}
	return m.root
}

func firstChannel(root *tree.Node) *tree.Node {
	if children := root.Children(); len(children) > 0 {
		return children[0]
	}
	return nil
}

func (m *Model) showChannels(node *tree.Node) {
	m.channelsRoot = node
	if index := slices.IndexFunc(m.rail.entries, func(entry railEntry) bool { return entry.node == node }); index >= 0 {
		m.rail.cursor = index
		m.rail.scroll.ScrollToTarget()
	}
	if len(node.Children()) == 0 {
		m.selectNode(node)
	}
	node.Expand()
	if active := m.channelNodes[m.activeChannel]; active != nil && len(node.PathTo(active)) > 0 {
		m.expandPathToNode(active)
		m.setCurrentNode(active)
	} else {
		m.setCurrentNode(firstChannel(node))
	}
}

func (m *Model) showNodeWorkspace(node *tree.Node) {
	for _, ancestor := range m.root.PathTo(node) {
		switch ancestor.Reference().(type) {
		case dmNode, discord.GuildID:
			if m.channelsRoot != ancestor {
				m.showChannels(ancestor)
			}
			return
		}
	}
}

func (m *Model) SetActiveChannel(channel *discord.Channel) {
	var id discord.ChannelID
	if channel != nil {
		id = channel.ID
	}
	if id == m.activeChannel {
		return
	}
	previous := m.activeChannel
	m.activeChannel = id
	if node := m.channelNodes[previous]; node != nil {
		if old, err := m.state.Cabinet.Channel(previous); err == nil {
			m.styleChannelNode(node, *old)
		}
	}
	if channel != nil {
		if node := m.channelNodes[id]; node != nil {
			m.styleChannelNode(node, *channel)
		}
	}
}
