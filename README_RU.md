# AppRestore

Возвращает на iPhone и iPad приложения, которые пропали из App Store. Установка идёт через Safari по Wi‑Fi, без кабеля.

## Как это работает
AppRestore состоит из серверной части и веб-интерфейса. Сервер запускается на компьютере (Windows, macOS, Linux) или прямо на iPhone через iSH, а интерфейс открывается в Safari на том iPhone, куда нужно установить приложения.

## Установка
**Windows:** скачайте архив для Windows из раздела Releases и запустите `apprestore.exe`. Или вставьте в PowerShell:
```
irm https://raw.githubusercontent.com/apprestore-ios/apprestore-web/main/install/windows.ps1 | iex
```

**macOS, Linux, iPhone (iSH), Android (Termux):**
```
u=https://raw.githubusercontent.com/apprestore-ios/apprestore-web/main/install/unix.sh; (curl -fsSL $u || wget -qO- $u) | sh
```
После установки запустите `~/.local/bin/apprestore`. В терминале появятся ссылка и QR-код — откройте их в Safari на iPhone.

## Работа
1. Войдите в Apple ID (при необходимости введите код 2FA).
2. В разделе «Каталог» выберите приложения и нажмите «Скачать». Можно также импортировать готовые `.ipa` в «Библиотеке».
3. В «Библиотеке» выберите приложения и нажмите «Раздать», выберите аккаунт Apple, который используется на iPhone.
4. Нажмите «Установить» и подтвердите установку в окне iOS. Не останавливайте сервер, пока передача не завершится.

## Публичный сервер
Запуск с флагом `--public` за обратным прокси с действующим https-сертификатом. Список параметров: `apprestore --help`.

## Лицензия
Apache License 2.0 — см. [LICENSE](LICENSE) и [NOTICE](NOTICE).
