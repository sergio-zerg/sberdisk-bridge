// Package status turns the state of the SberDisk session into the text the
// tray shows. It has no UI code, so it is tested without a window system.
package status

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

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

// CopyLine is the menu line after a copy finished at at.
func CopyLine(at time.Time, files, bytes int64, err error) string {
	line := "Копирование " + at.Format("15:04") + ": " + Files(files) + ", " + Size(bytes)
	if err != nil {
		return line + " — ошибка: " + err.Error()
	}

	return line
}

// Files says how many files were uploaded, in Russian: "1 файл", "3 файла",
// "5 файлов".
func Files(n int64) string {
	word := "файлов"

	switch {
	case n%100 >= 11 && n%100 <= 14:
	case n%10 == 1:
		word = "файл"
	case n%10 >= 2 && n%10 <= 4:
		word = "файла"
	}

	return strconv.FormatInt(n, 10) + " " + word
}

// Size formats a byte count: "0 Б", "512 Б", "1,5 КБ", "3,2 МБ", "1,3 ГБ".
func Size(b int64) string {
	const k = 1024

	switch {
	case b < k:
		return strconv.FormatInt(b, 10) + " Б"
	case b < k*k:
		return decimal(float64(b)/k) + " КБ"
	case b < k*k*k:
		return decimal(float64(b)/(k*k)) + " МБ"
	default:
		return GB(b)
	}
}

func decimal(v float64) string { return strings.Replace(fmt.Sprintf("%.1f", v), ".", ",", 1) }
