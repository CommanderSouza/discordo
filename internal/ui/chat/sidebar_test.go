package chat

import (
	"errors"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/ayn2op/arikawa/v3/discord"
	"github.com/ayn2op/arikawa/v3/gateway"
	"github.com/ayn2op/discordo/internal/ui/chat/guildstree"
	"github.com/ayn2op/ningen/v3/states/read"
	"github.com/ayn2op/tview"
	"github.com/gdamore/tcell/v3"
	"github.com/gdamore/tcell/v3/vt"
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

func sendSidebarKey(m *Model, area tview.Rectangle, code tcell.Key, chars string, modifiers tcell.ModMask) {
	*m, _ = m.Update(m.View().Handle(tcell.NewEventKey(code, chars, modifiers), area))
}

func TestSidebarSwitchesBetweenGuildChannelsAndDMs(t *testing.T) {
	m, general, dm := sidebarFixture(t)
	if node := m.guildsTree.CurrentNode(); node == nil || node.Reference() != dm.ID {
		t.Fatal("the sidebar should start in Direct Messages")
	}
	area := tview.Rectangle{Width: 100, Height: 30}
	key := func(code tcell.Key, chars string, modifiers tcell.ModMask) {
		sendSidebarKey(m, area, code, chars, modifiers)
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
	if node.Spans()[1].Style.GetBackground() != theme.ActiveStyle.GetBackground() ||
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

func TestHiddenChannelToggleWithMouseAndKeyboard(t *testing.T) {
	m, general, _ := sidebarFixture(t)
	hidden := discord.Channel{ID: 14, GuildID: general.GuildID, Position: -1, Type: discord.GuildCategory, Name: "__hidden__"}
	child := discord.Channel{ID: 15, GuildID: general.GuildID, ParentID: hidden.ID, Type: discord.GuildText, Name: "in-hidden-group"}
	if err := errors.Join(m.state.ChannelSet(&hidden, false), m.state.ChannelSet(&child, false)); err != nil {
		t.Fatal(err)
	}

	area := tview.Rectangle{Width: 100, Height: 30}
	sendSidebarKey(m, area, tcell.KeyRune, "g", tcell.ModCtrl)
	sendSidebarKey(m, area, tcell.KeyDown, "", tcell.ModNone)
	sendSidebarKey(m, area, tcell.KeyEnter, "", tcell.ModNone)
	if node := m.guildsTree.CurrentNode(); node == nil || node.Reference() != general.ParentID {
		t.Fatal("the hidden placeholder should be absent before toggling")
	}

	x, y := findOnScreen(t, m.View(), area, "hidden")
	click := tview.MouseMsg{
		EventMouse: tcell.NewEventMouse(x, y, tcell.ButtonPrimary, tcell.ModNone),
		Action:     tview.MouseLeftDown,
	}
	*m, _ = m.Update(m.View().Handle(click, area))
	if !m.guildsTree.ShowHidden() {
		t.Fatal("clicking the footer should enable hidden channels")
	}
	sendSidebarKey(m, area, tcell.KeyUp, "", tcell.ModNone)
	if node := m.guildsTree.CurrentNode(); node == nil || node.Reference() != child.ID {
		t.Fatal("the footer toggle should reveal the hidden category")
	}
	sendSidebarKey(m, area, tcell.KeyRune, "H", tcell.ModNone)
	if node := m.guildsTree.CurrentNode(); node == nil || node.Reference() != general.ParentID {
		t.Fatal("hiding the selected placeholder should return the cursor to a visible row")
	}
}

func TestUnreadDotForFirstDMMessageUntilRead(t *testing.T) {
	m, _, dm := sidebarFixture(t)
	message := discord.Message{ID: 101, ChannelID: dm.ID, Author: dm.DMRecipients[0]}
	m.updatePane(paneGuildsTree, &gateway.MessageCreateEvent{Message: message})
	dotted := func() bool {
		return m.guildsTree.CurrentNode().Spans()[0].Text == "●"
	}
	if !dotted() {
		t.Fatal("a new message needs an unread dot even before a read cursor exists")
	}
	m.updatePane(paneGuildsTree, &read.UpdateEvent{
		ReadState: gateway.ReadState{ChannelID: dm.ID, LastMessageID: message.ID},
	})
	if dotted() {
		t.Fatal("reading that message should remove the unread dot")
	}
}

func TestVoiceRoomKeepsJoinShortcutAcrossFocusChanges(t *testing.T) {
	m, general, _ := sidebarFixture(t)
	voice := discord.Channel{ID: 14, GuildID: general.GuildID, Type: discord.GuildVoice, Name: "Studio call"}
	if err := m.state.ChannelSet(&voice, false); err != nil {
		t.Fatal(err)
	}
	m.updatePane(paneGuildsTree, guildstree.NavigateMsg{ChannelID: voice.ID})
	*m, _ = m.Update(guildstree.ChannelLoadedMsg{Channel: voice})
	if m.focused != paneGuildsTree {
		t.Fatal("opening the voice room sent focus away from Channels")
	}
	checkHelp := func() {
		t.Helper()
		if help := m.ShortHelp(); len(help) == 0 || help[0].Help().Desc != "join voice" {
			t.Fatal("Join voice should remain first in the help bar")
		}
	}
	checkHelp()
	m.setFocus(paneComposer)
	m.syncPanes()
	if m.focused != paneComposer {
		t.Fatal("voice text chat should still be available when permitted")
	}
	checkHelp()
	area := tview.Rectangle{Width: 100, Height: 30}
	join := tcell.NewEventKey(tcell.KeyRune, "j", tcell.ModAlt)
	if _, command := m.Update(m.View().Handle(join, area)); command == nil {
		t.Fatal("Alt+J should reach the voice room action from the text composer")
	}
}

// findOnScreen draws widget in area and returns where label starts.
func findOnScreen(t *testing.T, widget tview.Widget, area tview.Rectangle, label string) (int, int) {
	t.Helper()
	screen, err := tcell.NewTerminfoScreenFromTty(vt.NewMockTerm(vt.MockOptSize{X: vt.Col(area.Width), Y: vt.Row(area.Height)}))
	if err != nil {
		t.Fatal(err)
	}
	if err := screen.Init(); err != nil {
		t.Fatal(err)
	}
	defer screen.Fini()
	widget.Draw(screen, area)
	for y := range area.Height {
		var line strings.Builder
		for x := range area.Width {
			str, _, _ := screen.Get(x, y)
			line.WriteString(str)
		}
		if x := strings.Index(line.String(), label); x >= 0 {
			return utf8.RuneCountInString(line.String()[:x]), y
		}
	}
	t.Fatalf("%q is not on the screen", label)
	return 0, 0
}
