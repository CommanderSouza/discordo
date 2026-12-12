package password

import (
	"errors"

	"github.com/ayn2op/arikawa/v3/utils/httputil"
	"github.com/ayn2op/discordo/internal/http"
	"github.com/ayn2op/tview"
	"github.com/ayn2op/tview/cmd"
)

type TokenMsg string

type challengeMsg struct {
	ticket, loginInstanceID string
}

// inputMsg is the text and cursor that typing in an input left.
type inputMsg struct {
	text   string
	cursor int
}

type (
	loginMsg    inputMsg
	passwordMsg inputMsg
	codeMsg     inputMsg
	focusMsg    focus
	hoverMsg    bool
	submitMsg   struct{}
	backMsg     struct{}
)

func loginHeaders() httputil.RequestOption {
	headers := http.Headers()
	headers.Set("Referer", "https://discord.com/login")
	return httputil.WithHeaders(headers)
}

func submitLogin(login, password string) tview.Cmd {
	return cmd.Task(func() tview.Msg {
		client := http.NewClient("")
		client.OnRequest = append(client.OnRequest, loginHeaders())

		loginResp, err := client.Login(login, password)
		if err != nil {
			return err
		}

		if loginResp.Token != "" {
			return TokenMsg(loginResp.Token)
		}

		if loginResp.MFA && loginResp.TOTP && loginResp.Ticket != "" {
			return challengeMsg{ticket: loginResp.Ticket, loginInstanceID: loginResp.LoginInstanceID}
		}
		if loginResp.MFA {
			return ErrUnsupportedMFA
		}

		return errors.New("login response did not include a token")
	})
}

var ErrUnsupportedMFA = errors.New("unsupported multi-factor method")

func submitTOTP(code string, challenge challengeMsg) tview.Cmd {
	return cmd.Task(func() tview.Msg {
		client := http.NewClient("")
		client.OnRequest = append(client.OnRequest, loginHeaders())
		response, err := client.TOTP(code, challenge.ticket, challenge.loginInstanceID)
		if err != nil {
			return err
		}
		if response.Token == "" {
			return errors.New("verification response did not include a token")
		}
		return TokenMsg(response.Token)
	})
}
