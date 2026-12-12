package password

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/ayn2op/arikawa/v3/api"
	"github.com/ayn2op/tview"
	"github.com/ayn2op/tview/cmd"
	"github.com/gdamore/tcell/v3"
)

func TestModelUpdate(t *testing.T) {
	area := tview.Rectangle{Width: 30, Height: 5}
	// send delivers msg the way the application does: through the view, then Update.
	send := func(m *Model, msg tview.Msg) tview.Msg {
		if msg = m.View().Handle(msg, area); msg != nil {
			*m, _ = m.Update(msg)
		}
		return msg
	}
	key := func(k tcell.Key, str string) tview.KeyMsg { return tcell.NewEventKey(k, str, tcell.ModNone) }

	var m Model
	send(&m, key(tcell.KeyRune, "a"))
	send(&m, key(tcell.KeyEnter, ""))
	send(&m, key(tcell.KeyRune, "b"))
	t.Run("typing fills the focused input and Enter moves on", func(t *testing.T) {
		if m.login != "a" || m.password != "b" {
			t.Fatalf("values = %q, %q", m.login, m.password)
		}
	})
	t.Run("enter on the button submits", func(t *testing.T) {
		send(&m, key(tcell.KeyTab, ""))
		if got := send(&m, key(tcell.KeyEnter, "")); got != (submitMsg{}) {
			t.Fatalf("got %v", got)
		}
	})
}

func TestAuthenticatorSignIn(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/login":
			w.Write([]byte(`{"mfa":true,"totp":true,"ticket":"demo-ticket","login_instance_id":"demo-instance"}`))
		case "/totp":
			var sent map[string]string
			if err := json.NewDecoder(r.Body).Decode(&sent); err != nil {
				t.Errorf("decode verification request: %v", err)
			}
			if sent["ticket"] != "demo-ticket" || sent["login_instance_id"] != "demo-instance" {
				t.Error("verification did not use the active challenge")
			}
			if sent["code"] != "123456" {
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			w.Write([]byte(`{"token":"demo-session"}`))
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(server.Close)
	oldLogin, oldTOTP := api.EndpointLogin, api.EndpointTOTP
	api.EndpointLogin, api.EndpointTOTP = server.URL+"/login", server.URL+"/totp"
	t.Cleanup(func() { api.EndpointLogin, api.EndpointTOTP = oldLogin, oldTOTP })

	m := Model{login: "demo", password: "fake"}
	m, login := m.Update(submitMsg{})
	challenge := login.(cmd.Task)()
	m, _ = m.Update(challenge)
	if !m.AwaitingTOTP() || m.password != "" || m.Busy() {
		t.Fatal("login did not enter the authenticator step with an empty password field")
	}

	m, _ = m.Update(codeMsg{text: "111111", cursor: 6})
	m, verify := m.Update(submitMsg{})
	m, duplicate := m.Update(submitMsg{})
	if duplicate != nil || !m.Busy() || m.code != "" {
		t.Fatal("verification did not clear the code and block duplicate submission")
	}
	rejected := verify.(cmd.Task)()
	if _, ok := rejected.(error); !ok {
		t.Fatalf("wrong code produced %T, want error", rejected)
	}
	m, _ = m.Update(rejected)
	if !m.AwaitingTOTP() || m.Busy() {
		t.Fatal("a rejected code should allow retry on the same challenge")
	}

	m, _ = m.Update(codeMsg{text: "123456", cursor: 6})
	_, verify = m.Update(submitMsg{})
	if result := verify.(cmd.Task)(); result != TokenMsg("demo-session") {
		t.Fatalf("valid code produced %T, want signed-in session", result)
	}
	m, _ = m.Update(backMsg{})
	if m.AwaitingTOTP() || m.code != "" {
		t.Fatal("Back did not clear the challenge")
	}
}
