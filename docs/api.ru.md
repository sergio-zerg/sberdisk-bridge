[English](api.md) | **Русский**

# Заметки о веб-API СберДиска

Наблюдения за официальным веб-приложением (files.sberdisk.ru), ноябрь 2026. API не документирован и может измениться без предупреждения.

## Общее

- База API: `https://apigw.sberdisk.ru`; загрузка: `https://upload.sberdisk.ru`; скачивание: `https://download.sberdisk.ru`.
- Авторизация: cookie сессии (httpOnly), которую ставит вход на сайте.
- Обязательные заголовки: `Origin: https://files.sberdisk.ru` (без него — `422 InvalidHeaderOrigin`, проверяется раньше сессии), `Language: ru` (без него — `422 InvalidLanguage`), `Platform: web`. Клиент также шлёт `Referer`.
- Нет сессии или она анонимная: `401 InvalidAuthorization`. Cookie сессии — `api_session` на `apigw.sberdisk.ru` (httpOnly).
- Ошибки: JSON `{"codeId": ..., "code": "...", "message": "..."}`.
- Нет папки: `422 ParentDirectoryNotFound` (не 404).
- Имена (проверено 27.11.2026): `: * ? " < > | \ #` → `400 InvalidFiles.0.toPath`; пробелы по краям имени
  обрезаются. Папка `．．` и имя из смеси знаков препинания получили `403`, затем все запросы получали `403`
  несколько минут — видимо, фильтр перед API.
- Список сразу после загрузки, переименования или удаления может отставать на секунды (удалённый файл оставался
  в списке дольше 7 с). Удаление уже лежащего в корзине: `422 ErrorPostDelete` («Файл не найден.»).

## Методы

| Метод | Путь | Тело / параметры | Заметки |
| --- | --- | --- | --- |
| GET | `/files` | `cnt`, `page`, `parent` (**путь** папки), `sort`, `direction` | `data[]` элементов; числовой id в `parent` → `404 ParentDirectoryNotFound` |
| GET | `/quote` | — | `all.bytes`, `used.bytes`, `categories.{image,video,audio,document,other,trash}.bytes` |
| GET | `/search` | `cnt`, `searchRequest`, `page` | |
| POST | `/files/create` | `{filePath, fileName, autoRename}` | создаёт **папку**; `201`; повтор → `409 TargetFileExists` |
| POST | `/files/delete` | `{fileIds: [...]}` | переносит в **корзину** («... перемещен в корзину») |
| POST | `/files/rename/{id}` | `{fileName, autoRename}` | файл сохраняет расширение: `a.partial` → `a.txt` даёт `a.partial`, `d.txt` → `e` даёт `e.txt`; файл без расширения и папка получают новое имя целиком |
| POST | `/files/move`, `/files/copy` | `{files: [{fromPath, toPath}], autoRename}` | `toPath` — **папка** назначения; имя сохраняется. Перенос сохраняет ID, копия получает новые и копирует папки с содержимым. Ошибки: нет источника → `400 InvalidFiles`; нет папки → `422 MoveToFilePathNotFoundFailed` / `CopyDestinationNotFound`; в саму себя → `422 MoveParentFileToChildrenFolder` / `CopyFilesError`; перенос на занятое имя (и в ту же папку) → `422 MoveFilesTransactionFailed`; **копия на занятое имя отвечает 200 и ничего не делает** (проверено вживую 28.11.2026; формат взят из кода веб-приложения) |
| POST | `/trash/files/delete`, `/trash/restore` | `{fileIds}` | удалить навсегда / восстановить |
| POST | `/trash/delete` | — | очистить корзину |
| POST | `/archive/get-link` | `{ids}` | ссылка на zip-архив |
| POST | `upload: /upload/session` | `{autoRename, category: "Autoload", createsFolders, filePath, fileType, size}` | `fileType` — чистый MIME-тип (`"document"` или `"text/plain; charset=utf-8"` → `400 InvalidFiles.0.mimeType`); ответ `{sessionId, fileId, filePath, size}`, `fileId` — id файла в списках; существующий файл или путь прерванной загрузки (держится больше четырёх минут) → `409 UploadReserveError` |
| POST | `upload: /upload/multisessions` | `{files: [...]}` | пакет сессий |
| POST | `upload: /upload/file/{sessionId}` | multipart: `file`, `path` (пустое) | один запрос, без докачки |
| GET | `download: /download/file/{id}?purpose=download` | — | поле `downloadUrl` элемента |

## Поля элемента

`uploadAt` выглядит так: `Fri Nov 27 2026 03:43:11 GMT+0000`.

`id`, `name`, `ext`, `mimeType`, `size` (для человека), `bytes`, `type`, `systemType`, `filePath` (папка-родитель), `isFolder`, `createdAt`, `uploadAt`, `lastChangeAt`, `downloadUrl`, `preview{...}`, `isPasswordProtected`.
