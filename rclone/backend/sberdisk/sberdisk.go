// Package sberdisk is an rclone backend for SberDisk (sberdisk.ru) built on
// the sberdisk-bridge core client.
//
// It is unofficial and uses the same undocumented web API as the official web
// application. Authentication is a browser session cookie supplied by the
// user. Not affiliated with SberBank or the operator of the SberDisk service.
//
// Behavior of the service that has not been verified is avoided rather than
// guessed: files are never uploaded over an existing path (an update uploads
// a temporary file, moves the old one to the trash and renames the new one),
// reads at an offset skip bytes on the client instead of sending a Range
// header, and server-side moves are limited to renaming a file within its
// folder (other moves are done by rclone as copy and delete).
package sberdisk

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"path"
	"strconv"
	"strings"
	"time"

	"github.com/rclone/rclone/backend/overview"
	"github.com/rclone/rclone/fs"
	"github.com/rclone/rclone/fs/config"
	"github.com/rclone/rclone/fs/config/configmap"
	"github.com/rclone/rclone/fs/config/configstruct"
	"github.com/rclone/rclone/fs/fshttp"
	"github.com/rclone/rclone/fs/hash"
	"github.com/rclone/rclone/lib/encoder"
	"github.com/rclone/rclone/lib/readers"

	"github.com/sergio-zerg/sberdisk-bridge/pkg/sberdisk"
)

func init() {
	fs.Register(&fs.RegInfo{
		Name:        "sberdisk",
		Description: "SberDisk (unofficial)",
		NewFs:       NewFs,
		// Not part of rclone, so rclone's own overview table has no entry.
		Overview: &overview.BackendConfig{
			Backend:     "sberdisk",
			Name:        "SberDisk (unofficial)",
			Maintainers: "sergio-zerg",
			Hashes:      []string{},
			Precision:   int64(fs.ModTimeNotSupported),
		},
		Options: []fs.Option{{
			Name: "cookie",
			Help: `Session cookie.

The value of the "Cookie" request header copied from a browser where you are
logged in to SberDisk (DevTools → Network → any request to apigw.sberdisk.ru).
No password is ever used.`,
			Required:  true,
			Sensitive: true,
		}, {
			Name:     "requests_per_second",
			Help:     "Request rate limit. The service may limit or block accounts that load it.",
			Default:  float64(sberdisk.DefaultRequestsPerSecond),
			Advanced: true,
		}, {
			Name:     "api_url",
			Help:     "API endpoint. Leave blank normally.",
			Default:  sberdisk.DefaultAPIURL,
			Advanced: true,
			Hide:     fs.OptionHideConfigurator,
		}, {
			Name:     "upload_url",
			Help:     "Upload endpoint. Leave blank normally.",
			Default:  sberdisk.DefaultUploadURL,
			Advanced: true,
			Hide:     fs.OptionHideConfigurator,
		}, {
			Name:     config.ConfigEncoding,
			Help:     config.ConfigEncodingHelp,
			Advanced: true,
			// The client rejects control characters and the API speaks JSON.
			Default: encoder.Base | encoder.EncodeCtl | encoder.EncodeDel | encoder.EncodeInvalidUtf8,
		}},
	})
}

// Options are the configuration of the backend.
type Options struct {
	Cookie    string               `config:"cookie"`
	RPS       float64              `config:"requests_per_second"`
	APIURL    string               `config:"api_url"`
	UploadURL string               `config:"upload_url"`
	Enc       encoder.MultiEncoder `config:"encoding"`
}

// Fs is a SberDisk remote.
type Fs struct {
	name     string
	root     string // relative to the disk root, no leading or trailing slash
	opt      Options
	features *fs.Features
	client   *sberdisk.Client
}

// Object is a file on SberDisk.
type Object struct {
	fs      *Fs
	remote  string
	item    sberdisk.Item
	modTime time.Time
}

// NewFs creates a remote from its configuration.
func NewFs(ctx context.Context, name, root string, m configmap.Mapper) (fs.Fs, error) {
	opt := new(Options)
	if err := configstruct.Set(m, opt); err != nil {
		return nil, err
	}

	client, err := sberdisk.New(opt.Cookie,
		sberdisk.WithHTTPClient(fshttp.NewClient(ctx)),
		sberdisk.WithBaseURLs(opt.APIURL, opt.UploadURL),
		sberdisk.WithRateLimit(opt.RPS, max(1, int(opt.RPS))),
	)
	if err != nil {
		return nil, err
	}

	f := &Fs{name: name, root: strings.Trim(root, "/"), opt: *opt, client: client}
	f.features = (&fs.Features{
		CanHaveEmptyDirectories: true,
		ReadMimeType:            true,
	}).Fill(ctx, f)

	if f.root == "" {
		return f, nil
	}

	it, err := client.Stat(ctx, f.abs(""))
	if err == nil && !it.IsFolder {
		f.root = strings.Trim(path.Dir(f.root), "/.")

		return f, fs.ErrorIsFile
	}

	return f, nil
}

// abs returns the absolute disk path of remote.
func (f *Fs) abs(remote string) string {
	return "/" + f.opt.Enc.FromStandardPath(path.Join(f.root, remote))
}

// Name of the remote.
func (f *Fs) Name() string { return f.name }

// Root of the remote.
func (f *Fs) Root() string { return f.root }

// String describes the remote.
func (f *Fs) String() string { return fmt.Sprintf("SberDisk root '%s'", f.root) }

// Precision of modification times: the service keeps only the upload time.
func (f *Fs) Precision() time.Duration { return fs.ModTimeNotSupported }

// Hashes are not provided by the service.
func (f *Fs) Hashes() hash.Set { return hash.Set(hash.None) }

// Features of the remote.
func (f *Fs) Features() *fs.Features { return f.features }

// List the objects and directories in dir.
func (f *Fs) List(ctx context.Context, dir string) (fs.DirEntries, error) {
	items, err := f.client.List(ctx, f.abs(dir))
	if errors.Is(err, sberdisk.ErrNotFound) {
		return nil, fs.ErrorDirNotFound
	}

	if err != nil {
		return nil, err
	}

	entries := make(fs.DirEntries, 0, len(items))

	for _, it := range items {
		remote := path.Join(dir, f.opt.Enc.ToStandardName(it.Name))
		if it.IsFolder {
			entries = append(entries, fs.NewDir(remote, parseTime(it)).SetID(strconv.FormatInt(it.ID, 10)))

			continue
		}

		entries = append(entries, f.newObject(remote, it))
	}

	return entries, nil
}

func (f *Fs) newObject(remote string, it sberdisk.Item) *Object {
	return &Object{fs: f, remote: remote, item: it, modTime: parseTime(it)}
}

// parseTime reads the upload time; its format is not documented, so a few
// common layouts are tried and the current time is used otherwise.
func parseTime(it sberdisk.Item) time.Time {
	for _, s := range []string{it.UploadedAt, it.CreatedAt} {
		for _, layout := range []string{time.RFC3339Nano, "2006-01-02 15:04:05", "2006-01-02T15:04:05"} {
			if t, err := time.Parse(layout, s); err == nil {
				return t
			}
		}
	}

	return time.Now()
}

// NewObject finds the object at remote.
func (f *Fs) NewObject(ctx context.Context, remote string) (fs.Object, error) {
	it, err := f.client.Stat(ctx, f.abs(remote))
	if errors.Is(err, sberdisk.ErrNotFound) {
		return nil, fs.ErrorObjectNotFound
	}

	if err != nil {
		return nil, err
	}

	if it.IsFolder {
		return nil, fs.ErrorIsDir
	}

	return f.newObject(remote, it), nil
}

// Put uploads in to the remote path of src, replacing an existing object.
func (f *Fs) Put(ctx context.Context, in io.Reader, src fs.ObjectInfo, options ...fs.OpenOption) (fs.Object, error) {
	existing, err := f.NewObject(ctx, src.Remote())

	switch {
	case err == nil:
		return existing, existing.Update(ctx, in, src, options...)
	case errors.Is(err, fs.ErrorObjectNotFound):
		return f.upload(ctx, src.Remote(), f.abs(src.Remote()), in, src)
	default:
		return nil, err
	}
}

// PutStream uploads a stream of unknown size.
func (f *Fs) PutStream(ctx context.Context, in io.Reader, src fs.ObjectInfo, options ...fs.OpenOption) (fs.Object, error) {
	return f.Put(ctx, in, src, options...)
}

// upload stores in at the absolute path p (which must not exist) and returns
// the object for remote.
func (f *Fs) upload(ctx context.Context, remote, p string, in io.Reader, src fs.ObjectInfo) (*Object, error) {
	size := src.Size()

	// The service needs the size up front: spool streams of unknown size.
	if size < 0 {
		tmp, n, err := spool(in)
		if err != nil {
			return nil, err
		}

		defer func() {
			_ = tmp.Close()
			_ = os.Remove(tmp.Name())
		}()

		in, size = tmp, n
	}

	// Like a browser, derive the type from the name: whether the service keeps
	// a type sent by the client is not verified.
	mimeType := fs.MimeTypeFromName(remote)

	if _, err := f.client.Upload(ctx, p, in, size, mimeType); err != nil {
		return nil, err
	}

	it, err := f.client.Stat(ctx, p)
	if err != nil {
		return nil, fmt.Errorf("stat after upload: %w", err)
	}

	return f.newObject(remote, it), nil
}

func spool(in io.Reader) (*os.File, int64, error) {
	tmp, err := os.CreateTemp("", "rclone-sberdisk-*")
	if err != nil {
		return nil, 0, err
	}

	n, err := io.Copy(tmp, in)
	if err == nil {
		_, err = tmp.Seek(0, io.SeekStart)
	}

	if err != nil {
		_ = tmp.Close()
		_ = os.Remove(tmp.Name())

		return nil, 0, err
	}

	return tmp, n, nil
}

// Mkdir creates dir and any missing parents.
func (f *Fs) Mkdir(ctx context.Context, dir string) error {
	p := f.abs(dir)
	if p == "/" {
		return nil
	}

	// Create each missing level from the top: the service needs the parent.
	for i := 1; i <= len(p); i++ {
		if i < len(p) && p[i] != '/' {
			continue
		}

		err := f.client.Mkdir(ctx, p[:i])
		if err == nil || errors.Is(err, sberdisk.ErrExists) {
			continue
		}

		return err
	}

	it, err := f.client.Stat(ctx, p)
	if err != nil {
		return err
	}

	if !it.IsFolder {
		return fs.ErrorIsFile
	}

	return nil
}

// Rmdir removes dir if it is empty: it goes to the trash.
func (f *Fs) Rmdir(ctx context.Context, dir string) error {
	p := f.abs(dir)
	if p == "/" {
		return errors.New("can't remove the root of the disk")
	}

	items, err := f.client.List(ctx, p)
	if errors.Is(err, sberdisk.ErrNotFound) {
		return fs.ErrorDirNotFound
	}

	if err != nil {
		return err
	}

	if len(items) > 0 {
		return fs.ErrorDirectoryNotEmpty
	}

	it, err := f.client.Stat(ctx, p)
	if err != nil {
		return err
	}

	return f.client.Trash(ctx, it.ID)
}

// Move renames src within its folder. Moves between folders are not
// supported: the request format of the service is not verified.
func (f *Fs) Move(ctx context.Context, src fs.Object, remote string) (fs.Object, error) {
	o, ok := src.(*Object)
	if !ok || o.fs.account() != f.account() {
		return nil, fs.ErrorCantMove
	}

	from, to := f.abs(o.remote), f.abs(remote)
	if path.Dir(from) != path.Dir(to) {
		return nil, fs.ErrorCantMove
	}

	if err := f.client.Rename(ctx, o.item.ID, path.Base(to)); err != nil {
		if errors.Is(err, sberdisk.ErrExists) {
			return nil, fs.ErrorCantMove // let rclone copy and delete instead
		}

		return nil, err
	}

	return f.NewObject(ctx, remote)
}

// account identifies the account behind a remote: moves only work within one.
func (f *Fs) account() string { return f.opt.Cookie + "\x00" + f.opt.APIURL }

// About returns the storage usage.
func (f *Fs) About(ctx context.Context) (*fs.Usage, error) {
	q, err := f.client.About(ctx)
	if err != nil {
		return nil, err
	}

	free := q.Total - q.Used

	return &fs.Usage{Total: &q.Total, Used: &q.Used, Trashed: &q.Trash, Free: &free}, nil
}

// Fs returns the remote of the object.
func (o *Object) Fs() fs.Info { return o.fs }

// Remote path of the object.
func (o *Object) Remote() string { return o.remote }

// String describes the object.
func (o *Object) String() string {
	if o == nil {
		return "<nil>"
	}

	return o.remote
}

// ModTime is the upload time.
func (o *Object) ModTime(context.Context) time.Time { return o.modTime }

// Size in bytes.
func (o *Object) Size() int64 { return o.item.Size }

// Hash is not supported.
func (o *Object) Hash(context.Context, hash.Type) (string, error) { return "", hash.ErrUnsupported }

// Storable reports that the object can be stored.
func (o *Object) Storable() bool { return true }

// MimeType reported by the service.
func (o *Object) MimeType(context.Context) string { return o.item.MimeType }

// ID of the object on the service.
func (o *Object) ID() string { return strconv.FormatInt(o.item.ID, 10) }

// SetModTime is not supported.
func (o *Object) SetModTime(context.Context, time.Time) error { return fs.ErrorCantSetModTime }

// Open downloads the object. Offsets are applied on the client.
func (o *Object) Open(ctx context.Context, options ...fs.OpenOption) (io.ReadCloser, error) {
	var offset, limit int64 = 0, -1

	for _, option := range options {
		switch x := option.(type) {
		case *fs.SeekOption:
			offset = x.Offset
		case *fs.RangeOption:
			offset, limit = x.Decode(o.item.Size)
		default:
			if option.Mandatory() {
				fs.Logf(o, "Unsupported mandatory option: %v", option)
			}
		}
	}

	rc, err := o.fs.client.OpenItem(ctx, o.item)
	if err != nil {
		return nil, err
	}

	if offset > 0 {
		if _, err := io.CopyN(io.Discard, rc, offset); err != nil {
			_ = rc.Close()

			return nil, fmt.Errorf("skip to offset %d: %w", offset, err)
		}
	}

	return readers.NewLimitedReadCloser(rc, limit), nil
}

// Update replaces the content of the object. The new file is uploaded under a
// temporary name first, so a failed upload leaves the old file in place.
func (o *Object) Update(ctx context.Context, in io.Reader, src fs.ObjectInfo, _ ...fs.OpenOption) error {
	f := o.fs
	final := f.abs(o.remote)
	tmp := path.Join(path.Dir(final), "."+path.Base(final)+"."+randomSuffix()+".partial")

	uploaded, err := f.upload(ctx, o.remote, tmp, in, src)
	if err != nil {
		return err
	}

	if err := f.client.Trash(ctx, o.item.ID); err != nil {
		return fmt.Errorf("move old version to trash: %w", err)
	}

	if err := f.client.Rename(ctx, uploaded.item.ID, path.Base(final)); err != nil {
		return fmt.Errorf("rename %s: %w", tmp, err)
	}

	it, err := f.client.Stat(ctx, final)
	if err != nil {
		return err
	}

	*o = *f.newObject(o.remote, it)

	return nil
}

func randomSuffix() string {
	b := make([]byte, 6)
	_, _ = rand.Read(b)

	return hex.EncodeToString(b)
}

// Remove moves the object to the trash.
func (o *Object) Remove(ctx context.Context) error { return o.fs.client.Trash(ctx, o.item.ID) }

var (
	_ fs.Fs          = (*Fs)(nil)
	_ fs.PutStreamer = (*Fs)(nil)
	_ fs.Mover       = (*Fs)(nil)
	_ fs.Abouter     = (*Fs)(nil)
	_ fs.Object      = (*Object)(nil)
	_ fs.MimeTyper   = (*Object)(nil)
	_ fs.IDer        = (*Object)(nil)
)
