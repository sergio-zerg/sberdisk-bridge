package sberdisk

import (
	"encoding/json"
	"errors"
	"io"
	"mime"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"path"
	"strconv"
	"strings"
	"sync"
	"testing"
)

const testCookie = "session=test"

// fakeDisk is an in-memory imitation of the SberDisk web API, built from
// responses observed on the real service.
type fakeDisk struct {
	t      *testing.T
	mu     sync.Mutex
	nextID int64
	items  map[string]*fakeItem // key: absolute path
	server *httptest.Server
	// sessions maps upload session IDs to target paths.
	sessions map[string]string
}

type fakeItem struct {
	Item

	data []byte
}

func newFakeDisk(t *testing.T) *fakeDisk {
	t.Helper()

	fd := &fakeDisk{
		t:        t,
		nextID:   1000,
		items:    map[string]*fakeItem{},
		sessions: map[string]string{},
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /files", fd.handleList)
	mux.HandleFunc("GET /quote", fd.handleQuote)
	mux.HandleFunc("POST /files/create", fd.handleCreate)
	mux.HandleFunc("POST /files/delete", fd.handleDelete)
	mux.HandleFunc("POST /files/rename/{id}", fd.handleRename)
	mux.HandleFunc("POST /upload/session", fd.handleSession)
	mux.HandleFunc("POST /upload/file/{sid}", fd.handleUpload)
	mux.HandleFunc("GET /download/file/{id}", fd.handleDownload)

	fd.server = httptest.NewServer(fd.auth(mux))
	t.Cleanup(fd.server.Close)

	return fd
}

func (fd *fakeDisk) client(t *testing.T) *Client {
	t.Helper()

	c, err := New(testCookie, WithBaseURLs(fd.server.URL, fd.server.URL), WithRateLimit(0, 0))
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	return c
}

func (fd *fakeDisk) auth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Cookie") != testCookie {
			writeJSON(w, http.StatusUnauthorized, map[string]any{"code": "Unauthorized"})

			return
		}

		if r.Header.Get("Language") == "" {
			writeJSON(w, http.StatusUnprocessableEntity, map[string]any{"code": "InvalidLanguage"})

			return
		}

		next.ServeHTTP(w, r)
	})
}

func (fd *fakeDisk) add(p string, folder bool, data []byte) *fakeItem {
	fd.nextID++
	it := &fakeItem{
		Item: Item{
			ID:       fd.nextID,
			Name:     path.Base(p),
			Dir:      path.Dir(p),
			IsFolder: folder,
			Size:     int64(len(data)),
		},
		data: data,
	}

	if !folder {
		it.DownloadURL = fd.server.URL + "/download/file/" + strconv.FormatInt(it.ID, 10) + "?purpose=download"
	}

	fd.items[p] = it

	return it
}

func (fd *fakeDisk) handleList(w http.ResponseWriter, r *http.Request) {
	fd.mu.Lock()
	defer fd.mu.Unlock()

	parent := r.URL.Query().Get("parent")
	if parent != "/" {
		if it, ok := fd.items[parent]; !ok || !it.IsFolder {
			writeJSON(w, http.StatusNotFound, map[string]any{"code": "ParentDirectoryNotFound"})

			return
		}
	}

	cnt, _ := strconv.Atoi(r.URL.Query().Get("cnt"))
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))

	var all []Item

	for _, it := range fd.items {
		if it.Dir == parent {
			all = append(all, it.Item)
		}
	}

	start := (page - 1) * cnt
	end := min(start+cnt, len(all))

	data := []Item{}
	if start < len(all) {
		data = all[start:end]
	}

	writeJSON(w, http.StatusOK, map[string]any{"data": data})
}

func (fd *fakeDisk) handleQuote(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"all":        map[string]any{"bytes": 2290291310592},
		"used":       map[string]any{"bytes": 499094},
		"categories": map[string]any{"trash": map[string]any{"bytes": 27}},
	})
}

func (fd *fakeDisk) handleCreate(w http.ResponseWriter, r *http.Request) {
	var req struct {
		FilePath string `json:"filePath"`
		FileName string `json:"fileName"`
	}
	if !fd.decode(w, r, &req) {
		return
	}

	fd.mu.Lock()
	defer fd.mu.Unlock()

	p := path.Join(req.FilePath, req.FileName)
	if _, ok := fd.items[p]; ok {
		writeJSON(w, http.StatusConflict, map[string]any{"codeId": 400409, "code": "TargetFileExists"})

		return
	}

	fd.add(p, true, nil)
	writeJSON(w, http.StatusCreated, map[string]any{"payload": map[string]any{"message": "Папка создана"}})
}

func (fd *fakeDisk) handleDelete(w http.ResponseWriter, r *http.Request) {
	var req struct {
		FileIDs []int64 `json:"fileIds"`
	}
	if !fd.decode(w, r, &req) {
		return
	}

	fd.mu.Lock()
	defer fd.mu.Unlock()

	for _, id := range req.FileIDs {
		for p, it := range fd.items {
			if it.ID == id {
				delete(fd.items, p)
			}
		}
	}

	writeJSON(w, http.StatusOK, map[string]any{"payload": map[string]any{"message": "перемещен в корзину"}})
}

func (fd *fakeDisk) handleRename(w http.ResponseWriter, r *http.Request) {
	var req struct {
		FileName string `json:"fileName"`
	}
	if !fd.decode(w, r, &req) {
		return
	}

	id, _ := strconv.ParseInt(r.PathValue("id"), 10, 64)

	fd.mu.Lock()
	defer fd.mu.Unlock()

	for p, it := range fd.items {
		if it.ID == id {
			delete(fd.items, p)
			it.Name = req.FileName
			fd.items[path.Join(it.Dir, it.Name)] = it
			writeJSON(w, http.StatusOK, map[string]any{})

			return
		}
	}

	writeJSON(w, http.StatusNotFound, map[string]any{"code": "FileNotFound"})
}

func (fd *fakeDisk) handleSession(w http.ResponseWriter, r *http.Request) {
	var req struct {
		FilePath string `json:"filePath"`
		FileType string `json:"fileType"`
		Size     int64  `json:"size"`
	}
	if !fd.decode(w, r, &req) {
		return
	}

	if !strings.Contains(req.FileType, "/") {
		writeJSON(w, http.StatusBadRequest, map[string]any{"code": "InvalidFiles.0.mimeType"})

		return
	}

	fd.mu.Lock()
	defer fd.mu.Unlock()

	sid := "sess-" + strconv.Itoa(len(fd.sessions)+1)
	fd.sessions[sid] = req.FilePath
	writeJSON(w, http.StatusOK, map[string]any{
		"sessionId": sid, "fileId": "777", "filePath": req.FilePath, "size": req.Size,
	})
}

func (fd *fakeDisk) handleUpload(w http.ResponseWriter, r *http.Request) {
	fd.mu.Lock()
	target, ok := fd.sessions[r.PathValue("sid")]
	fd.mu.Unlock()

	if !ok {
		writeJSON(w, http.StatusNotFound, map[string]any{"code": "SessionNotFound"})

		return
	}

	_, params, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"code": "BadContentType"})

		return
	}

	mr := multipart.NewReader(r.Body, params["boundary"])

	var data []byte

	for {
		part, err := mr.NextPart()
		if errors.Is(err, io.EOF) {
			break
		}

		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"code": "BadMultipart"})

			return
		}

		if part.FormName() == "file" {
			data, _ = io.ReadAll(part)
		}
	}

	fd.mu.Lock()
	defer fd.mu.Unlock()

	// The real service creates missing parents when createsFolders is true.
	for dir := path.Dir(target); dir != "/"; dir = path.Dir(dir) {
		if _, ok := fd.items[dir]; !ok {
			fd.add(dir, true, nil)
		}
	}

	fd.add(target, false, data)
	writeJSON(w, http.StatusOK, map[string]any{"message": "Файлы загружены на Диск"})
}

func (fd *fakeDisk) handleDownload(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.ParseInt(r.PathValue("id"), 10, 64)

	fd.mu.Lock()
	defer fd.mu.Unlock()

	for _, it := range fd.items {
		if it.ID == id {
			_, _ = w.Write(it.data)

			return
		}
	}

	w.WriteHeader(http.StatusNotFound)
}

func (fd *fakeDisk) decode(w http.ResponseWriter, r *http.Request, v any) bool {
	if err := json.NewDecoder(r.Body).Decode(v); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"code": "BadJSON"})

		return false
	}

	return true
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func TestNew(t *testing.T) {
	t.Parallel()

	if _, err := New(""); !errors.Is(err, ErrNoCookie) {
		t.Fatalf("New(\"\") error = %v, want ErrNoCookie", err)
	}
}

func TestClient_requiredHeaders(t *testing.T) {
	t.Parallel()

	fd := newFakeDisk(t)

	c, err := New("wrong", WithBaseURLs(fd.server.URL, fd.server.URL), WithRateLimit(0, 0))
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	_, err = c.About(t.Context())
	if !errors.Is(err, ErrUnauthorized) {
		t.Fatalf("About with bad cookie error = %v, want ErrUnauthorized", err)
	}

	var apiErr *APIError
	if !errors.As(err, &apiErr) || apiErr.StatusCode != http.StatusUnauthorized {
		t.Fatalf("error = %#v, want *APIError with 401", err)
	}
}
