**English** | [Русский](api.ru.md)

# SberDisk web API notes

Observed from the official web app (files.sberdisk.ru), November 2026. Undocumented; may change without notice.

## Common

- API base: `https://apigw.sberdisk.ru`; uploads: `https://upload.sberdisk.ru`; downloads: `https://download.sberdisk.ru`.
- Auth: session cookie (httpOnly) set by the web login.
- Required headers: `Origin: https://files.sberdisk.ru` (without it — `422 InvalidHeaderOrigin`, checked before the session), `Language: ru` (without it — `422 InvalidLanguage`), `Platform: web`. The client also sends `Referer`.
- A missing or anonymous session: `401 InvalidAuthorization`. The session cookie is `api_session` on `apigw.sberdisk.ru` (httpOnly).
- Errors: JSON `{"codeId": ..., "code": "...", "message": "..."}`.

## Endpoints

| Method | Path | Body / query | Notes |
| --- | --- | --- | --- |
| GET | `/files` | `cnt`, `page`, `parent` (folder **path**), `sort`, `direction` | `data[]` of items; a numeric id in `parent` → `404 ParentDirectoryNotFound` |
| GET | `/quote` | — | `all.bytes`, `used.bytes`, `categories.{image,video,audio,document,other,trash}.bytes` |
| GET | `/search` | `cnt`, `searchRequest`, `page` | |
| POST | `/files/create` | `{filePath, fileName, autoRename}` | creates a **folder**; `201`; duplicate → `409 TargetFileExists` |
| POST | `/files/delete` | `{fileIds: [...]}` | moves to **trash** (`"... перемещен в корзину"`) |
| POST | `/files/rename/{id}` | `{fileName, autoRename}` | |
| POST | `/files/move`, `/files/copy` | `{files, autoRename}` | element format of `files` not verified yet |
| POST | `/trash/files/delete`, `/trash/restore` | `{fileIds}` | permanent delete / restore |
| POST | `/trash/delete` | — | empty the trash |
| POST | `/archive/get-link` | `{ids}` | zip download link |
| POST | `upload: /upload/session` | `{autoRename, category: "Autoload", createsFolders, filePath, fileType, size}` | `fileType` must be a MIME type (`"document"` → `400 InvalidFiles.0.mimeType`); returns `{sessionId, fileId, filePath, size}` |
| POST | `upload: /upload/multisessions` | `{files: [...]}` | batch sessions |
| POST | `upload: /upload/file/{sessionId}` | multipart: `file`, `path` (empty) | single request, no resume |
| GET | `download: /download/file/{id}?purpose=download` | — | the item's `downloadUrl` |

## Item fields

`id`, `name`, `ext`, `mimeType`, `size` (human), `bytes`, `type`, `systemType`, `filePath` (parent folder), `isFolder`, `createdAt`, `uploadAt`, `lastChangeAt`, `downloadUrl`, `preview{...}`, `isPasswordProtected`.
