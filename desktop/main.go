// Command sberdisk-tray is an unofficial SberDisk tray app: it shows whether
// the session works and how much of the disk is used, signs in inside its own
// window and copies a chosen folder to SberDisk. The session cookie is kept in
// the system secret store.
//
// v0.4: status, sign-in (macOS), sign-out, one-way copy of one folder, the
// disk as a folder (~/SberDisk, NFS mount), own icons, start at login, an
// unsigned macOS app bundle (scripts/bundle-macos.sh). Two-way sync and
// encryption are not done.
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

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"

	"github.com/sergio-zerg/sberdisk-bridge/desktop/internal/autostart"
	"github.com/sergio-zerg/sberdisk-bridge/desktop/internal/config"
	"github.com/sergio-zerg/sberdisk-bridge/desktop/internal/copier"
	"github.com/sergio-zerg/sberdisk-bridge/desktop/internal/drive"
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
	// copyEvery is the period of the automatic copy.
	copyEvery = 30 * time.Minute
	// loginPoll is how often the login window's cookies are read (locally).
	loginPoll = 3 * time.Second
	// loginTimeout closes a sign-in nobody finished.
	loginTimeout = 15 * time.Minute
)

type tray struct {
	app   *application.App
	icon  *application.SystemTray
	store session.Store

	menu                                   *application.Menu
	line, signIn, signOut                  *application.MenuItem
	folderLine, copyLine, copyNow, autoBox *application.MenuItem
	driveLine, mountItem, openDrive        *application.MenuItem
	loginBox                               *application.MenuItem

	cfgPath string

	mu       sync.Mutex
	state    status.State
	cfg      config.Config
	copying  bool
	disk     *drive.Drive // nil when not mounted
	mountErr string       // last mount error, shown until the next mount
	mounting bool
	login    *application.WebviewWindow
	checkNow chan struct{}
}

func main() {
	setupLog()

	app := application.New(application.Options{
		Name:        "SberDisk bridge",
		Description: "Unofficial SberDisk tray app",
		Icon:        appIcon,
		Mac:         application.MacOptions{ActivationPolicy: application.ActivationPolicyAccessory},
	})

	t := &tray{app: app, store: session.Keyring{}, checkNow: make(chan struct{}, 1)}

	var err error
	if t.cfgPath, err = config.Path(); err != nil {
		log.Fatal(err)
	}

	if t.cfg, err = config.Load(t.cfgPath); err != nil {
		log.Printf("settings: %v (starting with none)", err)
	}

	t.build()

	go t.loop()
	go t.autoCopyLoop()

	// SIGTERM or Ctrl-C: unmount (waiting for uploads) before exiting.
	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGTERM, os.Interrupt)

	go func() {
		<-sig
		t.quit()
	}()

	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}

func (t *tray) build() {
	t.icon = t.app.SystemTray.New()
	setTrayIcon(t.icon, false)

	m := t.app.NewMenu()
	t.menu = m
	t.line = m.Add(status.State{}.Line()).SetEnabled(false)
	m.AddSeparator()
	t.signIn = m.Add("Войти…").OnClick(func(*application.Context) { t.openLogin() })
	m.Add("Обновить").OnClick(func(*application.Context) { t.requestCheck() })
	m.Add("Открыть СберДиск в браузере").OnClick(func(*application.Context) {
		if err := t.app.Browser.OpenURL(webURL); err != nil {
			log.Printf("open browser: %v", err)
		}
	})
	t.signOut = m.Add("Выйти из аккаунта").OnClick(func(*application.Context) { t.doSignOut() })

	m.AddSeparator()
	t.driveLine = m.Add("").SetEnabled(false)
	t.mountItem = m.Add("Подключить диск как папку").OnClick(func(*application.Context) { go t.toggleMount() })
	t.openDrive = m.Add("Открыть папку СберДиска").OnClick(func(*application.Context) { t.openMounted() })

	m.AddSeparator()
	t.folderLine = m.Add("").SetEnabled(false)
	t.copyLine = m.Add("Копирование: ещё не было").SetEnabled(false)
	m.Add("Выбрать папку для копирования…").OnClick(func(*application.Context) { go t.chooseFolder() })
	t.copyNow = m.Add("Копировать сейчас").OnClick(func(*application.Context) { go t.runCopy() })
	t.autoBox = m.AddCheckbox("Копировать каждые 30 минут", t.cfg.AutoCopy).OnClick(func(c *application.Context) {
		t.setAuto(c.ClickedMenuItem().Checked())
	})

	m.AddSeparator()
	t.loginBox = m.AddCheckbox("Запускать при входе в систему", autostart.Enabled(homeDir())).
		OnClick(func(c *application.Context) { t.setAutostart(c.ClickedMenuItem().Checked()) })
	m.Add("Неофициальное приложение, не связано со СберДиском").SetEnabled(false)
	m.Add("Закрыть").OnClick(func(*application.Context) { go t.quit() })

	t.icon.SetMenu(m)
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
	t.refresh()
}

// showCopy sets the copy status line.
func (t *tray) showCopy(line string) {
	log.Printf("%s", line)

	application.InvokeAsync(func() { t.copyLine.SetLabel(line) })
	t.refresh()
}

// refresh updates the menu from the current state and settings.
func (t *tray) refresh() {
	t.mu.Lock()
	s, cfg, copying := t.state, t.cfg, t.copying
	mounted, mounting, mountErr := t.disk != nil, t.mounting, t.mountErr
	t.mu.Unlock()

	application.InvokeAsync(func() {
		t.line.SetLabel(s.Line())
		t.signIn.SetEnabled(s.Kind != status.SignedIn && s.Kind != status.Checking)
		t.signOut.SetEnabled(s.CanSignOut())
		t.icon.SetTooltip(s.Tooltip())

		if cfg.CopyFrom == "" {
			t.folderLine.SetLabel("Папка для копирования не выбрана")
		} else {
			t.folderLine.SetLabel(cfg.CopyFrom + " → СберДиск " + cfg.CopyTo)
		}

		t.copyNow.SetEnabled(cfg.CopyFrom != "" && s.Kind == status.SignedIn && !copying)
		t.autoBox.SetChecked(cfg.AutoCopy)

		if mountErr != "" && !mounted && !mounting {
			t.driveLine.SetLabel(mountErr)
		} else {
			t.driveLine.SetLabel(driveLine(mounted, mounting))
		}
		t.mountItem.SetLabel(map[bool]string{true: "Отключить диск", false: "Подключить диск как папку"}[mounted])

		setTrayIcon(t.icon, mounted)
		t.mountItem.SetEnabled(drive.Supported && !mounting && (mounted || s.Kind == status.SignedIn))
		t.openDrive.SetEnabled(mounted)
		t.menu.Update()
	})
}

// chooseFolder asks for the local folder to copy.
func (t *tray) chooseFolder() {
	log.Printf("menu: choose folder")
	dir, err := t.app.Dialog.OpenFile().
		SetTitle("Папка, которую копировать в СберДиск").
		CanChooseDirectories(true).CanChooseFiles(false).CanCreateDirectories(false).
		PromptForSingleSelection()
	if err != nil || dir == "" {
		log.Printf("choose folder: none chosen (%v)", err)

		return
	}

	log.Printf("choose folder: %s", dir)

	t.mu.Lock()
	t.cfg.CopyFrom = dir
	t.cfg.CopyTo = config.DefaultCopyTo(dir)
	cfg := t.cfg
	t.mu.Unlock()

	t.saveConfig(cfg)
	t.refresh()

	// The owner expects the chosen folder to go up at once (28.11.2026).
	t.runCopy()
}

func (t *tray) setAuto(on bool) {
	t.mu.Lock()
	t.cfg.AutoCopy = on
	cfg := t.cfg
	t.mu.Unlock()

	t.saveConfig(cfg)
	t.refresh()
}

func (t *tray) saveConfig(cfg config.Config) {
	if err := config.Save(t.cfgPath, cfg); err != nil {
		t.showCopy("Настройки не сохранены: " + err.Error())
	}
}

// autoCopyLoop copies every copyEvery while automatic copying is on.
func (t *tray) autoCopyLoop() {
	tick := time.NewTicker(copyEvery)
	defer tick.Stop()

	for range tick.C {
		t.mu.Lock()
		on := t.cfg.AutoCopy && t.cfg.CopyFrom != "" && t.state.Kind == status.SignedIn
		t.mu.Unlock()

		if on {
			t.runCopy()
		}
	}
}

// runCopy copies the chosen folder once; a copy already running is not
// started again.
func (t *tray) runCopy() {
	t.mu.Lock()
	if t.copying || t.cfg.CopyFrom == "" {
		t.mu.Unlock()

		return
	}

	t.copying = true
	from, to := t.cfg.CopyFrom, t.cfg.CopyTo
	t.mu.Unlock()

	defer func() {
		t.mu.Lock()
		t.copying = false
		t.mu.Unlock()
		t.refresh()
	}()

	cookie, err := t.store.Load()
	if err != nil {
		t.showCopy("Копирование: нет сессии — войдите")

		return
	}

	t.showCopy("Копирование: идёт…")

	res, err := copier.Copy(context.Background(), cookie, from, to, copier.Options{})
	if errors.Is(err, sberdisk.ErrUnauthorized) {
		t.show(status.State{Kind: status.Expired})
	}

	t.showCopy(status.CopyLine(time.Now(), res.Files, res.Bytes, err))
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

// mountDir is where the disk is mounted: ~/SberDisk.
func mountDir() string {
	return filepath.Join(homeDir(), "SberDisk")
}

// toggleMount mounts the disk as a folder, or unmounts it.
func (t *tray) toggleMount() {
	log.Printf("menu: mount/unmount")

	t.mu.Lock()
	if t.mounting {
		t.mu.Unlock()
		log.Printf("mount: already in progress")

		return
	}

	t.mounting = true
	d := t.disk
	t.mu.Unlock()

	defer func() {
		t.mu.Lock()
		t.mounting = false
		t.mu.Unlock()
		t.refresh()
	}()

	t.refresh()

	if d != nil {
		// Forget the drive first, so watchEject takes the unmount for ours.
		t.mu.Lock()
		t.disk = nil
		t.mu.Unlock()

		if err := d.Unmount(); err != nil {
			t.mu.Lock()
			t.disk = d
			t.mu.Unlock()
			t.showMountError(err)

			return
		}

		log.Printf("disk unmounted from %s", d.Dir)

		return
	}

	cookie, err := t.store.Load()
	if err != nil {
		t.showCopy("Диск как папка: нет сессии — войдите")

		return
	}

	f, err := rcfs.SberDisk(context.Background(), cookie, "/", rcfs.Options{})
	if err != nil {
		t.showCopy("Диск как папка: " + err.Error())

		return
	}

	d, err = drive.Mount(f, mountDir())
	if err != nil {
		log.Printf("mount: %v", err)
		t.showMountError(err)

		return
	}

	t.mu.Lock()
	t.disk = d
	t.mountErr = ""
	t.mu.Unlock()
	log.Printf("disk mounted at %s", d.Dir)

	go t.watchEject(d)

	t.openMounted()
}

// openMounted shows the mounted disk in Finder (or the file manager).
func (t *tray) openMounted() {
	t.mu.Lock()
	d := t.disk
	t.mu.Unlock()

	if d == nil {
		return
	}

	opener := "xdg-open"
	switch runtime.GOOS {
	case "darwin":
		opener = "open"
	case "windows":
		opener = "explorer"
	}

	if err := exec.CommandContext(context.Background(), opener, d.Dir).Start(); err != nil { //nolint:gosec // fixed program, our own folder
		log.Printf("open folder: %v", err)
	}
}

// quit unmounts the disk, if mounted, and quits.
func (t *tray) quit() {
	t.mu.Lock()
	d := t.disk
	t.disk = nil
	t.mu.Unlock()

	if d != nil {
		if err := d.Unmount(); err != nil {
			log.Printf("unmount on quit: %v; unmounting anyway, the rest uploads at the next mount", err)

			if err := d.ForceUnmount(); err != nil {
				log.Printf("force unmount: %v", err)
			}
		}
	}

	t.app.Quit()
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
		t.showCopy(err.Error())
	}

	application.InvokeAsync(func() {
		t.loginBox.SetChecked(autostart.Enabled(homeDir()))
		t.menu.Update()
	})
}

// driveLine is the menu line about the disk as a folder.
func driveLine(mounted, mounting bool) string {
	switch {
	case !drive.Supported:
		return "Диск как папка: в этой сборке нет"
	case mounting:
		return "Диск как папка: подключение…"
	case mounted:
		return "Диск как папка: " + mountDir()
	default:
		return "Диск как папка: не подключён"
	}
}

// showMountError keeps a mount error in the disk line of the menu, where it
// is seen next to the item that was clicked, until the next mount.
func (t *tray) showMountError(err error) {
	t.mu.Lock()
	t.mountErr = err.Error()
	t.mu.Unlock()
}

// watchEject notices a mount ended outside the app (ejected in Finder) and
// shows the disk as not mounted.
func (t *tray) watchEject(d *drive.Drive) {
	err := <-d.Done()

	t.mu.Lock()
	ours := t.disk == d
	if ours {
		t.disk = nil
	}
	t.mu.Unlock()

	if !ours {
		return // unmounted from the menu
	}

	log.Printf("disk at %s unmounted outside the app (%v)", d.Dir, err)

	if err := d.ForceUnmount(); err != nil {
		log.Printf("clean up after eject: %v", err)
	}

	t.refresh()
}
