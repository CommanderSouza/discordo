package login

import (
	"strings"
	"testing"

	"github.com/ayn2op/arikawa/v3/utils/httputil"
	"github.com/ayn2op/discordo/internal/ui"
	"github.com/ayn2op/tview/cmd"
)

func TestQRCaptchaDialog(t *testing.T) {
	response := &httputil.HTTPError{
		Status: 400,
		Body:   []byte(`{"captcha_key":["captcha-required"],"captcha_rqtoken":"private-diagnostic"}`),
	}
	dialog := showErrorDialog(response, tabQR, false).(cmd.Task)().(ui.DialogMsg)
	if !strings.Contains(dialog.Text, "CAPTCHA") || strings.Contains(dialog.Text, "private-diagnostic") {
		t.Fatalf("unexpected dialog text: %q", dialog.Text)
	}
	if len(dialog.Buttons) != 1 || dialog.Buttons[0].Label != "Close" {
		t.Fatal("login errors should only offer Close")
	}
}
