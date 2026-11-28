// Command sberdisk-tray is an unofficial SberDisk tray app. It signs in in its
// own window, keeps the session in the system secret store and shows the
// whole disk as the folder ~/SberDisk.
//
// The menu is kept small on purpose (owner, 28.11.2026: "всё просто и
// интуитивно понятно"): sign in, open the disk, eject it, refresh, start at
// login, sign out, quit. The disk opened once is opened again at the next
// start.
package main

import (
	"context"
	"errors"
	"log"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"runtime"
	"sync"
	"syscall"
	"time"

	rconfig "github.com/rclone/rclone/fs/config"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"

	"github.com/sergio-zerg/sberdisk-bridge/desktop/internal/autostart"
	"github.com/sergio-zerg/sberdisk-bridge/desktop/internal/config"
	"github.com/sergio-zerg/sberdisk-bridge/desktop/internal/drive"
	"github.com/sergio-zerg/sberdisk-bridge/desktop/internal/menu"
	"github.com/sergio-zerg/sberdisk-bridge/desktop/internal/rcfs"
	"github.com/sergio-zerg/sberdisk-bridge/desktop/internal/status"
	"github.com/sergio-zerg/sberdisk-bridge/internal/session"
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

	menu                       *application.Menu
	line, errLine              *application.MenuItem
	signIn, openDisk, eject    *application.MenuItem
	signOut, loginBox, refresh *application.MenuItem

	cfgPath string

	mu       sync.Mutex
	state    status.State
	cfg      config.Config
	disk     *drive.Drive // nil when not mounted
	mounting bool
	ejecting bool   // Unmount in progress (it waits for uploads)
	errText  string // last disk error, shown until the next success
	login    *application.WebviewWindow
	checkNow chan struct{}
}

func main() {
	setupLog()

	t := &tray{store: session.Keyring{}, checkNow: make(chan struct{}, 1)}

	t.app = application.New(application.Options{
		Name:        "SberDisk Bridge",
		Description: "Unofficial SberDisk tray app",
		Icon:        appIcon,
		Mac:         application.MacOptions{ActivationPolicy: application.ActivationPolicyAccessory},
		// Wails' own handler exits at once; ours ejects the disk first (a
		// killed app left a dead mount that hung Finder, 28.11.2026).
		DisableDefaultSignalHandler: true,
		OnShutdown:                  t.ejectOnExit,
	})

	var err error
	if t.cfgPath, err = config.Path(); err != nil {
		log.Fatal(err)
	}

	// The write cache holds files until they are uploaded. In ~/Library/Caches
	// (rclone's default) cleaners delete it while the disk is mounted: Mole
	// removed it four times on 28.11.2026, with files in it.
	if runtime.GOOS == "darwin" {
		if err := rconfig.SetCacheDir(filepath.Join(filepath.Dir(t.cfgPath), "cache")); err != nil {
			log.Printf("cache folder: %v", err)
		}
	}

	if t.cfg, err = config.Load(t.cfgPath); err != nil {
		log.Printf("settings: %v (starting with none)", err)
	}

	t.build()

	go t.loop()

	// SIGTERM or Ctrl-C: eject the disk (waiting for uploads) before exiting.
	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGTERM, os.Interrupt)

	go func() {
		<-sig
		t.quit()
	}()

	if err := t.app.Run(); err != nil {
		log.Fatal(err)
	}
}

func (t *tray) build() {
	t.icon = t.app.SystemTray.New()
	setTrayIcon(t.icon, false)

	m := t.app.NewMenu()
	t.menu = m
	t.line = m.Add(status.State{}.Line()).SetEnabled(false)
	t.errLine = m.Add("").SetEnabled(false).SetHidden(true)
	m.AddSeparator()
	t.signIn = m.Add(menu.SignIn).OnClick(func(*application.Context) { t.openLogin() })
	t.openDisk = m.Add(menu.Open).OnClick(func(*application.Context) { go t.open() })
	t.eject = m.Add(menu.Eject).OnClick(func(*application.Context) { go t.unmount(true) })
	m.AddSeparator()
	m.Add(menu.Website).OnClick(func(*application.Context) {
		if err := t.app.Browser.OpenURL(webURL); err != nil {
			log.Printf("open browser: %v", err)
		}
	})
	t.refresh = m.Add(menu.Refresh).OnClick(func(*application.Context) { t.requestCheck() })
	t.loginBox = m.AddCheckbox(menu.Autostart, autostart.Enabled(homeDir())).
		OnClick(func(c *application.Context) { t.setAutostart(c.ClickedMenuItem().Checked()) })
	m.AddSeparator()
	t.signOut = m.Add(menu.SignOut).OnClick(func(*application.Context) { go t.doSignOut() })
	m.Add(menu.Quit).OnClick(func(*application.Context) { go t.quit() })

	t.icon.SetMenu(m)
	t.show(status.State{})
}

// loop checks the saved session at start, every checkEvery and on request.
// After the first good check the disk is opened again if it was open last
// time.
func (t *tray) loop() {
	tick := time.NewTicker(checkEvery)
	defer tick.Stop()

	first := true

	for {
		t.check()

		t.mu.Lock()
		reopen := first && t.cfg.Mounted && t.state.Kind == status.SignedIn && t.disk == nil
		t.mu.Unlock()

		if first {
			first = false
		}

		if reopen {
			go t.mount(false)
		}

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
	t.redraw()
}

// setError shows a disk error under the status line until the next success;
// an empty text clears it.
func (t *tray) setError(text string) {
	if text != "" {
		log.Printf("disk: %s", text)
	}

	t.mu.Lock()
	t.errText = text
	t.mu.Unlock()
	t.redraw()
}

// redraw updates the menu, the tooltip and the icon from the current state.
func (t *tray) redraw() {
	t.mu.Lock()
	in := menu.Input{State: t.state, Mounted: t.disk != nil, Mounting: t.mounting, Ejecting: t.ejecting, Err: t.errText}
	if t.disk != nil {
		in.Pending, in.Failed = t.disk.Pending(), t.disk.Failed()
	}
	t.mu.Unlock()

	v := menu.Build(in)

	application.InvokeAsync(func() {
		t.line.SetLabel(v.Status)
		t.errLine.SetLabel(v.Info).SetHidden(v.InfoHidden)
		t.icon.SetTooltip(in.State.Tooltip())
		setTrayIcon(t.icon, v.Mounted)
		t.signIn.SetHidden(v.SignInHidden)
		t.openDisk.SetLabel(v.OpenLabel).SetHidden(v.OpenHidden).SetEnabled(v.OpenEnabled)
		ejectLabel := menu.Eject
		if v.Ejecting {
			ejectLabel = menu.Ejecting
		}

		t.eject.SetLabel(ejectLabel).SetHidden(v.EjectHidden).SetEnabled(!v.Ejecting)
		t.signOut.SetHidden(v.SignOutHide).SetEnabled(!v.Ejecting)
		t.loginBox.SetChecked(autostart.Enabled(homeDir()))
		t.menu.Update()
	})
}

// watchUploads redraws the upload line while the disk is mounted, so the
// menu says when everything is on SberDisk.
func (t *tray) watchUploads(d *drive.Drive) {
	tick := time.NewTicker(2 * time.Second)
	defer tick.Stop()

	last := -1

	for range tick.C {
		t.mu.Lock()
		ours := t.disk == d
		t.mu.Unlock()

		if !ours {
			return
		}

		if now := d.Pending()*1000 + d.Failed(); now != last {
			last = now
			t.redraw()
		}
	}
}

// open mounts the disk if needed and shows it in Finder.
func (t *tray) open() {
	if t.mount(true) {
		t.showInFinder()
	}
}

// mount mounts the disk as ~/SberDisk; remember records the choice for the
// next start. It reports whether the disk is mounted afterwards.
func (t *tray) mount(remember bool) bool {
	t.mu.Lock()
	if t.disk != nil {
		t.mu.Unlock()

		return true
	}

	if t.mounting || t.ejecting {
		t.mu.Unlock()

		return false
	}

	t.mounting = true
	t.mu.Unlock()
	t.redraw()

	d, err := t.doMount()

	t.mu.Lock()
	t.mounting = false
	if err == nil {
		t.disk = d
		if remember {
			t.cfg.Mounted = true
		}
	}
	cfg := t.cfg
	t.mu.Unlock()

	if err != nil {
		t.setError(err.Error())

		return false
	}

	log.Printf("disk mounted at %s", d.Dir)
	t.saveConfig(cfg)
	t.setError("")

	go t.watchEject(d)
	go t.watchUploads(d)

	return true
}

func (t *tray) doMount() (*drive.Drive, error) {
	cookie, err := t.store.Load()
	if err != nil {
		return nil, errors.New("нет сессии — войдите")
	}

	f, err := rcfs.SberDisk(context.Background(), cookie, "/", rcfs.Options{})
	if err != nil {
		return nil, err
	}

	return drive.Mount(f, mountDir())
}

// unmount ejects the disk; forget records that it should not be opened at the
// next start. It reports whether the disk is not mounted afterwards.
//
// While it waits for uploads the disk stays shown as open, with "Отключаю…"
// and open/eject/sign out disabled: before, the menu went on offering
// "Открыть" over a disk still mounted (28.11.2026).
func (t *tray) unmount(forget bool) bool {
	t.mu.Lock()
	if t.ejecting {
		t.mu.Unlock()

		return false
	}

	d := t.disk
	wasMounted := t.cfg.Mounted
	if forget {
		t.cfg.Mounted = false
	}
	cfg := t.cfg
	t.ejecting = d != nil
	t.mu.Unlock()

	t.saveConfig(cfg)
	t.redraw()

	if d == nil {
		return true
	}

	err := d.Unmount()

	t.mu.Lock()
	t.ejecting = false
	if err == nil && t.disk == d {
		t.disk = nil
	}
	if err != nil {
		t.cfg.Mounted = wasMounted // still mounted: open it again at the next start
	}
	cfg = t.cfg
	t.mu.Unlock()

	if err != nil {
		t.saveConfig(cfg)
		t.setError(err.Error())

		return false
	}

	log.Printf("disk unmounted from %s", d.Dir)
	t.setError("")

	return true
}

// watchEject notices the disk ejected outside the app (in Finder) and shows
// it as not mounted; it is not opened again at the next start.
func (t *tray) watchEject(d *drive.Drive) {
	err := <-d.Done()

	t.mu.Lock()
	ours := t.disk == d && !t.ejecting // ejecting: the menu's own unmount
	if ours {
		t.disk = nil
		t.cfg.Mounted = false
	}
	cfg := t.cfg
	t.mu.Unlock()

	if !ours {
		return // ejected from the menu
	}

	log.Printf("disk at %s ejected outside the app (%v)", d.Dir, err)

	if err := d.ForceUnmount(); err != nil {
		log.Printf("clean up after eject: %v", err)
	}

	t.saveConfig(cfg)
	t.redraw()
}

// showInFinder opens the mounted disk in Finder (or the file manager).
func (t *tray) showInFinder() {
	opener := "xdg-open"

	switch runtime.GOOS {
	case "darwin":
		opener = "open"
	case "windows":
		opener = "explorer"
	}

	//nolint:gosec // fixed program, our own folder
	if err := exec.CommandContext(context.Background(), opener, mountDir()).Start(); err != nil {
		log.Printf("open folder: %v", err)
	}
}

func (t *tray) saveConfig(cfg config.Config) {
	if err := config.Save(t.cfgPath, cfg); err != nil {
		log.Printf("settings not saved: %v", err)
	}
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

// doSignOut ejects the disk, forgets the saved session and the login
// window's cookies. The session itself is not ended on the service.
func (t *tray) doSignOut() {
	if !t.unmount(true) {
		return
	}

	if err := t.store.Delete(); err != nil {
		t.show(status.State{Kind: status.Offline, Err: err})

		return
	}

	if webviewSupported {
		clearWebviewCookies(cookieOf)
	}

	t.show(status.State{Kind: status.SignedOut})
}

// quit ejects the disk, if mounted, and quits. The disk is opened again at
// the next start.
func (t *tray) quit() {
	t.ejectOnExit()
	t.app.Quit()
}

// ejectOnExit ejects the disk before the app ends, waiting for uploads; it
// runs from quit and from Wails' shutdown, whichever comes first.
// quitBusyWait is how many seconds quitting waits for a busy disk.
const quitBusyWait = 15

func (t *tray) ejectOnExit() {
	t.mu.Lock()
	d := t.disk
	t.disk = nil
	t.mu.Unlock()

	if d == nil {
		return
	}

	// Busy (a copy onto the disk): wait a little for it, then eject anyway.
	err := d.Unmount()
	for i := 0; err != nil && errors.Is(err, drive.ErrBusy) && i < quitBusyWait; i++ {
		time.Sleep(time.Second)
		err = d.Unmount()
	}

	if err != nil {
		log.Printf("eject on quit: %v; ejecting anyway, the rest uploads at the next start", err)

		if err := d.ForceUnmount(); err != nil {
			log.Printf("force eject: %v", err)
		}
	}

	log.Printf("disk ejected on quit")
}

// mountDir is where the disk is mounted: ~/SberDisk.
func mountDir() string {
	return filepath.Join(homeDir(), "SberDisk")
}

func homeDir() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}

	return home
}

// setAutostart turns starting at login on or off for this executable.
func (t *tray) setAutostart(on bool) {
	var err error

	if on {
		var exe string

		if exe, err = os.Executable(); err == nil {
			if resolved, e := filepath.EvalSymlinks(exe); e == nil {
				exe = resolved
			}

			err = autostart.Enable(homeDir(), exe)
		}
	} else {
		err = autostart.Disable(homeDir())
	}

	if err != nil {
		t.setError(err.Error())

		return
	}

	t.redraw()
}
