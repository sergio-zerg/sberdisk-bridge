// Package drive mounts SberDisk as a folder with rclone's VFS. On macOS and
// Linux it uses rclone's nfsmount: an NFS server on localhost mounted by the
// system, with no FUSE or kernel extension (checked on macOS 27, where
// macFUSE 4 was installed but its kernel extension not loaded). The cmount
// build tag switches to FUSE (macFUSE, WinFsp on Windows); a build with
// neither returns ErrUnsupported.
package drive

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	_ "github.com/rclone/rclone/backend/local" // the VFS write cache is a local rclone fs: without it every write is refused
	"github.com/rclone/rclone/cmd/mountlib"
	"github.com/rclone/rclone/fs"
	"github.com/rclone/rclone/fs/rc"
	"github.com/rclone/rclone/vfs/vfscommon"
)

// ErrUnsupported means this build cannot mount.
var ErrUnsupported = errors.New("диск как папка: в этой сборке нет (на Windows — собирать с -tags cmount и WinFsp)")

// Drive is a mounted SberDisk.
type Drive struct {
	mnt *mountlib.MountPoint
	Dir string
}

// Mount mounts f at dir, creating dir when missing. Files are written to a
// local cache first and uploaded a few seconds after they are closed: the
// service needs whole files of known size. Files left in the cache (say,
// after a crash) are uploaded at the next mount (checked live). Reads stream from the service; a seek re-reads from the
// start of the file, because the service serves no ranges.
func Mount(f fs.Fs, dir string) (*Drive, error) {
	if !Supported {
		return nil, ErrUnsupported
	}

	_, mountFn := mountlib.ResolveMountMethod(mountMethod)
	if mountFn == nil {
		return nil, ErrUnsupported
	}

	clearStale(dir)

	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, fmt.Errorf("диск как папка: %w", err)
	}

	// Files put into the folder while the disk was not mounted are on this
	// computer only, and a mount would hide them (seen 28.11.2026).
	if names := localFiles(dir); len(names) > 0 {
		return nil, fmt.Errorf("диск как папка: в %s лежат файлы только на этом компьютере (%s) — "+
			"перенесите их оттуда, иначе подключение их скроет", dir, strings.Join(names, ", "))
	}

	mo := mountlib.Opt
	mo.VolumeName = "SberDisk"
	mo.NoAppleDouble = true // no ._ files on the disk
	mo.NoAppleXattr = true
	mo.AttrTimeout = fs.Duration(time.Second)

	vo := vfscommon.Opt
	vo.CacheMode = vfscommon.CacheModeWrites
	vo.DirCacheTime = fs.Duration(time.Minute) // gentle: one listing per folder per minute

	mnt := mountlib.NewMountPoint(mountFn, dir, f, &mo, &vo)
	_, err := mnt.Mount()
	if err != nil && strings.Contains(err.Error(), "Resource busy") && len(localFiles(dir)) == 0 {
		// The empty folder itself was held (Finder had it open after a
		// failed eject, 28.11.2026); a new folder in its place mounts.
		fs.Logf(nil, "mount at %s: %v; trying again on a new folder", dir, err)
		removeEmpty(dir)

		if err = os.MkdirAll(dir, 0o700); err == nil {
			mnt = mountlib.NewMountPoint(mountFn, dir, f, &mo, &vo)
			_, err = mnt.Mount()
		}
	}

	if err != nil {
		return nil, fmt.Errorf("диск как папка: %w", err)
	}

	return &Drive{mnt: mnt, Dir: dir}, nil
}

// Done is closed or receives a value when the mount ends without Unmount:
// ejected in Finder, or the server stopped.
func (d *Drive) Done() <-chan error { return d.mnt.ErrChan }

// Pending is the number of files written to the drive and not yet uploaded.
func (d *Drive) Pending() int {
	if d.mnt.VFS == nil {
		return 0
	}

	cache, _ := d.mnt.VFS.Stats()["diskCache"].(rc.Params)

	inProgress, _ := cache["uploadsInProgress"].(int)
	queued, _ := cache["uploadsQueued"].(int)

	return inProgress + queued
}

// Failed is the number of files whose upload failed (the VFS retries them).
func (d *Drive) Failed() int {
	if d.mnt.VFS == nil {
		return 0
	}

	cache, _ := d.mnt.VFS.Stats()["diskCache"].(rc.Params)
	n, _ := cache["erroredFiles"].(int)

	return n
}

// WaitUploads waits until files written to the drive are uploaded, or until
// timeout. It reports whether all were uploaded.
func (d *Drive) WaitUploads(timeout time.Duration) bool {
	deadline := time.Now().Add(timeout)

	// A short pause first: the VFS queues a closed file for upload after a
	// few seconds (write-back delay).
	time.Sleep(time.Second)

	for {
		if d.Pending() == 0 {
			return true
		}

		if time.Now().After(deadline) {
			return false
		}

		time.Sleep(time.Second)
	}
}

// Unmount waits up to uploadWait for pending uploads, then unmounts. The VFS
// shutdown would drop uploads still queued, so unmounting with files left
// is refused; the files stay in the local cache and are uploaded at the next
// mount.
func (d *Drive) Unmount() error {
	if !d.WaitUploads(uploadWait) {
		return fmt.Errorf("отключить диск: %d файл(ов) ещё не загружено, попробуйте позже", d.Pending())
	}

	if err := d.unmount(false); err != nil {
		return err
	}

	// An empty ~/SberDisk left behind took a dropped folder that then never
	// uploaded (seen 28.11.2026).
	removeEmpty(d.Dir)

	return nil
}

// ForceUnmount unmounts without waiting for uploads; files not uploaded stay
// in the local cache and are uploaded at the next mount.
func (d *Drive) ForceUnmount() error {
	if err := d.unmount(true); err != nil {
		return err
	}

	removeEmpty(d.Dir)

	return nil
}

// ErrBusy means the disk is in use and was not ejected.
var ErrBusy = errors.New("СберДиск занят: идёт копирование или открыт файл. Дождитесь конца и нажмите «Отключить» ещё раз")

// unmount unmounts and checks the result itself: diskutil may report a
// failure for an unmount that happened (seen 28.11.2026: the menu said the
// eject failed while the disk was gone).
// force unmounts a busy disk too (on quit, after waiting).
func (d *Drive) unmount(force bool) error {
	// Never run the unmount command on a folder with nothing mounted: given
	// a plain folder, "diskutil umount force" goes for the volume holding
	// it — the Mac's own Data volume (tried, and refused, 28.11.2026).
	if !isMounted(d.Dir) {
		fs.Logf(nil, "%s is not mounted any more; stopping the VFS only", d.Dir)
		d.shutdownVFS()

		return nil
	}

	if err := osUnmount(d.Dir, force); !errors.Is(err, errNoOwnUnmount) {
		if err != nil && isMounted(d.Dir) {
			fs.Errorf(nil, "unmount %s: %v", d.Dir, err)

			return ErrBusy
		}

		// Unmounted. rclone's unmount would now run diskutil on the plain
		// folder, so only the VFS is stopped; its NFS server has seen the
		// unmount and stays idle until the app quits.
		d.shutdownVFS()

		return nil
	}

	err := d.mnt.Unmount()
	if err == nil {
		return nil
	}

	if !isMounted(d.Dir) {
		fs.Logf(nil, "unmount reported %v, but %s is no longer mounted", err, d.Dir)

		return nil
	}

	fs.Errorf(nil, "unmount %s: %v", d.Dir, err)

	return ErrBusy
}

// errNoOwnUnmount means osUnmount is not used on this system.
var errNoOwnUnmount = errors.New("no own unmount here")

func (d *Drive) shutdownVFS() {
	if d.mnt.VFS != nil {
		d.mnt.VFS.Shutdown()
	}
}

// uploadWait bounds how long Unmount waits for uploads.
var uploadWait = 2 * time.Minute

// clearStale removes a dead mount left at dir by an app that was killed: on
// macOS such a folder cannot be read, and a new mount over it would fail.
func clearStale(dir string) {
	if runtime.GOOS != "darwin" {
		return
	}

	// Mounted before this run mounted anything: left by an app that was
	// killed. Never list it first: on a dead mount that hangs.
	if !isMounted(dir) {
		return
	}

	err := forceUnmount(dir)
	fs.Logf(nil, "stale mount at %s: unmount: %v", dir, err)
}

// localFiles lists what lies in dir on this computer, except Finder's
// .DS_Store.
func localFiles(dir string) []string {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}

	var names []string

	for _, e := range entries {
		if e.Name() != ".DS_Store" {
			names = append(names, e.Name())
		}
	}

	return names
}

// removeEmpty removes the mount folder after unmounting when nothing but
// .DS_Store is in it, so nothing can be put there by mistake while the disk
// is not mounted.
func removeEmpty(dir string) {
	if len(localFiles(dir)) > 0 {
		return
	}

	_ = os.Remove(filepath.Join(dir, ".DS_Store")) //nolint:gosec,nolintlint // our own mount folder; G703 fires on unix builds only
	_ = os.Remove(dir)                             //nolint:gosec,nolintlint // our own mount folder; G703 fires on unix builds only
}
