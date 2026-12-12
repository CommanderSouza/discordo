// Package desktop connects the terminal UI to a persistent desktop session.
package desktop

import "sync/atomic"

const AppID = "local.discordo.Chat"

type Event int

const (
	Attached Event = iota
	Detached
	Quit
)

type Session struct {
	events chan Event
	done   chan struct{}
	update chan struct{}
	unread atomic.Int64
}

func (s *Session) Wait() (Event, bool) {
	select {
	case event := <-s.events:
		return event, true
	case <-s.done:
		return 0, false
	}
}

func (s *Session) Close() { close(s.done) }

func (s *Session) SetUnread(count int) {
	if s.unread.Swap(int64(count)) != int64(count) {
		select {
		case s.update <- struct{}{}:
		default:
		}
	}
}

func (s *Session) send(event Event) {
	select {
	case s.events <- event:
	case <-s.done:
	}
}
