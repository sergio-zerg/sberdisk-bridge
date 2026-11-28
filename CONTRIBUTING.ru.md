[English](CONTRIBUTING.md) | **Русский**

# Как участвовать

Спасибо, что нашли время. Это небольшой неофициальный проект; ошибки, идеи и pull request'ы — приветствуются.

- **Ошибки и пожелания** — [Issues](https://github.com/sergio-zerg/sberdisk-bridge/issues/new/choose) (формы спросят нужное).
- **Вопросы, идеи, как вы пользуетесь** — [Обсуждения](https://github.com/sergio-zerg/sberdisk-bridge/discussions).
- **Уязвимости** — никогда публично, см. [SECURITY.ru.md](SECURITY.ru.md).

## Никогда не передавайте сессию

`SBERDISK_COOKIE` и запись `sberdisk-bridge` в Связке ключей дают полный доступ к аккаунту СберДиска. Не вставляйте их
в issue, pull request, журналы, тестовые данные и коммиты. Тесты по умолчанию идут против имитации сервиса в памяти
(`internal/fakedisk`); всё живое — только по явному флагу (см. ниже).

## Устройство

В репозитории три Go-модуля:

| Модуль | Что | Путь |
| --- | --- | --- |
| `github.com/sergio-zerg/sberdisk-bridge` | библиотека `pkg/sberdisk`, утилита `cmd/sberdisk`, MCP-сервер `cmd/sberdisk-mcp`, имитация сервиса `internal/fakedisk` | `/` |
| `…/rclone` | модуль rclone и `rclone-sberdisk` | `rclone/` |
| `…/desktop` | приложение в строке меню `sberdisk-tray` (Wails v3) | `desktop/` |

Go 1.26 или новее. Приложению на macOS нужны Xcode command line tools (cgo, WebKit); под Windows собирается без cgo.

## Сборка и тесты

```sh
make test lint                    # корневой модуль: тесты с -race, golangci-lint
(cd rclone && go test -race ./...)  # fstests rclone на имитации, напрямую и через crypt
(cd desktop && go test -race ./...) # приложение
./scripts/check-docs-i18n.sh      # у каждого документа есть английская и русская версии
```

CI делает то же на Linux, macOS и Windows, плюс golangci-lint, govulncheck и проверку документов.

### Живые тесты (только явно)

Только на своём аккаунте, в тестовой папке, без лишней нагрузки:

- rclone: `RCLONE_TEST_REAL=1` и настроенный remote `TestSberDisk:` (и `TestSberDiskCrypt:` для crypt) — см. [docs/rclone.ru.md](docs/rclone.ru.md).
- подключение диска в приложении: `SBERDISK_LIVE_MOUNT=1` и `SBERDISK_COOKIE` в окружении.

Напишите в pull request, что и когда проверяли вживую: API сервиса не документирован и меняется без предупреждения.

## Pull request'ы

- Одна тема на pull request; тесты на новое поведение; `make lint` без замечаний.
- Заголовки коммитов в стиле [Conventional Commits](https://www.conventionalcommits.org): `feat:`, `fix:`, `docs:`, `ci:`, `build(deps):` — из них собираются заметки к выпуску.
- **Документы на двух языках.** У каждого `*.md` есть пара `*.ru.md` (и наоборот); проверяет `scripts/check-docs-i18n.sh`. Заметные пользователю изменения — в [CHANGELOG.ru.md](CHANGELOG.ru.md), раздел «Не выпущено».
- Запросы — только на `*.sberdisk.ru`; никакой телеметрии и других адресов.
- Сливает сопровождающий после зелёного CI.

## Лицензия

Отправляя изменения, вы соглашаетесь, что они распространяются по [лицензии MIT](LICENSE).
