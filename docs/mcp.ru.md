[English](mcp.md) | **Русский**

# MCP-сервер

`sberdisk-mcp` — сервер [Model Context Protocol](https://modelcontextprotocol.io): через него ИИ-агенты (Claude Desktop, Claude Code, Cursor и другие MCP-клиенты) работают с вашим СберДиском. Сервер запускается на вашем компьютере и общается с клиентом через stdio. Cookie сессии не покидает компьютер.

> Неофициальный. Не связан со Сбербанком и оператором СберДиска. Веб-API не документирован и может измениться без предупреждения.

## Установка

```sh
brew install --cask sergio-zerg/tap/sberdisk   # macOS; ставит sberdisk-mcp вместе с утилитой
```

Или скачайте архив `sberdisk_…` для своей системы из [последнего выпуска](https://github.com/sergio-zerg/sberdisk-bridge/releases/latest), или соберите:

```sh
go install github.com/sergio-zerg/sberdisk-bridge/cmd/sberdisk-mcp@latest
```

Или запустите в Docker (образ для Linux amd64/arm64, stdio; cookie берётся из окружения — `-cookie-keyring` в контейнере не работает):

```json
{
  "mcpServers": {
    "sberdisk": {
      "command": "docker",
      "args": ["run", "-i", "--rm", "-e", "SBERDISK_COOKIE", "ghcr.io/sergio-zerg/sberdisk-mcp"],
      "env": { "SBERDISK_COOKIE": "<заголовок Cookie>" }
    }
  }
}
```

## Вход

Скопируйте заголовок запроса `Cookie` из браузера, где вы вошли в СберДиск (DevTools → Network → любой запрос к `apigw.sberdisk.ru` → Request Headers → Cookie), и:

- положите его в переменную окружения `SBERDISK_COOKIE`, или
- сохраните в файл, доступный только вам (`chmod 600`), и передайте `-cookie-file <путь>` — так cookie не попадёт в конфиг клиента;
- или войдите в приложении в трее [`sberdisk-tray`](desktop.ru.md) и передайте `-cookie-keyring`: сервер возьмёт сессию, которую приложение сохранило в системном хранилище секретов (на macOS — Связка ключей; при первом запуске macOS спросит доступ — выберите «Разрешать всегда»). В файл ничего не пишется.

Когда сессия истекает, инструменты возвращают ошибку с просьбой обновить cookie. Без сессии сервер всё равно запускается и показывает список инструментов, а каждый вызов просит войти — так клиент или каталог видит, что он умеет.

## Инструменты

| Инструмент | Что делает | Включён |
| --- | --- | --- |
| `about` | занятое место в байтах | всегда |
| `list` | файлы и папки в папке | всегда |
| `stat` | сведения об одном файле или папке | всегда |
| `read` | текстовый файл UTF-8; длинные обрезаются до `-max-read-bytes` | всегда |
| `upload` | новый файл из текста или base64; существующий не перезаписывает | кроме `-read-only` |
| `mkdir` | создать папку | кроме `-read-only` |
| `trash` | переместить в корзину (восстанавливается в веб-версии) | только с `-allow-destructive` |
| `rename` | переименовать на месте; СберДиск сохраняет расширение файла, поэтому новое имя с другим расширением отклоняется | только с `-allow-destructive` |

Пути — через `/`. Относительные пути отсчитываются от `-root`; за пределы `-root` выйти нельзя, саму корневую папку нельзя удалить или переименовать. У инструментов чтения — подсказка MCP `readOnlyHint`, у `trash` и `rename` — `destructiveHint`.

Пока нет: поиска, ссылок «поделиться», переноса и копирования — их формат запросов не проверен (см. [заметки об API](api.ru.md)).

## Флаги

| Флаг | По умолчанию | Значение |
| --- | --- | --- |
| `-root` | `/` | доступ только к этой папке и вложенным |
| `-cookie-file` | — | читать cookie из файла, если `SBERDISK_COOKIE` пуст |
| `-cookie-keyring` | выкл. | если cookie не задан иначе, взять сессию, которую `sberdisk-tray` сохранил в системном хранилище секретов; читается один раз при запуске — после повторного входа перезапустите клиент |
| `-read-only` | выкл. | только `about`, `list`, `stat`, `read` |
| `-allow-destructive` | выкл. | добавить `trash` и `rename` |
| `-max-read-bytes` | 1048576 | наибольший объём текста от `read` |
| `-max-upload-bytes` | 10485760 | наибольший файл для `upload` |
| `-version` | — | показать версию и выйти |

## Claude Desktop

Добавьте в `claude_desktop_config.json` (macOS: `~/Library/Application Support/Claude/`):

```json
{
  "mcpServers": {
    "sberdisk": {
      "command": "/Users/you/go/bin/sberdisk-mcp",
      "args": ["-cookie-file", "/Users/you/.config/sberdisk/cookie", "-root", "/AI"]
    }
  }
}
```

С приложением в трее — `"args": ["-cookie-keyring", "-root", "/AI"]`.

Перезапустите Claude Desktop. Начните с узкого `-root` и без `-allow-destructive`.

## Claude Code

```sh
claude mcp add sberdisk -- sberdisk-mcp -cookie-file ~/.config/sberdisk/cookie -root /AI
```

## Бережная нагрузка

Сервер использует лимит частоты ядра (4 запроса в секунду). Просите агента работать по папкам; обход всего диска медленный намеренно.
