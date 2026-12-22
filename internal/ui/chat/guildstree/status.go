package guildstree

import (
	"context"
	"time"

	"github.com/ayn2op/arikawa/v3/discord"
	"github.com/ayn2op/arikawa/v3/gateway"
	"github.com/ayn2op/discordo/internal/ui"
	"github.com/ayn2op/tview"
	"github.com/ayn2op/tview/button"
	"github.com/ayn2op/tview/cmd"
	"github.com/ayn2op/tview/layout"
	"github.com/ayn2op/tview/text"
)

// statuses are the statuses offered when the dot before your name is clicked, in the order shown.
var statuses = []struct {
	status discord.Status
	label  string
}{
	{discord.OnlineStatus, "online"},
	{discord.IdleStatus, "idle"},
	{discord.DoNotDisturbStatus, "dnd"},
	{discord.InvisibleStatus, "invisible"},
}

// toggleStatusMenuMsg is sent by the dot before your name, to show or hide the statuses to choose from.
type toggleStatusMenuMsg struct{}

// setStatusMsg is sent by a status in the menu, to show it to others.
type setStatusMsg struct{ status discord.Status }

// setStatus shows status to others, and keeps it for the notifications, which do not show while it is do not disturb.
func (m *Model) setStatus(status discord.Status) tview.Cmd {
	m.status = status
	m.cfg.Status = status
	return m.sendStatus()
}

// sendStatus sends the status chosen in the footer, if any, which reconnecting would otherwise reset.
func (m Model) sendStatus() tview.Cmd {
	status := m.status
	if status == "" {
		return nil
	}

	state := m.state
	return cmd.Task(func() tview.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := state.SendGateway(ctx, &gateway.UpdatePresenceCommand{Status: status}); err != nil {
			return ui.ErrorDialog("set status", err)
		}
		return nil
	})
}

// statusMenu returns a button per status, the current one bright, which set it when clicked.
func (m Model) statusMenu(current discord.Status) []tview.Widget {
	theme := m.cfg.Theme
	widgets := make([]tview.Widget, 0, len(statuses))
	for _, s := range statuses {
		label := theme.Footer.NormalStyle.Style
		if s.status == current {
			label = theme.Title.NormalStyle.Style
		}
		widgets = append(widgets, button.New(text.Rich(
			text.Span{Text: presenceDot + " ", Style: theme.GuildsTree.StatusStyle(s.status)},
			text.Span{Text: s.label, Style: label},
		).Wrapping(text.WrappingNone)).Width(layout.Shrink).OnClick(setStatusMsg{s.status}))
	}
	return widgets
}
