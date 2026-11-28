[English](README.md) | **Русский**

<p align="center"><img src="docs/cover.png" alt="sberdisk-bridge" width="100%"></p>

[![CI](https://github.com/sergio-zerg/sberdisk-bridge/actions/workflows/ci.yml/badge.svg)](https://github.com/sergio-zerg/sberdisk-bridge/actions/workflows/ci.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/sergio-zerg/sberdisk-bridge.svg)](https://pkg.go.dev/github.com/sergio-zerg/sberdisk-bridge)
[![Go Report Card](https://goreportcard.com/badge/github.com/sergio-zerg/sberdisk-bridge)](https://goreportcard.com/report/github.com/sergio-zerg/sberdisk-bridge)
![Go](https://img.shields.io/badge/Go-1.26+-00ADD8?logo=go&logoColor=white)
[![License: MIT](https://img.shields.io/badge/License-MIT-green.svg)](LICENSE)
![Status](https://img.shields.io/badge/status-alpha-orange)

# sberdisk-bridge

**Сайт:** [sergio-zerg.github.io/sberdisk-bridge](https://sergio-zerg.github.io/sberdisk-bridge/index.ru.html) · **Приложение для Mac:** [скачать](https://github.com/sergio-zerg/sberdisk-bridge/releases/latest/download/SberDisk-Bridge-macos.zip) ([как открыть](docs/desktop.ru.md#скачать-macos))

**Неофициальный** набор инструментов на Go для [СберДиска](https://sberdisk.ru): библиотека-клиент, консольная утилита, MCP-сервер для ИИ-агентов, модуль для rclone и первая версия приложения в трее.

> **Проект не связан со Сбербанком и оператором сервиса СберДиск.** Он использует тот же недокументированный веб-API, что и официальное веб-приложение. API может измениться в любой момент без предупреждения. Используйте на свой риск.

## Состояние

| Часть | Состояние |
| --- | --- |
| `pkg/sberdisk` — библиотека-клиент на Go | ✅ список, информация о файле, скачивание, загрузка, папки, переименование, перенос, копирование, корзина, занятое место |
| `cmd/sberdisk` — консольная утилита | ✅ about, ls, get, put, mkdir, trash |
| `cmd/sberdisk-mcp` — MCP-сервер для ИИ-агентов | ✅ about, list, stat, read, upload, mkdir; trash и rename — по флагу — [инструкция](docs/mcp.ru.md) |
| `rclone/` — модуль rclone + `rclone-sberdisk` | ✅ проходит `fstests` rclone (напрямую и через `crypt`) на имитации и на живом сервисе — [инструкция](docs/rclone.ru.md) |
| `desktop/` — приложение в трее `sberdisk-tray` | 🚧 v0.5: вход в окне приложения (macOS), диск как папка (`~/SberDisk`) с состоянием загрузок, приложение для macOS без подписи, запуск при входе — [инструкция](docs/desktop.ru.md) |

Подробнее — [роадмап](ROADMAP.ru.md).

## Архитектура

```
                 ┌──────────────────────┐
                 │  pkg/sberdisk (ядро) │  HTTP-клиент, лимит запросов, ошибки
                 └──────────┬───────────┘
        ┌──────────────┬────┴─────────┬──────────────────┐
   cmd/sberdisk   cmd/sberdisk-mcp   модуль rclone      приложение в трее
   (утилита)      (ИИ-агенты)       (синхронизация,     (статус, диск как
                                     шифрование, папка)  папка, настройки)
```

## Быстрый старт

```sh
brew install --cask sergio-zerg/tap/sberdisk   # macOS: sberdisk и sberdisk-mcp
# или скачайте архив для Linux, macOS или Windows: https://github.com/sergio-zerg/sberdisk-bridge/releases/latest
# или соберите: go install github.com/sergio-zerg/sberdisk-bridge/cmd/sberdisk@latest

# Скопируйте заголовок запроса Cookie из браузера, где вы вошли в СберДиск:
# DevTools → Network → любой запрос к apigw.sberdisk.ru → Request Headers → Cookie
export SBERDISK_COOKIE='...'

sberdisk about
sberdisk ls /
sberdisk put ./notes.txt /backup/notes.txt
sberdisk get /backup/notes.txt ./notes-copy.txt
```

### MCP-сервер для ИИ-агентов

```sh
go install github.com/sergio-zerg/sberdisk-bridge/cmd/sberdisk-mcp@latest
claude mcp add sberdisk -- sberdisk-mcp -cookie-file ~/.config/sberdisk/cookie -root /AI
```

Подключение к Claude Desktop, Cursor и другим, инструменты и флаги — [docs/mcp.ru.md](docs/mcp.ru.md).

### Библиотека

```go
c, err := sberdisk.New(os.Getenv("SBERDISK_COOKIE"))
if err != nil {
	return err
}

items, err := c.List(ctx, "/photos")
```

## Принципы

- **Только локально.** Cookie сессии и файлы не покидают ваш компьютер. Облачного сервиса нет.
- **Без паролей.** Авторизация — ваша сессия в браузере.
- **Бережно к сервису.** Не больше 4 запросов в секунду по умолчанию; никакой массовой раздачи.
- **Безопасные настройки по умолчанию.** Удаление переносит в корзину (сервис хранит её 30 дней).

## Известные ограничения

- Файл загружается одним запросом: докачки в сервисе нет, прерванная загрузка начинается заново.
- Время жизни сессии не документировано; когда cookie истечёт, придёт ошибка `ErrUnauthorized`.

## Разработка

```sh
make test    # тесты с детектором гонок
make lint    # golangci-lint
make build   # бинарники в bin/
```

Заметки по API: [docs/api.ru.md](docs/api.ru.md). MCP-сервер: [docs/mcp.ru.md](docs/mcp.ru.md). Модуль rclone: [docs/rclone.ru.md](docs/rclone.ru.md). Приложение в трее: [docs/desktop.ru.md](docs/desktop.ru.md).

## Идеи и ошибки

[Предложить доработку или сообщить об ошибке](https://github.com/sergio-zerg/sberdisk-bridge/issues/new/choose) · [Вопросы и идеи](https://github.com/sergio-zerg/sberdisk-bridge/discussions) · [Роадмап](ROADMAP.ru.md)

## Поддержать проект

sberdisk-bridge развивается в свободное время. Если проект вам полезен, можно поддержать его донатом — любая сумма, картой или через СБП:

[![Поддержать через CloudTips](https://img.shields.io/badge/Поддержать-CloudTips-2D8CFF)](https://pay.cloudtips.ru/p/83b10dca)

Звезда ⭐ на GitHub тоже очень помогает.

## Лицензия

[MIT](LICENSE)
