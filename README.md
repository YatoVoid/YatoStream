<p align="center">
<img src="docs/images/ytanime-logo.png" alt="YatoStream logo" width="70px"/>
</p>

<h1 align="center"><b>YatoStream</b></h1>

<p align="center">
<img src="docs/images/screenshot-home.webp" alt="home screen" width="100%"/>
</p>

<p align="center">
<img src="docs/images/screenshot-setup.webp" alt="first run setup" width="49%"/>
<img src="docs/images/screenshot-settings.webp" alt="settings" width="49%"/>
</p>

## About

YatoStream is a media server with a web interface and desktop app for managing a local anime and manga library, streaming torrents, and reading manga.

> [!IMPORTANT]
> YatoStream does not provide, host, or distribute any media content. You are responsible for obtaining media through legal means and complying with the laws where you live.

## Features

* Web interface and desktop app for Windows, Linux, and macOS
* Companion mobile app for iOS and Android, or run the server directly on the phone
* AniList integration for lists, discovery, and progress tracking
* Library scanning that tolerates messy file and folder naming
* Torrent search, download, and direct streaming (qBittorrent, Transmission, Torbox, Real-Debrid, AllDebrid, Premiumize)
* Online streaming and manga reading through extensions
* Auto downloader with filters for tracking and grabbing new episodes
* Transcoding and direct play to any device with a browser
* External player support: MPV, VLC, MPC-HC on desktop, Outplayer and others on mobile
* Offline mode, playlists, custom themes

## Setup

You need Go 1.23 or newer and Node.js 18 or newer. Both have standard installers for Windows, macOS, and Linux:

* Go: https://go.dev/doc/install
* Node.js: https://nodejs.org/en/download

Clone the repository:

```bash
git clone https://github.com/YatoVoid/YatoStream.git
cd YatoStream
```

### Build the web interface

```bash
cd ytanime-web
npm install
npm run build
cd ..
```

This creates `ytanime-web/out`. Move its contents into a `web` folder at the repository root.

Linux and macOS:

```bash
rm -rf web && mkdir web && cp -r ytanime-web/out/. web/
```

Windows (PowerShell):

```powershell
Remove-Item -Recurse -Force web -ErrorAction SilentlyContinue
mkdir web
Copy-Item -Recurse ytanime-web/out/* web/
```

### Build the server

The server embeds the `web` folder, so build it after the step above.

Linux and macOS:

```bash
go build -o yatostream -trimpath -ldflags="-s -w"
```

Windows:

```powershell
go build -o yatostream.exe -trimpath -ldflags="-s -w"
```

### Run it

```bash
./yatostream --datadir <absolute-path-to-a-folder-you-own>
```

Windows:

```powershell
.\yatostream.exe --datadir <absolute-path-to-a-folder-you-own>
```

`--datadir` is where YatoStream keeps its database, cache, and settings. It must be an absolute path, and any writable folder works; it gets created automatically if it does not exist yet. Leave the flag out and it falls back to a default location under your user profile.

Do not run YatoStream with `sudo` and do not point `--datadir` at a path you need root to write to. YatoStream launches your media player (mpv, etc.) as its own user, so if the server runs as root, the player runs as root too, and it will not have access to your desktop session, audio server (PipeWire/PulseAudio), or Bluetooth devices, so audio and playback will silently misbehave. Always run it as your normal user with a datadir you already own.

The default address is `http://127.0.0.1:43211`, printed on startup, open it in a browser. Change it with `--host` and `--port`, or the `SEANIME_SERVER_HOST` and `SEANIME_SERVER_PORT` environment variables. After the first run it can also be changed in `config.toml` inside the data folder.

## Using it

The first time you open the app, it walks you through picking a library folder, connecting AniList if you want list syncing, and choosing a media player. Torrent search and streaming are already configured: several torrent provider extensions install themselves automatically the first time the server runs, so there is nothing to add manually. Online streaming provider extensions install automatically too, turn on "Online Streaming" during setup, or later in Settings, to use them.

Point the library folder at wherever your anime files live and let it scan. Everything else is driven from the web UI after that.

The desktop app (YatoStream Denshi) wraps the same server in an Electron shell with a built-in MPV player. It is built separately; see `ytanime-denshi/README.md`. The mobile app and mobile server live under `mobile/`.

For contributor-oriented build details, hot reload, and the codebase layout, see `DEVELOPMENT_AND_BUILD.md`.

## Not planned

* Built-in support for other trackers such as MyAnimeList, Trakt, or SIMKL
* Built-in support for other media players
* Built-in localization

## Tech stack

* Server: [Go](https://go.dev/)
* Frontend: [React](https://reactjs.org/), [Rsbuild/Rspack](https://rsbuild.rs/), [Tanstack Router](https://tanstack.com/router)
* Desktop app: [Electron](https://www.electronjs.org/)
