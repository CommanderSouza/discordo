package password

import (
	"github.com/ayn2op/tview"
	"github.com/ayn2op/tview/button"
	"github.com/ayn2op/tview/column"
	"github.com/ayn2op/tview/layout"
	"github.com/ayn2op/tview/row"
	"github.com/ayn2op/tview/text"
	"github.com/ayn2op/tview/textinput"
	"github.com/gdamore/tcell/v3"
)

// focus is the input or button that receives keys.
type focus int

const (
	focusLogin focus = iota
	focusPassword
	focusButton
	focusCount
)

// Model is a login and a password input above a button. Tab and the arrow keys move the focus, Enter in an input moves to the next one, and Enter on the button or clicking it logs in.
type Model struct {
	login, password string
	// loginCursor and passwordCursor are the byte offsets of the cursor in login and password.
	loginCursor, passwordCursor int

	focus focus
	// buttonHovered reports whether the pointer is over the button.
	buttonHovered bool
	busy          bool
	challenge     challengeMsg
	code          string
	codeCursor    int
}

func (Model) Label() string {
	return "Password"
}

var _ tview.Model[Model] = Model{}

func (Model) Init() tview.Cmd { return nil }

func (m Model) Busy() bool { return m.busy }

func (m Model) AwaitingTOTP() bool { return m.challenge.ticket != "" }

func (m Model) Update(msg tview.Msg) (Model, tview.Cmd) {
	switch msg := msg.(type) {
	case challengeMsg:
		m.challenge, m.busy, m.focus = msg, false, focusLogin
		m.password, m.passwordCursor = "", 0
		return m, nil
	case error:
		m.busy = false
		if m.AwaitingTOTP() {
			m.focus = focusLogin
		}
		return m, nil
	}
	if m.busy {
		return m, nil
	}

	switch msg := msg.(type) {
	case loginMsg:
		m.login, m.loginCursor = msg.text, msg.cursor
	case passwordMsg:
		m.password, m.passwordCursor = msg.text, msg.cursor
	case codeMsg:
		m.code, m.codeCursor = msg.text, msg.cursor
	case backMsg:
		m.challenge, m.code, m.codeCursor, m.focus = challengeMsg{}, "", 0, focusPassword
	case focusMsg:
		m.focus = focus(msg)
	case hoverMsg:
		m.buttonHovered = bool(msg)
	case tview.KeyMsg:
		switch msg.Key() {
		case tcell.KeyEsc:
			if m.AwaitingTOTP() {
				return m.Update(backMsg{})
			}
		case tcell.KeyTab, tcell.KeyDown:
			m.focus = (m.focus + 1) % focusCount
		case tcell.KeyBacktab, tcell.KeyUp:
			m.focus = (m.focus + focusCount - 1) % focusCount
		}
	case submitMsg:
		if m.AwaitingTOTP() {
			if len(m.code) != 6 {
				return m, nil
			}
			for _, digit := range m.code {
				if digit < '0' || digit > '9' {
					return m, nil
				}
			}
			command := submitTOTP(m.code, m.challenge)
			m.busy, m.code, m.codeCursor = true, "", 0
			return m, command
		}
		if m.login == "" || m.password == "" {
			return m, nil
		}
		m.busy = true
		return m, submitLogin(m.login, m.password)
	}
	return m, nil
}

func (m Model) View() tview.Widget {
	if m.AwaitingTOTP() {
		return m.authenticatorView()
	}
	labelWidth := layout.Fixed(len("Password") + 1)
	login := textinput.New(m.login, m.loginCursor).
		Focused(m.focus == focusLogin).
		OnInput(func(text string, cursor int) tview.Msg { return loginMsg{text, cursor} }).
		OnSubmit(focusMsg(focusPassword))
	password := textinput.New(m.password, m.passwordCursor).
		Mask("*").
		Focused(m.focus == focusPassword).
		OnInput(func(text string, cursor int) tview.Msg { return passwordMsg{text, cursor} }).
		OnSubmit(focusMsg(focusButton))
	buttonStyle := tcell.StyleDefault
	switch {
	case m.focus == focusButton:
		buttonStyle = buttonStyle.Reverse(true)
	case m.buttonHovered:
		buttonStyle = buttonStyle.Underline(true)
	}
	label := "Login"
	if m.busy {
		label = "Signing in…"
	}
	submit := button.New(text.New(label)).
		Style(buttonStyle).
		Width(layout.Shrink).
		Focused(m.focus == focusButton).
		Hovered(m.buttonHovered).
		OnHover(func(hovered bool) tview.Msg { return hoverMsg(hovered) }).
		OnClick(submitMsg{})
	return column.New(
		row.New(text.New("Login").Width(labelWidth), login).Height(layout.Shrink),
		row.New(text.New("Password").Width(labelWidth), password).Height(layout.Shrink),
		submit,
	).Spacing(1).AlignX(tview.HorizontalAlignmentCenter)
}

func (m Model) authenticatorView() tview.Widget {
	message := "Enter the six-digit code from your authenticator app."
	if m.busy {
		message = "Verifying code…"
	}
	code := textinput.New(m.code, m.codeCursor).
		Mask("*").
		Focused(m.focus == focusLogin && !m.busy).
		OnInput(func(text string, cursor int) tview.Msg { return codeMsg{text, cursor} }).
		OnSubmit(submitMsg{})
	verify := m.authenticatorButton("Verify", focusPassword, submitMsg{})
	back := m.authenticatorButton("Back", focusButton, backMsg{})
	return column.New(
		text.New(message).Height(layout.Shrink),
		row.New(text.New("Code").Width(layout.Fixed(5)), code).Height(layout.Shrink),
		row.New(verify, back).Spacing(2).Width(layout.Shrink).Height(layout.Shrink),
	).Spacing(1).AlignX(tview.HorizontalAlignmentCenter)
}

func (m Model) authenticatorButton(label string, target focus, action tview.Msg) tview.Widget {
	focused := m.focus == target && !m.busy
	return button.New(text.New(label)).
		Style(tcell.StyleDefault.Reverse(focused)).
		Focused(focused).
		Width(layout.Shrink).
		OnClick(action)
}
