package main

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"path"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/sergio-zerg/sberdisk-bridge/pkg/sberdisk"
)

// memDisk is an in-memory disk keyed by absolute path.
type memDisk struct {
	mu      sync.Mutex
	nextID  int64
	items   map[string]sberdisk.Item
	data    map[string][]byte
	trashed []string
	// authErr, if set, is returned by every call.
	authErr error
}

func newMemDisk() *memDisk {
	d := &memDisk{nextID: 1, items: map[string]sberdisk.Item{}, data: map[string][]byte{}}
	d.items["/"] = sberdisk.Item{ID: 0, Name: "", Dir: "/", IsFolder: true}

	return d
}

func (d *memDisk) put(p string, data []byte, mimeType string) {
	d.mkdirAll(path.Dir(p))
	d.nextID++
	d.items[p] = sberdisk.Item{ID: d.nextID, Name: path.Base(p), Dir: path.Dir(p), Size: int64(len(data)), MimeType: mimeType}
	d.data[p] = data
}

func (d *memDisk) mkdirAll(p string) {
	if _, ok := d.items[p]; ok {
		return
	}

	d.mkdirAll(path.Dir(p))
	d.nextID++
	d.items[p] = sberdisk.Item{ID: d.nextID, Name: path.Base(p), Dir: path.Dir(p), IsFolder: true}
}

func (d *memDisk) byID(id int64) (string, bool) {
	for p, it := range d.items {
		if it.ID == id {
			return p, true
		}
	}

	return "", false
}

func (d *memDisk) About(context.Context) (sberdisk.Quota, error) {
	return sberdisk.Quota{Total: 100, Used: 40, Trash: 5}, d.authErr
}

func (d *memDisk) List(_ context.Context, dir string) ([]sberdisk.Item, error) {
	d.mu.Lock()
	defer d.mu.Unlock()

	if d.authErr != nil {
		return nil, d.authErr
	}

	if it, ok := d.items[dir]; !ok || !it.IsFolder {
		return nil, sberdisk.ErrNotFound
	}

	var out []sberdisk.Item

	for p, it := range d.items {
		if p != "/" && it.Dir == dir {
			out = append(out, it)
		}
	}

	slices.SortFunc(out, func(a, b sberdisk.Item) int { return strings.Compare(a.Name, b.Name) })

	return out, nil
}

func (d *memDisk) Stat(_ context.Context, p string) (sberdisk.Item, error) {
	d.mu.Lock()
	defer d.mu.Unlock()

	if d.authErr != nil {
		return sberdisk.Item{}, d.authErr
	}

	it, ok := d.items[p]
	if !ok {
		return sberdisk.Item{}, fmt.Errorf("stat %s: %w", p, sberdisk.ErrNotFound)
	}

	return it, nil
}

func (d *memDisk) OpenItem(_ context.Context, it sberdisk.Item) (io.ReadCloser, error) {
	d.mu.Lock()
	defer d.mu.Unlock()

	return io.NopCloser(bytes.NewReader(d.data[it.Path()])), nil
}

func (d *memDisk) Upload(_ context.Context, p string, r io.Reader, size int64, mimeType string) (sberdisk.UploadResult, error) {
	data, err := io.ReadAll(r)
	if err != nil {
		return sberdisk.UploadResult{}, err
	}

	if int64(len(data)) != size {
		return sberdisk.UploadResult{}, fmt.Errorf("size %d, got %d bytes", size, len(data))
	}

	d.mu.Lock()
	defer d.mu.Unlock()
	d.put(p, data, mimeType)

	return sberdisk.UploadResult{FileID: "f1", Path: p, Size: size}, nil
}

func (d *memDisk) Mkdir(_ context.Context, p string) error {
	d.mu.Lock()
	defer d.mu.Unlock()

	if _, ok := d.items[p]; ok {
		return sberdisk.ErrExists
	}

	d.mkdirAll(p)

	return nil
}

func (d *memDisk) Trash(_ context.Context, ids ...int64) error {
	d.mu.Lock()
	defer d.mu.Unlock()

	for _, id := range ids {
		p, ok := d.byID(id)
		if !ok {
			return sberdisk.ErrNotFound
		}

		delete(d.items, p)
		d.trashed = append(d.trashed, p)
	}

	return nil
}

func (d *memDisk) Rename(_ context.Context, id int64, newName string) error {
	d.mu.Lock()
	defer d.mu.Unlock()

	p, ok := d.byID(id)
	if !ok {
		return sberdisk.ErrNotFound
	}

	it := d.items[p]
	delete(d.items, p)
	it.Name = newName
	d.items[it.Path()] = it

	return nil
}

func testConfig() config {
	return config{root: "/", maxReadBytes: 16, maxUploadBytes: 32}
}

// connect starts the server on an in-memory transport and returns a client session.
func connect(t *testing.T, d disk, cfg config) *mcp.ClientSession {
	t.Helper()

	serverT, clientT := mcp.NewInMemoryTransports()

	ss, err := newServer(d, cfg).Connect(t.Context(), serverT, nil)
	if err != nil {
		t.Fatalf("server connect: %v", err)
	}

	t.Cleanup(func() { _ = ss.Close() })

	cs, err := mcp.NewClient(&mcp.Implementation{Name: "test", Version: "1"}, nil).Connect(t.Context(), clientT, nil)
	if err != nil {
		t.Fatalf("client connect: %v", err)
	}

	t.Cleanup(func() { _ = cs.Close() })

	return cs
}

// call invokes a tool and decodes its structured output into out. It returns
// the error text if the tool reported an error.
func call(t *testing.T, cs *mcp.ClientSession, name string, args map[string]any, out any) string {
	t.Helper()

	res, err := cs.CallTool(t.Context(), &mcp.CallToolParams{Name: name, Arguments: args})
	if err != nil {
		t.Fatalf("CallTool(%s): %v", name, err)
	}

	if res.IsError {
		var sb strings.Builder

		for _, c := range res.Content {
			if tc, ok := c.(*mcp.TextContent); ok {
				sb.WriteString(tc.Text)
			}
		}

		return sb.String()
	}

	raw, err := json.Marshal(res.StructuredContent)
	if err != nil {
		t.Fatalf("marshal output: %v", err)
	}

	if out != nil {
		if err := json.Unmarshal(raw, out); err != nil {
			t.Fatalf("decode %s output %s: %v", name, raw, err)
		}
	}

	return ""
}

func mustOK(t *testing.T, errText string) {
	t.Helper()

	if errText != "" {
		t.Fatalf("tool error: %s", errText)
	}
}

func mustFail(t *testing.T, errText, want string) {
	t.Helper()

	if !strings.Contains(errText, want) {
		t.Fatalf("tool error = %q, want it to contain %q", errText, want)
	}
}

func TestToolSets(t *testing.T) {
	tests := []struct {
		name string
		cfg  func(*config)
		want []string
	}{
		{name: "default", cfg: func(*config) {}, want: []string{"about", "list", "mkdir", "read", "stat", "upload"}},
		{name: "read-only", cfg: func(c *config) { c.readOnly = true; c.allowDestructive = true }, want: []string{"about", "list", "read", "stat"}},
		{
			name: "destructive", cfg: func(c *config) { c.allowDestructive = true },
			want: []string{"about", "list", "mkdir", "read", "rename", "stat", "trash", "upload"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := testConfig()
			tt.cfg(&cfg)

			res, err := connect(t, newMemDisk(), cfg).ListTools(t.Context(), nil)
			if err != nil {
				t.Fatalf("ListTools: %v", err)
			}

			var got []string

			for _, tool := range res.Tools {
				got = append(got, tool.Name)

				ro := tool.Annotations != nil && tool.Annotations.ReadOnlyHint
				if want := slices.Contains([]string{"about", "list", "read", "stat"}, tool.Name); ro != want {
					t.Errorf("%s: ReadOnlyHint = %v, want %v", tool.Name, ro, want)
				}
			}

			slices.Sort(got)

			if !slices.Equal(got, tt.want) {
				t.Fatalf("tools = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestAboutAndList(t *testing.T) {
	d := newMemDisk()
	d.put("/docs/a.txt", []byte("hello"), "text/plain")
	d.put("/docs/b.md", []byte("# b"), "text/markdown")
	cs := connect(t, d, testConfig())

	var q AboutOut
	mustOK(t, call(t, cs, "about", nil, &q))

	if q != (AboutOut{Total: 100, Used: 40, Trash: 5}) {
		t.Fatalf("about = %+v", q)
	}

	var l ListOut
	mustOK(t, call(t, cs, "list", map[string]any{"path": "docs"}, &l))

	if l.Path != "/docs" || len(l.Items) != 2 || l.Items[0].Path != "/docs/a.txt" || l.Items[0].Size != 5 {
		t.Fatalf("list = %+v", l)
	}

	var empty ListOut
	mustOK(t, call(t, cs, "list", map[string]any{"path": "/docs/.."}, &empty))

	if empty.Path != "/" || len(empty.Items) != 1 || !empty.Items[0].IsFolder {
		t.Fatalf("list / = %+v", empty)
	}

	mustFail(t, call(t, cs, "list", map[string]any{"path": "/nope"}, nil), "check the path")
}

func TestRead(t *testing.T) {
	d := newMemDisk()
	d.put("/a.txt", []byte("short text"), "text/plain")
	d.put("/long.txt", []byte("0123456789abcdefXYZ"), "text/plain")
	d.put("/utf.txt", []byte("ааааааааЖ"), "text/plain") // 18 bytes, cut inside a rune at 16
	d.put("/bin.dat", []byte{0x00, 0x01, 0x02}, "application/octet-stream")
	d.put("/pic.png", []byte("not really"), "image/png")
	cs := connect(t, d, testConfig())

	var r ReadOut
	mustOK(t, call(t, cs, "read", map[string]any{"path": "/a.txt"}, &r))

	if r.Text != "short text" || r.Truncated || r.Size != 10 {
		t.Fatalf("read = %+v", r)
	}

	mustOK(t, call(t, cs, "read", map[string]any{"path": "long.txt"}, &r))

	if r.Text != "0123456789abcdef" || !r.Truncated || r.Size != 19 {
		t.Fatalf("read long = %+v", r)
	}

	mustOK(t, call(t, cs, "read", map[string]any{"path": "/utf.txt"}, &r))

	if r.Text != "аааааааа" || !r.Truncated {
		t.Fatalf("read utf = %+v", r)
	}

	mustFail(t, call(t, cs, "read", map[string]any{"path": "/bin.dat"}, nil), "not text")
	mustFail(t, call(t, cs, "read", map[string]any{"path": "/pic.png"}, nil), "not text")
	mustFail(t, call(t, cs, "read", map[string]any{"path": "/"}, nil), "is a folder")
	mustFail(t, call(t, cs, "read", map[string]any{}, nil), "path")
}

func TestUpload(t *testing.T) {
	d := newMemDisk()
	d.put("/exists.txt", []byte("x"), "text/plain")
	cs := connect(t, d, testConfig())

	var u UploadOut
	mustOK(t, call(t, cs, "upload", map[string]any{"path": "/new/note.txt", "content": "привет"}, &u))

	if u.Path != "/new/note.txt" || u.Size != int64(len("привет")) || string(d.data["/new/note.txt"]) != "привет" {
		t.Fatalf("upload = %+v, stored %q", u, d.data["/new/note.txt"])
	}

	if got := d.items["/new/note.txt"].MimeType; !strings.HasPrefix(got, "text/plain") {
		t.Errorf("mime = %q, want text/plain", got)
	}

	bin := []byte{0xff, 0x00, 0x10}
	mustOK(t, call(t, cs, "upload", map[string]any{
		"path": "b.bin", "content": base64.StdEncoding.EncodeToString(bin), "encoding": "base64",
	}, &u))

	if !bytes.Equal(d.data["/b.bin"], bin) {
		t.Fatalf("base64 upload stored %v", d.data["/b.bin"])
	}

	mustFail(t, call(t, cs, "upload", map[string]any{"path": "/exists.txt", "content": "y"}, nil), "already exists")
	mustFail(t, call(t, cs, "upload", map[string]any{"path": "/c", "content": "!!", "encoding": "base64"}, nil), "not valid base64")
	mustFail(t, call(t, cs, "upload", map[string]any{"path": "/c", "content": "x", "encoding": "hex"}, nil), "text or base64")
	mustFail(t, call(t, cs, "upload", map[string]any{"path": "/big", "content": strings.Repeat("x", 33)}, nil), "upload limit")
	mustFail(t, call(t, cs, "upload", map[string]any{"path": "/", "content": "x"}, nil), "root folder")
}

func TestMkdirTrashRename(t *testing.T) {
	d := newMemDisk()
	d.put("/a/old.txt", []byte("x"), "text/plain")
	cfg := testConfig()
	cfg.allowDestructive = true
	cs := connect(t, d, cfg)

	var p PathOut
	mustOK(t, call(t, cs, "mkdir", map[string]any{"path": "/a/sub"}, &p))

	if it, ok := d.items["/a/sub"]; !ok || !it.IsFolder || p.Path != "/a/sub" {
		t.Fatalf("mkdir: %+v, %+v", p, it)
	}

	mustFail(t, call(t, cs, "mkdir", map[string]any{"path": "/a/sub"}, nil), "already exists")

	var r RenameOut
	mustOK(t, call(t, cs, "rename", map[string]any{"path": "/a/old.txt", "new_name": "new.txt"}, &r))

	if _, ok := d.items["/a/new.txt"]; !ok || r.NewPath != "/a/new.txt" {
		t.Fatalf("rename: %+v", r)
	}

	// The service would keep ".txt": refuse rather than report a wrong name.
	mustFail(t, call(t, cs, "rename", map[string]any{"path": "/a/new.txt", "new_name": "new.md"}, nil), "keeps a file's extension")

	for _, bad := range []string{"", "..", "x/y", "x\\y", "a\x01b"} {
		mustFail(t, call(t, cs, "rename", map[string]any{"path": "/a/new.txt", "new_name": bad}, nil), "invalid")
	}

	mustOK(t, call(t, cs, "trash", map[string]any{"path": "/a/new.txt"}, &p))

	if !slices.Equal(d.trashed, []string{"/a/new.txt"}) {
		t.Fatalf("trashed = %v", d.trashed)
	}

	mustFail(t, call(t, cs, "trash", map[string]any{"path": "/"}, nil), "root folder")
	mustFail(t, call(t, cs, "trash", map[string]any{"path": "/missing"}, nil), "not found")
}

func TestRoot(t *testing.T) {
	d := newMemDisk()
	d.put("/work/in.txt", []byte("in"), "text/plain")
	d.put("/private/secret.txt", []byte("s"), "text/plain")
	d.mkdirAll("/workshop")

	cfg := testConfig()
	cfg.root = "/work"
	cfg.allowDestructive = true
	cs := connect(t, d, cfg)

	var l ListOut
	mustOK(t, call(t, cs, "list", nil, &l))

	if l.Path != "/work" || len(l.Items) != 1 {
		t.Fatalf("list root = %+v", l)
	}

	var r ReadOut
	mustOK(t, call(t, cs, "read", map[string]any{"path": "in.txt"}, &r))

	for _, p := range []string{"/private/secret.txt", "../private/secret.txt", "/workshop", "/"} {
		mustFail(t, call(t, cs, "read", map[string]any{"path": p}, nil), "outside the allowed root")
	}

	mustFail(t, call(t, cs, "trash", map[string]any{"path": "/work"}, nil), "root folder")
	mustFail(t, call(t, cs, "upload", map[string]any{"path": "/private/x.txt", "content": "x"}, nil), "outside the allowed root")
}

func TestUnauthorizedHint(t *testing.T) {
	d := newMemDisk()
	d.authErr = sberdisk.ErrUnauthorized
	cs := connect(t, d, testConfig())

	mustFail(t, call(t, cs, "list", nil, nil), "refresh the session cookie")
}

func TestTrimPartialRune(t *testing.T) {
	tests := []struct{ in, want string }{
		{"", ""},
		{"abc", "abc"},
		{"аб", "аб"},
		{"а\xd0", "а"},
		{"x\xe2\x82", "x"},
		{"x\xe2\x82\xac", "x€"},
	}

	for _, tt := range tests {
		if got := string(trimPartialRune([]byte(tt.in))); got != tt.want {
			t.Errorf("trimPartialRune(%q) = %q, want %q", tt.in, got, tt.want)
		}
	}
}

func TestDecodeContentDefault(t *testing.T) {
	got, err := decodeContent("x", "")
	if err != nil || string(got) != "x" {
		t.Fatalf("decodeContent = %q, %v", got, err)
	}

	if _, err := decodeContent("x", "rot13"); err == nil {
		t.Fatal("want error for unknown encoding")
	}
}
