package login

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"

	"github.com/ayn2op/arikawa/v3/utils/httputil"
	"github.com/ayn2op/discordo/internal/ui"
	"github.com/ayn2op/discordo/internal/ui/login/password"
	"github.com/ayn2op/tview"
)

// selectTabMsg switches to the tab at an index.
type selectTabMsg int

func showErrorDialog(err error, active tab, verifying bool) tview.Cmd {
	message := errorMessage(err, active, verifying)
	slog.Info("sign-in did not complete", "reason", message, "err", err)
	return ui.ShowDialog(message, ui.DialogButton{Label: "Close"})
}

func errorMessage(err error, active tab, verifying bool) string {
	if errors.Is(err, password.ErrUnsupportedMFA) {
		return "Discordo supports authenticator codes. Sign in with the official Discord app or website if your account requires a different verification method."
	}
	var response *httputil.HTTPError
	if errors.As(err, &response) {
		var body struct {
			CaptchaKey json.RawMessage `json:"captcha_key"`
		}
		if json.Unmarshal(response.Body, &body) == nil && len(body.CaptchaKey) > 0 {
			if active == tabQR {
				return "Discord required a CAPTCHA to finish QR sign-in. Try the Password tab. If Discord requests a CAPTCHA there too, use the official Discord app or website."
			}
			return "Discord required a CAPTCHA. Complete sign-in in the official Discord app or website."
		}
		switch response.Status {
		case http.StatusTooManyRequests:
			return "Discord is limiting sign-in attempts. Wait a few minutes before trying again."
		case http.StatusBadRequest, http.StatusUnauthorized, http.StatusForbidden:
			if verifying {
				return "Discord didn't accept this code. Try the current code from your authenticator app, or go back and sign in again."
			}
			if active == tabPassword {
				return "Discord rejected the sign-in. Check your email or phone number and password, then try again."
			}
		}
	}
	if active == tabQR {
		return "QR sign-in couldn't finish. Switch tabs and try again, or use the Password tab."
	}
	return "Couldn't complete sign-in. Check your connection and try again."
}
