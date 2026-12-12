package chat

import (
	"context"
	"os/exec"
	"time"

	"github.com/ayn2op/arikawa/v3/discord"
	"github.com/ayn2op/arikawa/v3/gateway"
	"github.com/ayn2op/discordo/internal/desktop"
	"github.com/ayn2op/discordo/internal/ui"
	"github.com/ayn2op/ningen/v3"
	"github.com/ayn2op/tview/cmd"
)

func (m *Model) WithDesktop(session *desktop.Session, attached bool) {
	m.desktop = session
	m.windowUnfocused = !attached
	m.trayUnread = make(map[discord.ChannelID]discord.MessageID)
	m.kitty = m.isKitty("kitty")
}

func (m Model) trackTrayMessage(message *discord.Message) {
	if m.desktop == nil || ui.IsMe(m.state, message.Author.ID) || m.state.UserIsBlocked(message.Author.ID) {
		return
	}
	if m.selectedChannel != nil && m.selectedChannel.ID == message.ChannelID && !m.windowUnfocused {
		return
	}
	if message.GuildID.IsValid() {
		if !m.state.MessageMentions(message).Has(ningen.MessageNotifies) {
			return
		}
	} else if m.state.ChannelIsMuted(message.ChannelID, ningen.UnreadOpts{}) {
		return
	}
	m.trayUnread[message.ChannelID] = max(m.trayUnread[message.ChannelID], message.ID)
	m.desktop.SetUnread(len(m.trayUnread))
}

func (m Model) seedTrayUnread(event *gateway.ReadyEvent) {
	if m.desktop == nil {
		return
	}
	for _, read := range event.ReadStates {
		latest := m.state.LastMessage(read.ChannelID)
		if read.MentionCount > 0 && latest.IsValid() {
			m.trayUnread[read.ChannelID] = max(latest, m.trayUnread[read.ChannelID])
		}
	}
	for _, dm := range event.PrivateChannels {
		read := m.state.ReadState.ReadState(dm.ID)
		if read != nil && dm.LastMessageID > read.LastMessageID &&
			!m.state.ChannelIsMuted(dm.ID, ningen.UnreadOpts{}) {
			m.trayUnread[dm.ID] = max(dm.LastMessageID, m.trayUnread[dm.ID])
		}
	}
	m.desktop.SetUnread(len(m.trayUnread))
}

func (m Model) clearTrayUnread(channel discord.ChannelID) {
	if _, ok := m.trayUnread[channel]; ok {
		delete(m.trayUnread, channel)
		m.desktop.SetUnread(len(m.trayUnread))
	}
}

func (m Model) readVisibleRoom() {
	if channel := m.selectedChannel; channel != nil {
		if latest := m.trayUnread[channel.ID]; latest.IsValid() {
			m.clearTrayUnread(channel.ID)
			go m.state.ReadState.MarkRead(channel.ID, latest)
		}
	}
}

func sendDesktopNotification(notification cmd.Notify) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	_ = exec.CommandContext(ctx, "notify-send", "--app-name=Discordo", "--icon="+desktop.AppID,
		"--", notification.Title, notification.Body).Run()
}
