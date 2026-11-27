[English](api.md) | **Русский**

# Заметки о веб-API СберДиска

Наблюдения за официальным веб-приложением (files.sberdisk.ru), ноябрь 2026. API не документирован и может измениться без предупреждения.

## Общее

- База API: `https://apigw.sberdisk.ru`; загрузка: `https://upload.sberdisk.ru`; скачивание: `https://download.sberdisk.ru`.
- Авторизация: cookie сессии (httpOnly), которую ставит вход на сайте.
- Обязательные заголовки: `Origin: https://files.sberdisk.ru` (без него — `422 InvalidHeaderOrigin`, проверяется раньше сессии), `Language: ru` (без него — `422 InvalidLanguage`), `Platform: web`. Клиент также шлёт `Referer`.
- Нет сессии или она анонимная: `401 InvalidAuthorization`. Cookie сессии — `api_session` на `apigw.sberdisk.ru` (httpOnly).
- Ошибки: JSON `{"codeId": ..., "code": "...", "message": "..."}`.

## Методы

| Метод | Путь | Тело / параметры | Заметки |
| --- | --- | --- | --- |
| GET | `/files` | `cnt`, `page`, `parent` (**путь** папки), `sort`, `direction` | `data[]` элементов; числовой id в `parent` → `404 ParentDirectoryNotFound` |
| GET | `/quote` | — | `all.bytes`, `used.bytes`, `categories.{image,video,audio,document,other,trash}.bytes` |
| GET | `/search` | `cnt`, `searchRequest`, `page` | |
| POST | `/files/create` | `{filePath, fileName, autoRename}` | создаёт **папку**; `201`; повтор → `409 TargetFileExists` |
| POST | `/files/delete` | `{fileIds: [...]}` | переносит в **корзину** («... перемещен в корзину») |
| POST | `/files/rename/{id}` | `{fileName, autoRename}` | |
| POST | `/files/move`, `/files/copy` | `{files, autoRename}` | формат элементов `files` ещё не проверен |
| POST | `/trash/files/delete`, `/trash/restore` | `{fileIds}` | удалить навсегда / восстановить |
| POST | `/trash/delete` | — | очистить корзину |
| POST | `/archive/get-link` | `{ids}` | ссылка на zip-архив |
| POST | `upload: /upload/session` | `{autoRename, category: "Autoload", createsFolders, filePath, fileType, size}` | `fileType` — MIME-тип (`"document"` → `400 InvalidFiles.0.mimeType`); ответ `{sessionId, fileId, filePath, size}` |
| POST | `upload: /upload/multisessions` | `{files: [...]}` | пакет сессий |
| POST | `upload: /upload/file/{sessionId}` | multipart: `file`, `path` (пустое) | один запрос, без докачки |
| GET | `download: /download/file/{id}?purpose=download` | — | поле `downloadUrl` элемента |

## Поля элемента

`id`, `name`, `ext`, `mimeType`, `size` (для человека), `bytes`, `type`, `systemType`, `filePath` (папка-родитель), `isFolder`, `createdAt`, `uploadAt`, `lastChangeAt`, `downloadUrl`, `preview{...}`, `isPasswordProtected`.
