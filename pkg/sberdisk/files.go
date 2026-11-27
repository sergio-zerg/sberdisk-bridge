package sberdisk

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"path"
	"strconv"
	"strings"
)

// listPageSize is the page size used when listing folders.
const listPageSize = 100

// Item is a file or folder on the disk.
type Item struct {
	ID       int64  `json:"id"`
	Name     string `json:"name"`
	MimeType string `json:"mimeType"`
	// Dir is the folder that contains the item, e.g. "/" or "/photos".
	Dir         string `json:"filePath"`
	Size        int64  `json:"bytes"`
	IsFolder    bool   `json:"isFolder"`
	CreatedAt   string `json:"createdAt"`
	UploadedAt  string `json:"uploadAt"`
	DownloadURL string `json:"downloadUrl"`
}

// Path returns the absolute path of the item.
func (it Item) Path() string {
	return path.Join(it.Dir, it.Name)
}

// Quota is the storage usage of the account, in bytes.
type Quota struct {
	Total int64
	Used  int64
	Trash int64
}

// CleanPath validates and normalizes a remote path. Remote paths are
// absolute, slash-separated and must not contain control characters.
func CleanPath(p string) (string, error) {
	if !strings.HasPrefix(p, "/") {
		return "", fmt.Errorf("%w: %q is not absolute", ErrInvalidPath, p)
	}

	for _, r := range p {
		if r < 0x20 || r == 0x7f {
			return "", fmt.Errorf("%w: %q contains a control character", ErrInvalidPath, p)
		}
	}

	return path.Clean(p), nil
}

// List returns the items in the folder dir.
func (c *Client) List(ctx context.Context, dir string) ([]Item, error) {
	dir, err := CleanPath(dir)
	if err != nil {
		return nil, err
	}

	var items []Item

	for page := 1; ; page++ {
		q := url.Values{
			"cnt":    {strconv.Itoa(listPageSize)},
			"page":   {strconv.Itoa(page)},
			"parent": {dir},
		}

		var resp struct {
			Data []Item `json:"data"`
		}

		if err := c.doJSON(ctx, http.MethodGet, c.apiURL+"/files?"+q.Encode(), nil, &resp); err != nil {
			return nil, fmt.Errorf("list %s: %w", dir, err)
		}

		items = append(items, resp.Data...)

		if len(resp.Data) < listPageSize {
			return items, nil
		}
	}
}

// Stat returns the item at path p.
func (c *Client) Stat(ctx context.Context, p string) (Item, error) {
	p, err := CleanPath(p)
	if err != nil {
		return Item{}, err
	}

	if p == "/" {
		return Item{Name: "", Dir: "/", IsFolder: true}, nil
	}

	items, err := c.List(ctx, path.Dir(p))
	if err != nil {
		return Item{}, err
	}

	name := path.Base(p)
	for _, it := range items {
		if it.Name == name {
			return it, nil
		}
	}

	return Item{}, fmt.Errorf("stat %s: %w", p, ErrNotFound)
}

// Mkdir creates the folder p. Its parent must exist. It returns an error
// matching ErrExists if the folder already exists.
func (c *Client) Mkdir(ctx context.Context, p string) error {
	p, err := CleanPath(p)
	if err != nil {
		return err
	}

	if p == "/" {
		return fmt.Errorf("mkdir /: %w", ErrExists)
	}

	body := map[string]any{
		"filePath":   path.Dir(p),
		"fileName":   path.Base(p),
		"autoRename": false,
	}

	if err := c.doJSON(ctx, http.MethodPost, c.apiURL+"/files/create", body, nil); err != nil {
		return fmt.Errorf("mkdir %s: %w", p, err)
	}

	return nil
}

// Trash moves the items with the given IDs to the trash. Items stay in the
// trash for 30 days before the service may delete them.
func (c *Client) Trash(ctx context.Context, ids ...int64) error {
	if len(ids) == 0 {
		return nil
	}

	body := map[string]any{"fileIds": ids}
	if err := c.doJSON(ctx, http.MethodPost, c.apiURL+"/files/delete", body, nil); err != nil {
		return fmt.Errorf("trash %v: %w", ids, err)
	}

	return nil
}

// Rename renames the item with the given ID in place.
func (c *Client) Rename(ctx context.Context, id int64, newName string) error {
	if newName == "" || strings.ContainsRune(newName, '/') {
		return fmt.Errorf("%w: bad name %q", ErrInvalidPath, newName)
	}

	body := map[string]any{"fileName": newName, "autoRename": false}
	u := c.apiURL + "/files/rename/" + strconv.FormatInt(id, 10)

	if err := c.doJSON(ctx, http.MethodPost, u, body, nil); err != nil {
		return fmt.Errorf("rename %d: %w", id, err)
	}

	return nil
}

// About returns the storage quota of the account.
func (c *Client) About(ctx context.Context) (Quota, error) {
	type bytesField struct {
		Bytes int64 `json:"bytes"`
	}

	var resp struct {
		All        bytesField `json:"all"`
		Used       bytesField `json:"used"`
		Categories struct {
			Trash bytesField `json:"trash"`
		} `json:"categories"`
	}

	if err := c.doJSON(ctx, http.MethodGet, c.apiURL+"/quote", nil, &resp); err != nil {
		return Quota{}, fmt.Errorf("about: %w", err)
	}

	return Quota{Total: resp.All.Bytes, Used: resp.Used.Bytes, Trash: resp.Categories.Trash.Bytes}, nil
}
