package chat

import (
	"testing"

	"github.com/ayn2op/arikawa/v3/discord"
	"github.com/ayn2op/arikawa/v3/gateway"
	"github.com/ayn2op/discordo/internal/desktop"
	"github.com/ayn2op/ningen/v3/states/read"
)

func TestDesktopBadgeTracksUnreadDMUntilItIsRead(t *testing.T) {
	m, _, dm := sidebarFixture(t)
	m.WithDesktop(&desktop.Session{}, false)
	m.setSelectedChannel(&dm)
	message := discord.Message{ID: 101, ChannelID: dm.ID, Author: dm.DMRecipients[0]}
	m.trackTrayMessage(&message)
	if m.trayUnread[dm.ID] != message.ID {
		t.Fatal("an incoming DM while detached should be unread")
	}
	m.applyEvent(&read.UpdateEvent{
		ReadState: gateway.ReadState{ChannelID: dm.ID, LastMessageID: message.ID},
	})
	if len(m.trayUnread) != 0 {
		t.Fatal("reading the conversation should clear its badge")
	}

	m.windowUnfocused = false
	m.trackTrayMessage(&message)
	if len(m.trayUnread) != 0 {
		t.Fatal("a message in the visible room should not create an unread badge")
	}
}
