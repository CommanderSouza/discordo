package chat

import (
	"github.com/ayn2op/tview/help"
	"github.com/ayn2op/tview/keybind"
)

var _ help.KeyMap = Model{}

func (m Model) ShortHelp() []keybind.Keybind {
	short := make([]keybind.Keybind, 0, 16)
	if voice, ok := m.guildsTree.RoomVoiceKeybind(); ok && m.overlay == overlayNone {
		short = append(short, voice)
	}
	if m.focused == paneGuildRail && m.overlay == overlayNone {
		keys := m.cfg.Keybinds.GuildsTree
		short = append(short, keys.SelectUp.Keybind, keys.SelectDown.Keybind, keys.SelectCurrent.Keybind)
	}
	if active := m.activeKeyMap(); active != nil {
		short = append(short, active.ShortHelp()...)
	}
	short = append(short, m.baseShortHelp()...)
	return short
}

func (m Model) FullHelp() [][]keybind.Keybind {
	full := make([][]keybind.Keybind, 0, 8)
	if voice, ok := m.guildsTree.RoomVoiceKeybind(); ok && m.overlay == overlayNone {
		full = append(full, []keybind.Keybind{voice})
	}
	if m.focused == paneGuildRail && m.overlay == overlayNone {
		keys := m.cfg.Keybinds.GuildsTree
		full = append(full, []keybind.Keybind{
			keys.SelectUp.Keybind, keys.SelectDown.Keybind, keys.SelectTop.Keybind, keys.SelectBottom.Keybind, keys.SelectCurrent.Keybind,
		})
	}
	if active := m.activeKeyMap(); active != nil {
		full = append(full, active.FullHelp()...)
	}
	full = append(full, m.baseFullHelp()...)
	return full
}

func (m Model) activeKeyMap() help.KeyMap {
	if m.overlay != overlayNone {
		return m.cfg.Keybinds.Picker
	}

	switch m.focused {
	case paneGuildsTree:
		return m.guildsTree
	case paneMessagesList:
		return m.messagesList
	case paneComposer:
		return m.composer
	case paneMembersTree:
		return m.membersTree
	default:
		return nil
	}
}

func (m Model) baseShortHelp() []keybind.Keybind {
	cfg := m.cfg.Keybinds
	short := m.focusHelp()
	short = append(short, cfg.ToggleGuildsTree.Keybind, cfg.ToggleChannelsPicker.Keybind)
	return short
}

func (m Model) baseFullHelp() [][]keybind.Keybind {
	cfg := m.cfg.Keybinds
	return [][]keybind.Keybind{
		m.focusHelp(),
		{cfg.FocusPrevious.Keybind, cfg.FocusNext.Keybind},
		{cfg.ToggleGuildsTree.Keybind, cfg.ToggleMembersTree.Keybind, cfg.ToggleChannelsPicker.Keybind},
		{cfg.ToggleMute.Keybind, cfg.ToggleDeafen.Keybind, cfg.LeaveVoice.Keybind},
		{cfg.Logout.Keybind},
	}
}

func (m Model) focusHelp() []keybind.Keybind {
	keybinds := m.cfg.Keybinds
	focused := m.focused
	focusKeybinds := make([]keybind.Keybind, 0, 4)

	if m.guildsTreeVisible && focused != paneGuildRail {
		focusKeybinds = append(focusKeybinds, keybinds.FocusGuildsTree.Keybind)
	}
	if m.guildsTreeVisible && focused != paneGuildsTree {
		focusKeybinds = append(focusKeybinds, keybinds.FocusChannels.Keybind)
	}
	if focused != paneMessagesList {
		focusKeybinds = append(focusKeybinds, keybinds.FocusMessagesList.Keybind)
	}
	if !m.composer.Disabled() && focused != paneComposer {
		focusKeybinds = append(focusKeybinds, keybinds.FocusComposer.Keybind)
	}
	if m.membersTreeShown() && focused != paneMembersTree {
		focusKeybinds = append(focusKeybinds, keybinds.FocusMembersTree.Keybind)
	}

	return focusKeybinds
}
