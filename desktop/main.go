// Command sberdisk-tray is an unofficial SberDisk tray app: it shows whether
// the session works and how much of the disk is used, and signs in inside its
// own window. The session cookie is kept in the system secret store.
//
// v0.1: status, sign-in (macOS), sign-out. Sync, mounting and encryption
// are not done yet.
package main

import (
	"context"
	"errors"
	"log"
	"sync"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
	"github.com/wailsapp/wails/v3/pkg/icons"

	"github.com/sergio-zerg/sberdisk-bridge/desktop/internal/session"
	"github.com/sergio-zerg/sberdisk-bridge/desktop/internal/status"
	"github.com/sergio-zerg/sberdisk-bridge/pkg/sberdisk"
)

const (
	webURL   = "https://files.sberdisk.ru/"
	apiHost  = "apigw.sberdisk.ru"
	cookieOf = "sberdisk.ru" // domain suffix of the cookies cleared on sign-out

	// checkEvery keeps the load gentle: one quota request per period.
	checkEvery = 10 * time.Minute
	// loginPoll is how often the login window's cookies are read (locally).
	loginPoll = 3 * time.Second
	// loginTimeout closes a sign-in nobody finished.
	loginTimeout = 15 * time.Minute
)

type tray struct {
	app   *application.App
	icon  *application.SystemTray
	store session.Store

	line, signIn, signOut *application.MenuItem
	menu                  *application.Menu

	mu       sync.Mutex
	state    status.State
	login    *application.WebviewWindow
	checkNow chan struct{}
}

func main() {
	app := application.New(application.Options{
		Name:        "SberDisk bridge",
		Description: "Unofficial SberDisk tray app",
		Mac:         application.MacOptions{ActivationPolicy: application.ActivationPolicyAccessory},
	})

	t := &tray{app: app, store: session.Keyring{}, checkNow: make(chan struct{}, 1)}
	t.build()

	go t.loop()

	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}

func (t *tray) build() {
	t.icon = t.app.SystemTray.New()
	t.icon.SetTemplateIcon(icons.SystrayMacTemplate)

	t.menu = t.app.NewMenu()
	t.line = t.menu.Add(status.State{}.Line()).SetEnabled(false)
	t.menu.AddSeparator()
	t.signIn = t.menu.Add("Войти…").OnClick(func(*application.Context) { t.openLogin() })
	t.menu.Add("Проверить сейчас").OnClick(func(*application.Context) { t.requestCheck() })
	t.menu.Add("Открыть СберДиск в браузере").OnClick(func(*application.Context) {
		if err := t.app.Browser.OpenURL(webURL); err != nil {
			log.Printf("open browser: %v", err)
		}
	})
	t.signOut = t.menu.Add("Выйти из аккаунта").OnClick(func(*application.Context) { t.doSignOut() })
	t.menu.AddSeparator()
	t.menu.Add("Неофициальное приложение, не связано со СберДиском").SetEnabled(false)
	t.menu.Add("Закрыть").OnClick(func(*application.Context) { t.app.Quit() })

	t.icon.SetMenu(t.menu)
	t.show(status.State{})
}

// loop checks the saved session at start, every checkEvery and on request.
func (t *tray) loop() {
	tick := time.NewTicker(checkEvery)
	defer tick.Stop()

	for {
		t.check()

		select {
		case <-tick.C:
		case <-t.checkNow:
		}
	}
}

func (t *tray) requestCheck() {
	select {
	case t.checkNow <- struct{}{}:
	default:
	}
}

// check asks the service for the quota with the saved session.
func (t *tray) check() {
	cookie, err := t.store.Load()
	if errors.Is(err, session.ErrNone) {
		t.show(status.State{Kind: status.SignedOut})

		return
	}

	if err != nil {
		t.show(status.State{Kind: status.Offline, Err: err})

		return
	}

	t.show(status.State{Kind: status.Checking})
	t.show(status.FromCheck(about(cookie)))
}

func about(cookie string) (sberdisk.Quota, error) {
	c, err := sberdisk.New(cookie)
	if err != nil {
		return sberdisk.Quota{}, err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	return c.About(ctx)
}

// show puts s into the menu and the tooltip.
func (t *tray) show(s status.State) {
	t.mu.Lock()
	t.state = s
	t.mu.Unlock()

	log.Printf("state: %s", s.Line())

	application.InvokeAsync(func() {
		t.line.SetLabel(s.Line())
		t.signIn.SetEnabled(s.Kind != status.SignedIn && s.Kind != status.Checking)
		t.signOut.SetEnabled(s.CanSignOut())
		t.icon.SetTooltip(s.Tooltip())
		t.menu.Update()
	})
}

// openLogin opens the SberDisk site in the app's own window; the owner signs
// in there. The app then takes the session cookie from the window.
func (t *tray) openLogin() {
	if !webviewSupported {
		t.show(status.State{Kind: status.Offline, Err: errors.New("вход в окне пока сделан только для macOS")})

		return
	}

	t.mu.Lock()
	defer t.mu.Unlock()

	if t.login != nil {
		t.login.Show().Focus()

		return
	}

	w := t.app.Window.NewWithOptions(application.WebviewWindowOptions{
		Title: "Вход в СберДиск — неофициальное приложение", Width: 1000, Height: 760, URL: webURL,
	})
	t.login = w

	ctx, cancel := context.WithTimeout(context.Background(), loginTimeout)

	w.OnWindowEvent(events.Common.WindowClosing, func(*application.WindowEvent) {
		cancel()

		t.mu.Lock()
		if t.login == w {
			t.login = nil
		}
		t.mu.Unlock()
	})

	w.Show().Focus()

	go t.waitForLogin(ctx, w)
}

// waitForLogin reads the window's cookies and checks a new set with one
// quota request; a working one is saved and the window closed.
func (t *tray) waitForLogin(ctx context.Context, w *application.WebviewWindow) {
	tried := ""

	for {
		select {
		case <-ctx.Done():
			return
		case <-time.After(loginPoll):
		}

		header := webviewCookies(apiHost)
		if header == "" || header == tried {
			continue
		}

		tried = header

		q, err := about(header)
		if err != nil {
			continue // not signed in yet
		}

		if err := t.store.Save(header); err != nil {
			t.show(status.State{Kind: status.Offline, Err: err})

			return
		}

		t.show(status.FromCheck(q, nil))
		application.InvokeAsync(w.Close)

		return
	}
}

// doSignOut forgets the saved session and the login window's cookies. The
// session itself is not ended on the service.
func (t *tray) doSignOut() {
	if err := t.store.Delete(); err != nil {
		t.show(status.State{Kind: status.Offline, Err: err})

		return
	}

	go func() {
		if webviewSupported {
			clearWebviewCookies(cookieOf)
		}

		t.show(status.State{Kind: status.SignedOut})
	}()
}
