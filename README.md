# AppRestore

Brings apps that disappeared from the App Store back to your iPhone and iPad — installed from Safari over Wi‑Fi, no cable needed.

Run the server on Windows, macOS, Linux, iPhone/iPad (iSH) or Android (Termux), then open the printed link in Safari on the target device.

- Windows: `irm https://raw.githubusercontent.com/apprestore-ios/apprestore-web/main/install/windows.ps1 | iex`
- Unix / iSH / Termux: `u=https://raw.githubusercontent.com/apprestore-ios/apprestore-web/main/install/unix.sh; (curl -fsSL $u || wget -qO- $u) | sh`

Run `apprestore --help` for options. Russian guide: [README_RU.md](README_RU.md).

License: Apache 2.0 — see [LICENSE](LICENSE) and [NOTICE](NOTICE).
