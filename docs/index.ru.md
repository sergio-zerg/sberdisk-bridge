---
title: sberdisk-bridge — СберДиск как папка на Маке
description: Неофициальные инструменты с открытым кодом для СберДиска — приложение в строке меню macOS, модуль rclone с шифрованием, MCP-сервер для ИИ-агентов и библиотека на Go.
hero: true
---

<section class="hero">
  <div>
    <h1>Ваш СберДиск — как обычная папка</h1>
    <p class="lead">Неофициальные инструменты с открытым кодом: приложение в строке меню macOS, модуль rclone с шифрованием, MCP-сервер для ИИ-агентов и библиотека на Go.</p>
    <div class="actions">
      <a class="btn primary" href="https://github.com/sergio-zerg/sberdisk-bridge/releases/latest/download/SberDisk-Bridge-macos.zip">Скачать для macOS</a>
      <a class="btn" href="#install">Как установить</a>
      <a class="btn" href="https://github.com/sergio-zerg/sberdisk-bridge">Код на GitHub</a>
    </div>
    <span class="badge">альфа · не связано со Сбербанком</span>
  </div>
  <img src="{{ '/cover.png' | relative_url }}" alt="sberdisk-bridge" width="1280" height="640">
</section>

## Что внутри

<div class="cards">
  <div class="card">
    <div class="tag">macOS</div>
    <h3>Приложение в строке меню</h3>
    <p>Войдите на сайте СберДиска в окне приложения и нажмите «Открыть СберДиск»: диск появится в Finder как папка <code>~/SberDisk</code>. Перетащили файлы — меню покажет «Загружаю…», а потом «Все файлы на СберДиске ✓».</p>
    <a href="{{ '/desktop.ru.html' | relative_url }}">Подробнее →</a>
  </div>
  <div class="card">
    <div class="tag">rclone</div>
    <h3>Синхронизация и шифрование</h3>
    <p>Модуль для rclone: <code>sync</code>, <code>copy</code>, <code>mount</code> и шифрование <code>crypt</code>. Проходит штатный набор тестов rclone на живом сервисе.</p>
    <a href="{{ '/rclone.ru.html' | relative_url }}">Подробнее →</a>
  </div>
  <div class="card">
    <div class="tag">ИИ-агенты</div>
    <h3>MCP-сервер</h3>
    <p>Claude, Cursor и другие MCP-клиенты читают файлы, загружают и создают папки на вашем СберДиске. Удаление и переименование — только если вы включили их флагом.</p>
    <a href="{{ '/mcp.ru.html' | relative_url }}">Подробнее →</a>
  </div>
  <div class="card">
    <div class="tag">Go</div>
    <h3>Утилита и библиотека</h3>
    <p><code>sberdisk ls / get / put / mkdir / trash</code> в терминале и пакет <code>pkg/sberdisk</code> для своих программ.</p>
    <a href="{{ '/api.ru.html' | relative_url }}">Заметки по API →</a>
  </div>
</div>

## Принципы

<div class="principles">
  <div><strong>Только на вашем компьютере</strong>Сессия и файлы не уходят никуда, кроме самого СберДиска. Своего облака у проекта нет.</div>
  <div><strong>Без паролей</strong>Вы входите на сайте СберДиска сами. Приложение хранит только сессию — в Связке ключей.</div>
  <div><strong>Бережно к сервису</strong>Не больше 4 запросов в секунду, проверка места — раз в 10 минут.</div>
  <div><strong>Безопасно по умолчанию</strong>Удаление переносит в корзину СберДиска, она хранит файлы 30 дней.</div>
</div>

## Как установить {#install}

**Приложение в строке меню (macOS):** [скачайте SberDisk-Bridge-macos.zip](https://github.com/sergio-zerg/sberdisk-bridge/releases/latest/download/SberDisk-Bridge-macos.zip) (Apple Silicon и Intel, macOS 12+), распакуйте и перенесите в «Программы». Приложение не подписано Apple: при первом запуске macOS его остановит — откройте **Системные настройки → Конфиденциальность и безопасность** и нажмите **«Всё равно открыть»**. Это нужно один раз.

Или соберите сами — нужен [Go 1.26+](https://go.dev/dl/) и Xcode Command Line Tools (`xcode-select --install`):

```sh
git clone https://github.com/sergio-zerg/sberdisk-bridge
cd sberdisk-bridge/desktop
scripts/bundle-macos.sh                       # → dist/SberDisk Bridge.app
cp -R "dist/SberDisk Bridge.app" ~/Applications/
open ~/Applications/"SberDisk Bridge.app"
```

<ol class="steps">
  <li>В строке меню появится значок папки с облаком. Нажмите его → «Войти в СберДиск…» и войдите на сайте.</li>
  <li>«Открыть СберДиск» — диск откроется в Finder как папка. Значок станет ярким.</li>
  <li>Работайте с файлами как обычно. «Отключить СберДиск» подождёт, пока всё загрузится.</li>
</ol>

Собранное на вашем Маке запускается сразу.

**MCP-сервер и утилита:**

```sh
brew install --cask sergio-zerg/tap/sberdisk            # macOS: sberdisk и sberdisk-mcp
brew install --cask sergio-zerg/tap/rclone-sberdisk     # macOS: rclone с модулем СберДиска
```

Linux и Windows: архивы в [последнем выпуске](https://github.com/sergio-zerg/sberdisk-bridge/releases/latest). Или соберите на Go:

```sh
go install github.com/sergio-zerg/sberdisk-bridge/cmd/sberdisk-mcp@latest
go install github.com/sergio-zerg/sberdisk-bridge/cmd/sberdisk@latest
```

Как подключить к Claude Desktop, Cursor и другим — в [инструкции по MCP](mcp.ru.md). Модуль rclone — в [инструкции по rclone](rclone.ru.md).

## Ограничения

- Альфа-версия. Сервис не публикует API, и он может измениться без предупреждения.
- Вход в приложении пока только на macOS; на Windows и Linux работают rclone, MCP-сервер и утилита.
- Файл загружается целиком одним запросом: докачки у сервиса нет.

Нашли ошибку или есть идея — [напишите в Issues](https://github.com/sergio-zerg/sberdisk-bridge/issues/new/choose). [Роадмап](https://github.com/sergio-zerg/sberdisk-bridge/blob/main/ROADMAP.ru.md).
