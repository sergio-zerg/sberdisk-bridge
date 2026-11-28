// Package menu decides what the tray menu shows for a given state: which
// items are visible and what they say. It has no UI code, so every state is
// tested without a window system.
package menu

import (
	"strconv"

	"github.com/sergio-zerg/sberdisk-bridge/desktop/internal/status"
)

// Labels of the menu items that do not change.
const (
	SignIn    = "Войти в СберДиск…"
	Open      = "Открыть СберДиск"
	Opening   = "Подключаю СберДиск…"
	Eject     = "Отключить СберДиск"
	Ejecting  = "Отключаю СберДиск…"
	Website   = "Открыть сайт СберДиска"
	Refresh   = "Обновить"
	Autostart = "Запускать при входе в систему"
	SignOut   = "Выйти из аккаунта"
	Quit      = "Закрыть SberDisk Bridge"
)

// Input is the state the menu is drawn from.
type Input struct {
	State    status.State
	Mounted  bool
	Mounting bool
	Ejecting bool   // the disk is being ejected (waits for uploads)
	Pending  int    // files written to the disk and not uploaded yet
	Failed   int    // files whose upload failed
	Err      string // last disk error (mount, eject, settings)
}

// View is what the menu shows.
type View struct {
	Status string // first line, not clickable

	Info       string // second line, not clickable: uploads or an error
	InfoHidden bool

	SignInHidden bool
	OpenLabel    string
	OpenHidden   bool
	OpenEnabled  bool
	EjectHidden  bool
	Ejecting     bool // eject in progress: eject, open and sign out are disabled
	SignOutHide  bool
	Mounted      bool // bright icon when true, grey otherwise
}

// Build returns the view for in.
func Build(in Input) View {
	signedIn := in.State.Kind == status.SignedIn

	v := View{
		Status:       in.State.Line(),
		SignInHidden: signedIn || in.State.Kind == status.Checking,
		OpenLabel:    Open,
		OpenHidden:   !signedIn && !in.Mounted,
		OpenEnabled:  !in.Mounting,
		EjectHidden:  !in.Mounted,
		SignOutHide:  !in.State.CanSignOut(),
		Mounted:      in.Mounted,
	}

	if in.Mounting {
		v.OpenLabel = Opening
	}

	if in.Ejecting && in.Mounted {
		v.Ejecting = true
		v.OpenEnabled = false
	}

	v.Info = info(in)
	v.InfoHidden = v.Info == ""

	return v
}

// info is the second line: an error first, then the uploads of a mounted
// disk.
func info(in Input) string {
	switch {
	case in.Err != "":
		return in.Err
	case !in.Mounted:
		return ""
	case in.Ejecting && in.Pending > 0:
		return "Отключу, когда загружу: " + files(in.Pending) + "…"
	case in.Ejecting:
		return "" // the eject item says it
	case in.Failed > 0:
		return "Не загрузилось: " + files(in.Failed) + " — подробности в журнале"
	case in.Pending > 0:
		return "Загружаю на СберДиск: " + files(in.Pending) + "…"
	default:
		return "Все файлы на СберДиске ✓"
	}
}

// files says "1 файл", "3 файла", "5 файлов".
func files(n int) string {
	word := "файлов"

	switch {
	case n%100 >= 11 && n%100 <= 14:
	case n%10 == 1:
		word = "файл"
	case n%10 >= 2 && n%10 <= 4:
		word = "файла"
	}

	return strconv.Itoa(n) + " " + word
}
