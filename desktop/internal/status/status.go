// Package status turns the state of the SberDisk session into the text the
// tray shows. It has no UI code, so it is tested without a window system.
package status

import (
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/sergio-zerg/sberdisk-bridge/pkg/sberdisk"
)

// Kind is the state of the session.
type Kind int

// Session states.
const (
	SignedOut Kind = iota // no saved session
	Checking              // a check is running
	SignedIn              // the last check worked
	Expired               // the service refused the saved session
	Offline               // the last check failed for another reason
)

// State is what the tray shows.
type State struct {
	Kind  Kind
	Quota sberdisk.Quota // set when Kind is SignedIn
	Err   error          // set when Kind is Offline
}

// FromCheck returns the state after a check of the saved session.
func FromCheck(q sberdisk.Quota, err error) State {
	switch {
	case err == nil:
		return State{Kind: SignedIn, Quota: q}
	case errors.Is(err, sberdisk.ErrUnauthorized):
		return State{Kind: Expired}
	default:
		return State{Kind: Offline, Err: err}
	}
}

// Line is the first, disabled line of the tray menu.
func (s State) Line() string {
	switch s.Kind {
	case SignedOut:
		return "СберДиск: вход не выполнен"
	case Checking:
		return "СберДиск: проверка…"
	case SignedIn:
		return "СберДиск: занято " + GB(s.Quota.Used) + " из " + GB(s.Quota.Total)
	case Expired:
		return "СберДиск: сессия истекла — войдите снова"
	case Offline:
		return "СберДиск: нет связи"
	default:
		return "СберДиск"
	}
}

// Tooltip is the tray icon tooltip.
func (s State) Tooltip() string {
	t := "SberDisk bridge (неофициально)"
	if s.Kind == Offline && s.Err != nil {
		return t + " — " + s.Err.Error()
	}

	return t + " — " + strings.TrimPrefix(s.Line(), "СберДиск: ")
}

// CanSignOut reports whether a saved session exists to sign out from.
func (s State) CanSignOut() bool { return s.Kind != SignedOut }

// GB formats bytes as gibibytes in Russian style: "1,3 ГБ", "2 133 ГБ".
// Below 10 GB one decimal is kept.
func GB(b int64) string {
	g := float64(b) / (1 << 30)
	if g < 10 {
		return strings.Replace(fmt.Sprintf("%.1f", g), ".", ",", 1) + " ГБ"
	}

	return groupThousands(int64(g+0.5)) + " ГБ"
}

// groupThousands writes n with a non-breaking space between thousands.
func groupThousands(n int64) string {
	s := strconv.FormatInt(n, 10)

	var b strings.Builder

	for i, r := range s {
		if i > 0 && (len(s)-i)%3 == 0 {
			b.WriteRune(' ')
		}

		b.WriteRune(r)
	}

	return b.String()
}
