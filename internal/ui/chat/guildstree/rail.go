package guildstree

import (
	"bytes"
	_ "embed"
	"image"
	"image/png"
	"io"
	"net/http"
	"slices"
	"strings"
	"time"
	"unicode"

	"github.com/ayn2op/arikawa/v3/discord"
	"github.com/ayn2op/discordo/internal/ui"
	"github.com/ayn2op/tview"
	"github.com/ayn2op/tview/button"
	"github.com/ayn2op/tview/cmd"
	"github.com/ayn2op/tview/column"
	tviewimage "github.com/ayn2op/tview/image"
	"github.com/ayn2op/tview/keybind"
	"github.com/ayn2op/tview/layout"
	"github.com/ayn2op/tview/row"
	"github.com/ayn2op/tview/spacer"
	"github.com/ayn2op/tview/text"
	"github.com/ayn2op/tview/tree"
	"github.com/ayn2op/tview/viewport"
	"github.com/gdamore/tcell/v3"
	"github.com/gdamore/tcell/v3/color"
)

const (
	RailWidth = 8
	tileRows  = 3
	iconCols  = RailWidth - 4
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

func (r rail) loadIcons() tview.Cmd {
	var tasks []tview.Cmd
	for _, entry := range r.entries {
		if entry.url == "" {
			continue
		}
		tasks = append(tasks, cmd.Task(func() tview.Msg {
			if entry.url == dmIconURL {
				icon, err := png.Decode(bytes.NewReader(dmIconPNG))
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

func (m Model) RailView(focused bool) tview.Widget {
	var tiles []tview.Widget
	for index, entry := range m.rail.entries {
		var style tview.Style
		if spans := entry.node.Spans(); len(spans) > 0 {
			style = spans[0].Style
		}
		var marker string
		accent := color.Fuchsia
		switch {
		case focused && index == m.rail.cursor:
			marker, accent = "▏", color.Aqua
		case entry.node == m.channelsRoot:
			marker, accent = "▏", color.Blue
		case style.HasUnderline():
			marker, accent = "•", color.Yellow
		case style.HasBold():
			marker, accent = "•", color.Green
		}
		var content tview.Widget = text.New(railInitials(entry.name)).
			Width(layout.Fixed(iconCols)).AlignX(tview.HorizontalAlignmentCenter).
			Style(tcell.StyleDefault.Foreground(accent).Bold(true))
		if entry.icon != nil {
			content = *entry.icon
		}
		tile := row.New(
			text.New(marker).Width(layout.Fixed(1)).Style(tcell.StyleDefault.Foreground(accent)),
			content,
			spacer.New().Width(layout.Fixed(1)),
		).AlignY(tview.VerticalAlignmentCenter)
		tiles = append(tiles, button.New(tile).Width(layout.Fill).Height(layout.Fixed(tileRows)).
			OnClick(railSelection(index)))
	}
	var content tview.Widget = column.New()
	if len(tiles) > 0 {
		servers := viewport.New(column.New(tiles[1:]...), m.rail.scroll).
			Axes(layout.Axes{Height: true}).
			Target(func(int) (int, int) { return max(0, m.rail.cursor-1) * tileRows, tileRows }).
			OnChange(func(s *viewport.ScrollState) tview.Msg { return railScroll(*s) })
		content = column.New(tiles[0], servers).AlignX(tview.HorizontalAlignmentCenter)
	}
	return ui.Box(content, m.cfg, focused).Padding(0, 0, 0, 0).
		Title(ui.Label("Guilds", m.cfg.Theme.Title, focused))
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
