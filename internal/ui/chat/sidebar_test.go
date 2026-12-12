package chat

import (
	"errors"
	"testing"

	"github.com/ayn2op/arikawa/v3/discord"
	"github.com/ayn2op/arikawa/v3/gateway"
	"github.com/ayn2op/tview"
	"github.com/gdamore/tcell/v3"
)

func sidebarFixture(t *testing.T) (*Model, discord.Channel, discord.Channel) {
	t.Helper()
	m := newTestModel(t)
	me := discord.User{ID: 1, Username: "Alex"}
	partner := discord.User{ID: 2, Username: "Robin"}
	guild := discord.Guild{ID: 10, Name: "Studio", OwnerID: me.ID}
	category := discord.Channel{ID: 11, GuildID: guild.ID, Name: "Project Rooms", Type: discord.GuildCategory}
	general := discord.Channel{ID: 12, GuildID: guild.ID, ParentID: category.ID, Name: "general", Type: discord.GuildText}
	dm := discord.Channel{ID: 20, Type: discord.DirectMessage, DMRecipients: []discord.User{partner}}
	if err := errors.Join(
		m.state.MyselfSet(me, false),
		m.state.GuildSet(&guild, false),
		m.state.MemberSet(guild.ID, &discord.Member{User: me}, false),
		m.state.RoleSet(guild.ID, &discord.Role{ID: discord.RoleID(guild.ID)}, false),
		m.state.ChannelSet(&category, false),
		m.state.ChannelSet(&general, false),
		m.state.ChannelSet(&dm, false),
	); err != nil {
		t.Fatal(err)
	}
	ready := &gateway.ReadyEvent{Guilds: []gateway.GuildCreateEvent{{Guild: guild}}}
	m.loadGuildsTree(ready)
	m.syncPanes()
	return m, general, dm
}

func TestSidebarSwitchesBetweenGuildChannelsAndDMs(t *testing.T) {
	m, general, dm := sidebarFixture(t)
	if node := m.guildsTree.CurrentNode(); node == nil || node.Reference() != dm.ID {
		t.Fatal("the sidebar should start in Direct Messages")
	}
	area := tview.Rectangle{Width: 100, Height: 30}
	key := func(code tcell.Key, chars string, modifiers tcell.ModMask) {
		*m, _ = m.Update(m.View().Handle(tcell.NewEventKey(code, chars, modifiers), area))
	}
	key(tcell.KeyRune, "g", tcell.ModCtrl)
	key(tcell.KeyDown, "", tcell.ModNone)
	key(tcell.KeyEnter, "", tcell.ModNone)
	if node := m.guildsTree.CurrentNode(); m.focused != paneGuildsTree || node == nil || node.Reference() != general.ParentID {
		t.Fatal("opening a guild on the rail should focus its channels")
	}
	key(tcell.KeyDown, "", tcell.ModNone)
	node := m.guildsTree.CurrentNode()
	if node == nil || node.Reference() != general.ID {
		t.Fatal("channel navigation should stay inside the selected guild")
	}
	m.setSelectedChannel(&general)
	theme := m.cfg.Theme.GuildsTree
	if node.Spans()[0].Style.GetBackground() != theme.ActiveStyle.GetBackground() ||
		node.SelectedTextStyle().GetBackground() != theme.SelectedStyle.GetBackground() {
		t.Fatal("the open room and keyboard cursor should use their own theme colors")
	}

	// The first tile is the DM entry, above the guild icons.
	click := tview.MouseMsg{
		EventMouse: tcell.NewEventMouse(3, 2, tcell.ButtonPrimary, tcell.ModNone),
		Action:     tview.MouseLeftDown,
	}
	*m, _ = m.Update(m.View().Handle(click, area))
	if node := m.guildsTree.CurrentNode(); node == nil || node.Reference() != dm.ID {
		t.Fatal("clicking the DM tile should show conversations instead of guild channels")
	}
}
