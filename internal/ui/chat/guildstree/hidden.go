package guildstree

import (
	"log/slog"

	"github.com/ayn2op/arikawa/v3/discord"
	"github.com/ayn2op/discordo/internal/ui"
	"github.com/ayn2op/tview/tree"
)

type toggleHiddenMsg struct{}

// toggleMuteMsg and toggleDeafenMsg are sent by the mic and headset buttons in the footer.
type (
	toggleMuteMsg   struct{}
	toggleDeafenMsg struct{}
)

func (m Model) ShowHidden() bool { return m.showHidden }

func (m Model) inGuild() bool {
	if m.channelsRoot == nil {
		return false
	}
	_, ok := m.channelsRoot.Reference().(discord.GuildID)
	return ok
}

func (m *Model) toggleHidden() {
	if !m.inGuild() {
		return
	}
	m.showHidden = !m.showHidden

	var current discord.ChannelID
	if m.current != nil {
		current, _ = m.current.Reference().(discord.ChannelID)
	}
	for guild, root := range m.guildNodes {
		if root == m.channelsRoot || len(root.Children()) > 0 {
			m.refreshGuildChannels(guild, root)
		}
	}

	next := m.channelNodes[current]
	if next == nil {
		next = firstChannel(m.channelsRoot)
	} else {
		m.expandPathToNode(next)
	}
	m.setCurrentNode(next)
}

func (m Model) refreshGuildChannels(guild discord.GuildID, root *tree.Node) {
	channels, err := m.state.Cabinet.Channels(guild)
	if err != nil {
		slog.Warn("cannot refresh channel visibility", "guild_id", guild, "err", err)
		return
	}
	old := make(map[discord.ChannelID]*tree.Node)
	root.Walk(func(node, _ *tree.Node) bool {
		if id, ok := node.Reference().(discord.ChannelID); ok {
			old[id] = node
			delete(m.channelNodes, id)
		}
		return true
	})
	root.ClearChildren()
	ui.SortGuildChannels(channels)
	m.createChannelNodes(root, channels)
	m.showVoiceMembers(guild)
	for _, channel := range channels {
		if previous, node := old[channel.ID], m.channelNodes[channel.ID]; previous != nil && node != nil {
			if channel.Type == discord.GuildForum && len(previous.Children()) > 0 {
				m.expandForum(node, channel)
			}
			node.SetExpanded(previous.Expanded())
		}
	}
}
