<picture>
  <source media="(prefers-color-scheme: dark)" srcset="assets/brand/notice-en-dark.png">
  <img alt="For study and discussion only. Please delete it within 24 hours of downloading. Unofficial client" src="assets/brand/notice-en-light.png" width="100%">
</picture>

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="assets/brand/banner-en-dark.png">
  <img alt="DuckEase Music: an unofficial desktop music client in native Go, shown with its square duck app icon and a now-playing card" src="assets/brand/banner-en-light.png">
</picture>

<p>
  <a href="https://github.com/yuanruoyu515/duckease-music/releases/latest"><img alt="Latest release" src="https://img.shields.io/github/v/release/yuanruoyu515/duckease-music?label=release&color=D63A32"></a>
  <img alt="macOS 13 or later" src="https://img.shields.io/badge/macOS-13%2B-18181B?logo=apple&logoColor=white">
  <img alt="Verified on Apple Silicon" src="https://img.shields.io/badge/Apple_Silicon-verified-18181B">
  <img alt="Native Go interface, no WebView" src="https://img.shields.io/badge/Go-native_UI-D63A32?logo=go&logoColor=white">
  <a href="docs/MCP.md"><img alt="Built-in MCP server" src="https://img.shields.io/badge/MCP-built_in-D63A32"></a>
  <a href="LICENSE"><img alt="AGPL-3.0 license" src="https://img.shields.io/badge/license-AGPL--3.0-18181B"></a>
  <a href="https://linux.do"><img alt="LINUX DO community" src="https://img.shields.io/badge/LINUX-DO-FFB003.svg?logo=data:image/svg%2bxml;base64,DQo8c3ZnIHhtbG5zPSJodHRwOi8vd3d3LnczLm9yZy8yMDAwL3N2ZyIgd2lkdGg9IjEwMCIgaGVpZ2h0PSIxMDAiPjxwYXRoIGQ9Ik00Ni44Mi0uMDU1aDYuMjVxMjMuOTY5IDIuMDYyIDM4IDIxLjQyNmM1LjI1OCA3LjY3NiA4LjIxNSAxNi4xNTYgOC44NzUgMjUuNDV2Ni4yNXEtMi4wNjQgMjMuOTY4LTIxLjQzIDM4LTExLjUxMiA3Ljg4NS0yNS40NDUgOC44NzRoLTYuMjVxLTIzLjk3LTIuMDY0LTM4LjAwNC0yMS40M1EuOTcxIDY3LjA1Ni0uMDU0IDUzLjE4di02LjQ3M0MxLjM2MiAzMC43ODEgOC41MDMgMTguMTQ4IDIxLjM3IDguODE3IDI5LjA0NyAzLjU2MiAzNy41MjcuNjA0IDQ2LjgyMS0uMDU2IiBzdHlsZT0ic3Ryb2tlOm5vbmU7ZmlsbC1ydWxlOmV2ZW5vZGQ7ZmlsbDojZWNlY2VjO2ZpbGwtb3BhY2l0eToxIi8+PHBhdGggZD0iTTQ3LjI2NiAyLjk1N3EyMi41My0uNjUgMzcuNzc3IDE1LjczOGE0OS43IDQ5LjcgMCAwIDEgNi44NjcgMTAuMTU3cS00MS45NjQuMjIyLTgzLjkzIDAgOS43NS0xOC42MTYgMzAuMDI0LTI0LjM4N2E2MSA2MSAwIDAgMSA5LjI2Mi0xLjUwOCIgc3R5bGU9InN0cm9rZTpub25lO2ZpbGwtcnVsZTpldmVub2RkO2ZpbGw6IzE5MTkxOTtmaWxsLW9wYWNpdHk6MSIvPjxwYXRoIGQ9Ik03Ljk4IDcwLjkyNmMyNy45NzctLjAzNSA1NS45NTQgMCA4My45My4xMTNRODMuNDI2IDg3LjQ3MyA2Ni4xMyA5NC4wODZxLTE4LjgxIDYuNTQ0LTM2LjgzMi0xLjg5OC0xNC4yMDMtNy4wOS0yMS4zMTctMjEuMjYyIiBzdHlsZT0ic3Ryb2tlOm5vbmU7ZmlsbC1ydWxlOmV2ZW5vZGQ7ZmlsbDojZjlhZjAwO2ZpbGwtb3BhY2l0eToxIi8+PC9zdmc+"></a>
  <a href="https://www.threads.com/@realtimyry"><img alt="Threads @realtimyry" src="https://img.shields.io/badge/Threads-@realtimyry-18181B?logo=threads&logoColor=white"></a>
</p>

[简体中文](README.md) · **English** · [Disclaimer / 免责声明](DISCLAIMER.md) · [Privacy / 隐私说明](PRIVACY.md)

<img alt="The DuckEase app icon" src="assets/brand/app-icon.png" width="112" align="right">

**DuckEase Music is a Mac client for NetEase Cloud Music, and only for NetEase.** It is built on [MyGo 云音乐](https://github.com/egoist/mygo-cloudmusic) (MyGo Cloud Music), egoist's NetEase-only client with a native Go interface.

MyGo 云音乐 stopped in November 2026, and its author turned the same code into [MyGo Music](https://github.com/egoist/mygo-music): a general player for local files that gets its sources from plugins, NetEase being one of them. DuckEase does the opposite: it handles NetEase alone, with no plugin layer. QR sign-in, daily picks, personal FM, heartbeat mode, podcasts and comments are built in, and the request pacing is tuned to NetEase's risk control. On top of that I added two things I wanted: an AI agent that can sort out my playlists, and a way to listen to my Spotify playlists through NetEase.

DuckEase is an independent project. Its direction carries on from MyGo 云音乐, which has stopped, while the layers underneath follow upstream projects that are still maintained: the [MyGo](https://github.com/egoist/mygo) UI framework and MyGo Music are both maintained, and framework upgrades and player and lyric fixes keep coming across.

The original app and most of the code underneath are the work of **egoist and the upstream contributors**. The source came from [LeslieYon's mirror](https://github.com/LeslieYon/mygo-cloudmusic). DuckEase is my own project and claims no official handover, authorization or endorsement.

> [!IMPORTANT]
> **Unofficial client, maintained in my spare time.** No affiliation with NetEase Cloud Music, NetEase, Spotify, or the original author. Playback still depends on your account, subscription, region, and the platform's response. Read the [disclaimer](DISCLAIMER.md) before signing in. It does not grant music rights or remove legal obligations.

<table>
  <tr>
    <td width="33%" valign="top"><img src="assets/icons/music.svg" width="22" height="22"> <b>NetEase only</b><br>No plugins, no general-purpose player: NetEase features live in the app itself. A native Go interface with no WebView, using 191 MB of memory on my Mac.</td>
    <td width="33%" valign="top"><img src="assets/icons/lyrics.svg" width="22" height="22"> <b>Playlists by AI agent</b><br>The app is its own MCP server. Agents such as Codex and Claude Code can read playlists, match songs in bulk, dedupe, and build new ones.</td>
    <td width="33%" valign="top"><img src="assets/icons/duck.svg" width="22" height="22"> <b>Syncing with Spotify</b><br>Your Spotify playlists sit in the sidebar and play from NetEase matches; copy, link and sync playlists either way, and edit them here. <a href="#syncing-with-spotify">How</a></td>
  </tr>
</table>

## Let an AI agent manage your playlists

Tidying playlists takes hundreds of clicks, which is a job for an agent. The DuckEase Music binary carries an MCP server: `DuckEase Music mcp` opens no window and speaks MCP over stdio, using the NetEase login the app keeps in the Keychain. Sign in with the app first.

**Connecting**: click your avatar at the bottom left and choose 连接 AI Agent… (Connect AI Agent). Codex, Claude Code, Claude Desktop, and Cursor connect or disconnect in one click, or you can copy the configuration and add it yourself. For any other AI tool, click 复制给 Agent 的话 (copy a message for the agent) and paste it in; the agent sets itself up. One-click setup only adds or replaces the entry named `duckease` and saves a `.duckease-backup` beside the file first.

<p align="center"><picture><source media="(prefers-color-scheme: dark)" srcset="assets/screenshots/agents-dark.png"><img alt="The Connect AI Agent dialog: one row each for Codex, Claude Code, Claude Desktop and Cursor, Claude Code marked connected, and the copy-a-message button at the bottom" src="assets/screenshots/agents-light.png"></picture></p>

Then just ask, say, "remove the duplicates from these playlists" or "make a playlist from this list of songs". The tools it gets:

| For | Tools |
|---|---|
| Reading | `playlists` lists your playlists, `playlist` reads one (with an optional keyword filter), `search` searches songs |
| Finding | `match` takes up to 100 "title - artist" lines and returns the closest NetEase song and a score for each; `duplicates` finds repeated songs |
| Changing | `create_playlist`, `add_songs`, `remove_songs`, `rename_playlist`, `delete_playlist`, `like_songs` |
| Spotify | read Spotify playlists and Liked Songs, search, add and remove songs, copy either way, sync linked playlists, correct a wrong match ([Syncing with Spotify](#syncing-with-spotify)) |

Only playlists you created can be changed. Saved playlists by others are read-only, and your liked songs can't be renamed or deleted.

**Fewer tokens**: replies are tab-separated text with a header row, one song per line, much shorter than the same content in JSON. Long playlists can be read in slices, a whole list imports with a single `match` call, and playlist links or Spotify share links work as ids. Playlists that were read stay cached for a minute.

**Risk control**: the app and the MCP server are separate processes that share one pacing record. Playlist edits and searches are spaced at least 400 ms apart. After any `-460`, edits and searches pause for a while; another refusal doubles the wait, up to 15 minutes. When NetEase answers a search with 405 (too often), searching slows down for a while and then carries on. Errors returned to the agent say how long to wait so it doesn't retry early.

On the first call, the Keychain may ask whether DuckEase Music can read its login; choose Always Allow. Ad hoc signatures change with every build, so a new version may ask again. Manual setup, the full tool list, and per-call limits are in [docs/MCP.md](docs/MCP.md) (Chinese).

## Syncing with Spotify

DuckEase Music connects Spotify and NetEase: your Spotify playlists sit in the sidebar and play from NetEase matches, playlists can be copied, linked and synced either way, and Spotify playlists can be edited right here.

> **Spotify audio is not played here.** Spotify's API provides no audio, so only songs that NetEase (or the fallback source, if on) has will play; songs without a match are listed at the bottom of the page. This project has no affiliation with Spotify.

<table>
  <tr>
    <td width="50%" valign="top"><b>A Spotify playlist</b><br>Matched songs play right away; the ones NetEase lacks are listed at the bottom. A linked playlist names its NetEase partner and the last sync.<br><br><picture><source media="(prefers-color-scheme: dark)" srcset="assets/screenshots/spotify-dark.png"><img alt="The Spotify playlist 公路旅行: NetEase has 6 of its 8 songs, it is linked to the NetEase playlist 通勤路上, and Spotify Liked Songs tops the sidebar" src="assets/screenshots/spotify-light.png"></picture></td>
    <td width="50%" valign="top"><b>Match by hand</b><br>Click a song that wasn't found and search NetEase for it; the one you pick is kept as its match, for syncs too.<br><br><picture><source media="(prefers-color-scheme: dark)" srcset="assets/screenshots/spotify-match-dark.png"><img alt="The manual match dialog: a search for Late Night Drive Demo Band with two NetEase results, one with the alias 深夜开车 and one Live" src="assets/screenshots/spotify-match-light.png"></picture></td>
  </tr>
  <tr>
    <td width="50%" valign="top"><b>Link a playlist you have</b><br>Copy a Spotify playlist into a new NetEase one, or attach it to one you already have, both ways if you like.<br><br><picture><source media="(prefers-color-scheme: dark)" srcset="assets/screenshots/spotify-link-dark.png"><img alt="The dialog bringing 下雨天听的歌 to NetEase, linking the existing playlist 睡前听 with two-way sync ticked" src="assets/screenshots/spotify-link-light.png"></picture></td>
    <td width="50%" valign="top"><b>Connect step by step</b><br>The settings walk through each step, copy the redirect URI for you, and warn when a Client ID has the wrong length.<br><br><picture><source media="(prefers-color-scheme: dark)" srcset="assets/screenshots/spotify-connect-dark.png"><img alt="The Spotify connection guide in the settings: five numbered steps and a field for the Client ID" src="assets/screenshots/spotify-connect-light.png"></picture></td>
  </tr>
</table>

**Connecting** takes a Spotify developer app of your own, free and about three minutes: create one in the [Developer Dashboard](https://developer.spotify.com/dashboard) with the redirect URI `http://127.0.0.1:43821/callback` and Web API ticked, paste its Client ID under Settings → Spotify, and click 连接 (Connect). Login uses PKCE, needs no client secret, and keeps its tokens in the Keychain. Under Spotify's rules since 2026, **the app's owner needs Premium**, and up to five other users can be added in its User Management. If you connected before 0.1.25-duckease.8, click 重新连接 (Reconnect) once to allow Liked Songs.

| | |
|---|---|
| **See** | Your Spotify playlists in the sidebar, Spotify Liked Songs on top; choose which show. Playlists of others are read off their public page, first 100 songs only; private ones can't be read |
| **Play** | Each song is found on NetEase by title, artist and duration, NetEase's artist aliases included; a same-titled song by another artist counts only if the duration matches too, so covers aren't taken for originals |
| **Edit** | Create, rename, describe and delete Spotify playlists; add any song from its menu, remove from the playlist page. Adding to Liked Songs likes a song |
| **Match** | Click a song not found to match it by hand; fix a wrong match from its menu. Songs left alone stay at the bottom |
| **Move** | Copy a Spotify playlist to NetEase under a name you choose (NetEase refuses some; just change it), or link one you have, 我喜欢的音乐 included. NetEase playlists copy to Spotify from their ⋯ menu |
| **Sync** | Linked playlists sync one way or both |
| **Heart** | Settings → 播放 → 点红心时同时添加到 adds a hearted song to a NetEase or Spotify playlist of your choice. The sort menu can list only the songs not yet hearted |

**How syncing counts**: it **only adds**, so a song removed on one side isn't removed on the other; songs you removed since the last sync aren't added back; it finds every song before adding any, in order, so a sync cut short adds nothing; and two versions of one song (a remaster on Spotify, say) aren't each added to the other side.

**No searching on every open**: a playlist page shows what it read last time, offline and across restarts. 更新 (Update) reads Spotify again and looks on NetEase for songs not found yet, one search every 0.8 seconds to stay clear of NetEase's risk control; it keeps going when you leave the page, with a percentage in the sidebar. Matches are kept in `crossplay.json`; songs not found are tried again after 7 days.

AI agents can do all this too, through MCP tools such as `spotify_playlists`, `spotify_search`, `spotify_add_songs`, `sync_playlist` and `fix_match`; the playlist id `liked` is Spotify Liked Songs. Details, limits and code are in [docs/SPOTIFY.md](docs/SPOTIFY.md) (Chinese).

## A look inside

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="assets/screenshots/home-dark.png">
  <img alt="DuckEase home in light mode: the daily recommendations card, locally drawn playlist covers, and the sidebar with your own and saved playlists" src="assets/screenshots/home-light.png">
</picture>

These are offscreen renders of the app's actual Go views, using invented songs, original demo lyrics, and locally drawn artwork. They contain no personal account data and do not demonstrate live streaming or an available music catalog. [Reproduce the screenshots](docs/SCREENSHOTS.md). The interface is in Chinese.

### Now Playing

<table>
  <tr>
    <td width="50%" valign="top"><b>Now Playing</b><br>Cover, controls, and scrolling lyrics with translations on one page; tilt the cover with the pointer, or fling it to change songs. A song from the fallback source is marked under the progress bar with the quality it served.<br><br><picture><source media="(prefers-color-scheme: dark)" srcset="assets/screenshots/now-playing-dark.png"><img alt="Now Playing with an orange demo sleeve, scrolling Chinese demo lyrics, and fallback and lossless badges under the progress bar" src="assets/screenshots/now-playing-light.png"></picture></td>
    <td width="50%" valign="top"><b>Fog backdrop</b><br>An experiment: the backdrop turns into fog in the cover's colors that swells with the bass. Turn it on under Settings → 实验性功能.<br><br><picture><source media="(prefers-color-scheme: dark)" srcset="assets/screenshots/fog-dark.png"><img alt="Now Playing with the fog backdrop in the cover's colors, with drifting specks of light" src="assets/screenshots/fog-light.png"></picture></td>
  </tr>
</table>

The lyric stage sets the current line on its own, following each word as it is sung, in three styles:

<table>
  <tr>
    <td width="33%" valign="top"><b>流光</b><br>Words light up one by one, line after line.<br><br><picture><source media="(prefers-color-scheme: dark)" srcset="assets/screenshots/stage-dark.png"><img alt="The lyric stage's 流光 style lighting up a demo line word by word" src="assets/screenshots/stage-light.png"></picture></td>
    <td width="33%" valign="top"><b>云阶</b><br>Words step up and down a stair, the one sung glowing.<br><br><picture><source media="(prefers-color-scheme: dark)" srcset="assets/screenshots/stage-partita-dark.png"><img alt="The lyric stage's 云阶 style with demo lyrics set on steps and the sung word glowing" src="assets/screenshots/stage-partita-light.png"></picture></td>
    <td width="33%" valign="top"><b>倾诉</b><br>Large, centered, one line after another.<br><br><picture><source media="(prefers-color-scheme: dark)" srcset="assets/screenshots/stage-tilt-dark.png"><img alt="The lyric stage's 倾诉 style with two large centered lines" src="assets/screenshots/stage-tilt-light.png"></picture></td>
  </tr>
</table>

<table>
  <tr>
    <td width="50%" valign="top"><b>Pick a song</b><br>The queue laid out as a row of covers: drag through it, click one to play it.<br><br><picture><source media="(prefers-color-scheme: dark)" srcset="assets/screenshots/wall-dark.png"><img alt="The song picker, a row of the queue's covers under the song playing" src="assets/screenshots/wall-light.png"></picture></td>
    <td width="50%" valign="top"><b>Queue</b><br>What plays next; click a song to jump to it.<br><br><picture><source media="(prefers-color-scheme: dark)" srcset="assets/screenshots/queue-dark.png"><img alt="The queue pane listing the demo songs that play next" src="assets/screenshots/queue-light.png"></picture></td>
  </tr>
</table>

### Songs and playlists

<table>
  <tr>
    <td width="50%" valign="top"><b>Daily recommendations</b><br>Renewed at 6:00 Beijing time, even if the window stays open overnight.<br><br><picture><source media="(prefers-color-scheme: dark)" srcset="assets/screenshots/daily-dark.png"><img alt="The daily recommendations page with a calendar-style cover and the list of demo songs" src="assets/screenshots/daily-light.png"></picture></td>
    <td width="50%" valign="top"><b>Sort, search, Feeling lucky</b><br>Sort a playlist by name, artist, album, or length, Chinese by pinyin; Feeling lucky shuffles it anew each time. Search within the playlist, or the whole catalog when it isn't there.<br><br><picture><source media="(prefers-color-scheme: dark)" srcset="assets/screenshots/playlist-dark.png"><img alt="A demo playlist sorted by name, with the sort menu, Feeling lucky, and playlist search above it" src="assets/screenshots/playlist-light.png"></picture></td>
  </tr>
  <tr>
    <td width="50%" valign="top"><b>Pick songs</b><br>Click to pick, Shift-click for a range, ⌘A for all. A floating bar adds them to a playlist, moves them to another, or removes them. Liked songs can be unliked this way too.<br><br><picture><source media="(prefers-color-scheme: dark)" srcset="assets/screenshots/picking-dark.png"><img alt="A demo playlist in picking mode with three songs checked and a floating bar to add, move, or remove them" src="assets/screenshots/picking-light.png"></picture></td>
    <td width="50%" valign="top"><b>Playlist manager</b><br>Copy or migrate several of your playlists into one, or delete them together; copy saved playlists as your own, merge them, or unsave them. Requests go one at a time to stay clear of NetEase's risk control.<br><br><picture><source media="(prefers-color-scheme: dark)" srcset="assets/screenshots/manager-dark.png"><img alt="The playlist manager with two demo playlists checked and buttons to copy, migrate, or delete" src="assets/screenshots/manager-light.png"></picture></td>
  </tr>
  <tr>
    <td width="50%" valign="top"><b>Covers</b><br>Choose 更换封面 from the ⋯ on a cover's corner: search the album covers of its songs, or pick a picture from disk. It stays on this Mac.<br><br><picture><source media="(prefers-color-scheme: dark)" srcset="assets/screenshots/cover-picker-dark.png"><img alt="The cover picker listing the album covers of a demo playlist's songs, with a search box" src="assets/screenshots/cover-picker-light.png"></picture></td>
    <td width="50%" valign="top"><b>Your sidebar</b><br>Turn each section on or off, reorder them by drag or arrows, and hide the Now Playing card.<br><br><picture><source media="(prefers-color-scheme: dark)" srcset="assets/screenshots/sidebar-dark.png"><img alt="The sidebar editor with Charts and Podcasts off and My playlists moved above Personal FM" src="assets/screenshots/sidebar-light.png"></picture></td>
  </tr>
</table>

### Settings

<table>
  <tr>
    <td width="50%" valign="top"><b>Fallback source and its quota</b><br>Off by default. When on, songs NetEase won't stream and greyed-out songs come from GD音乐台, and a bar under the switch shows how much of its 40 requests per five minutes is used.<br><br><picture><source media="(prefers-color-scheme: dark)" srcset="assets/screenshots/settings-dark.png"><img alt="The Playback settings group with a five-minute quota bar under the fallback switch" src="assets/screenshots/settings-light.png"></picture></td>
    <td width="50%" valign="top"><b>iCloud backup</b><br>Save the app's settings, sidebar layout, search history and covers to iCloud Drive by hand, and restore them on another Mac. Nothing of your NetEase account is included.<br><br><picture><source media="(prefers-color-scheme: dark)" srcset="assets/screenshots/backup-dark.png"><img alt="The Backup settings group with Back up now and Restore from iCloud buttons" src="assets/screenshots/backup-light.png"></picture></td>
  </tr>
</table>

### And also

- **Hot comments between verses**: in intros, breaks and outros, the song's hot comments take the lyrics' place.
- **Heartbeat mode and Personal FM**: start Heartbeat mode from your liked songs, and it keeps recommending.
- **Podcasts**: listen, subscribe, and like episodes.
- **Volume normalization** by the loudness NetEase measured for each song.
- **Next song preloaded**: ten seconds into a song, the next one starts downloading, so skipping ahead plays almost at once.
- **Song cache**: songs you played stay on disk and start at once, up to a limit you choose; playback resumes where you left it.
- **Smoke progress bar**: an experiment that turns the bar into a comet trailing smoke.
- **Keyboard**: Space plays and pauses, ⌘F searches, ⌘[ and ⌘] go back and forward, ⌘D likes, ⌘1–5 switch Now Playing's tabs.
- **Stops on risk control**: on `-460` the player cools down for 30 seconds instead of skipping through the playlist.
- **Update check** against this repository's releases only; it offers a download and never installs anything itself.

## 191 MB on my Mac

A native Go app with no WebView. This is my own local memory snapshot: **191 MB** for DuckEase Music.

<img alt="The maintainer's Mac process screenshot showing DuckEase Music using 191 MB of memory" src="assets/screenshots/memory-macos.png" width="632">

One snapshot, not a fixed memory budget or a controlled benchmark. Usage changes with playback, artwork, cache, and open views.

## What it does

| Listening | Browsing | On your desktop |
|---|---|---|
| Queue, shuffle, repeat, likes | Daily recommendations, playlists, charts | Light, dark, or system appearance |
| Standard through Hi-Res quality, when available | Songs, artists, albums, users, podcasts | Local audio cache, playback resume, next song preloaded |
| Synced lyrics and translations | Personal FM and Heartbeat mode | Cover gestures and keyboard controls |
| Podcast playback and subscriptions | Artist, album, and user pages | Customizable sidebar |
| Pick, move, and remove songs in bulk | Playlist manager, copy saved playlists | Custom playlist covers, iCloud backup |
| Spotify playlists played through NetEase matches | Copy and sync playlists between Spotify and NetEase | Built-in MCP server for AI agents |

Availability comes from the platform. Selecting a quality does not create an entitlement to it. This project does not add subscription unlocking or a promise to bypass access restrictions. The one exception is opt-in and off by default: the **Fallback source** setting asks the third-party [GD音乐台](https://music.gdstudio.xyz) API for songs that fail to load or show greyed out. That service is free, run by someone else, for personal study only, and may stop at any time.

## How it relates to MyGo

Three projects come from the same code:

| | MyGo 云音乐 | MyGo Music | DuckEase Music |
|---|---|---|---|
| **What it is** | NetEase desktop client | General player: local files, sources from plugins | NetEase desktop client |
| **NetEase** | Built in | One plugin among others | Built in, and the only focus |
| **Status** | Stopped November 2026, repository archived | Maintained by its author | This project, maintained by me |
| **What DuckEase takes from it** | The idea and the code base | Player, lyric and interface fixes, ported one by one | — |

The [MyGo](https://github.com/egoist/mygo) UI framework is still updated too, and DuckEase upgrades with it; it is on v0.10.0 now. Things that belong to a general player, such as the plugin system and local music folders, stay out.

Versions: the current `0.1.25-duckease.N` carries over MyGo 云音乐's number. From the next release, DuckEase uses version numbers of its own.

### What DuckEase adds to MyGo 云音乐

- Renamed the app to **DuckEase Music**, with a duck icon and migration of older local data folders.
- Added an MCP server and 连接 AI Agent…, so agents can read and edit your own NetEase playlists; added matched playback, copying, and syncing of Spotify playlists.
- Smoother playback: the next song downloads ahead of time, failed streams get bounded retries and diagnostic logging, and on risk-control code `-460` the player stops and cools down instead of skipping through the queue.
- Easier playlists: sorting and search, picking songs in bulk, a playlist manager, and custom covers.
- Also a customizable sidebar, an optional fallback source, a switch for comments, and iCloud backup; the notch player is gone.
- Replaced the old automatic updater, which depended on the original author's releases, with a check of this repository's releases that only prompts you to download.
- Removed local podcast transcription, which depended on unavailable speech-library downloads. Podcast listening remains.
- Removed the inherited website, its music demo, and the original author's release/signing workflow from this publication.

See [provenance and modification dates](NOTICE.md), what's new in each [release](https://github.com/yuanruoyu515/duckease-music/releases) and the [changelog](CHANGELOG.md), and [maintenance notes](MAINTENANCE.md). This repository starts from a clean publication snapshot; older local development history is not uploaded with it.

## Install on macOS

[**Download the latest macOS DMG**](https://github.com/yuanruoyu515/duckease-music/releases/latest): get the `.dmg` from the release page, which also lists what's new and the checksums.

1. Download and open the DMG.
2. Drag **DuckEase Music** onto **Applications** beside it.
3. Eject the disk image, then open DuckEase Music from Applications.

Requires macOS **13+**. The universal app contains Apple Silicon and Intel code; local build and packaging checks ran on Apple Silicon, with no Intel runtime verification. This release is **ad hoc signed and not Apple notarized**. If macOS blocks it, verify the download and its checksum, then approve it in Privacy & Security following [Apple's instructions for an unidentified developer](https://support.apple.com/en-us/102445). Keep system-wide security protections enabled.

The app checks this repository's releases at launch and once a day. When a newer version is out, it offers to download the DMG, remind you later, or skip that version. It never installs anything by itself, and you can turn the check off in Settings → Updates. The matching source is available under the release tag; license and source information are also bundled in the app.

## Build it

| Requirement | Notes |
|---|---|
| Go **1.27.4 or newer** | The version required by `go.mod` |
| macOS **13+**, for the Mac app | Local build and packaging have been checked on Apple Silicon |
| Xcode, for macOS packaging | Includes `actool`, needed for the app icon; Command Line Tools alone are insufficient |
| Network access | Required to fetch dependencies and use the platform's services |

```bash
git clone https://github.com/yuanruoyu515/duckease-music.git
cd duckease-music

# Run the native app in development mode.
go tool mygo dev

# Test, then package an ad hoc signed macOS app and disk image.
./scripts/build-local.sh
```

The Apple Silicon output is in `build/darwin-arm64/`: `DuckEase Music.app` and a `.dmg`. To request a universal Mac build, use `./scripts/build-local.sh -platform darwin/universal`; Intel execution has not been verified. The inherited Windows and Linux paths are also unverified.

Local builds have **ad hoc signatures and no Apple notarization**. They do not use the original author's Developer ID. macOS may require approval in Privacy & Security before opening a downloaded build; do not disable system-wide security protections.

> [!NOTE]
> **Moving from the original app:** quit it first. The legacy bundle identifier is retained for local login compatibility, so both apps cannot run independently at the same time. The first launch may move an older app's settings and cache into DuckEase's folders. Back them up if you need to keep both. A changed signature can prompt Keychain approval or require a new QR login.

## Before signing in

- Use an account you are comfortable using with an unofficial client. Login, playback, and availability may change or stop without notice.
- The packaged app stores login credentials through the system credential store. Development builds keep a session file on disk. Neither belongs in an issue or a Git commit.
- The app contacts NetEase services and media hosts, and Spotify only if you connect it. There is no maintainer-operated music proxy or account service in this code. The maintainer does not control the platform's data handling.
- An agent connected over MCP uses your NetEase login and can change or delete your own playlists. Check what it plans to do before it does it.
- Cache, settings, listening state, song matches, and diagnostic logs remain on your device. Logs can contain track identifiers and error details; review them before sharing.

Read the full [privacy notes](PRIVACY.md) and [disclaimer](DISCLAIMER.md) for the account, content, and support boundaries.

## Contributing and reporting problems

Personal maintenance has no release schedule or response-time commitment. Small, reproducible fixes are welcome. Follow [CONTRIBUTING.md](CONTRIBUTING.md) and the [test rules](AGENTS.md).

For playback trouble, include your OS, commit, what you clicked, and a redacted error. A `-460` response is a reason to wait, not to increase retries. Please do not request VIP unlocking, region-lock bypasses, bulk scraping, or credential sharing.

Rights holders can open a [rights report](https://github.com/yuanruoyu515/duckease-music/issues/new?template=rights.yml) identifying the material and requested action. Please do not post personal documents or private correspondence publicly. GitHub also provides its own [copyright process](https://docs.github.com/en/site-policy/content-removal-policies/guide-to-submitting-a-dmca-takedown-notice).

## Credits and license

- **[egoist](https://github.com/egoist) and upstream contributors** — the original [MyGo 云音乐](https://github.com/egoist/mygo-cloudmusic), where DuckEase's idea and code base come from.
- **[LeslieYon/mygo-cloudmusic](https://github.com/LeslieYon/mygo-cloudmusic)** — the preserved source used here, at `3c0eb71`.
- **[MyGo](https://github.com/egoist/mygo)** — native application and UI framework; DuckEase upgrades with it.
- **[MyGo Music](https://github.com/egoist/mygo-music)** — the author's later general-purpose player; player and lyric fixes are ported from it.
- **[NeteaseCloudMusicApi](https://github.com/Binaryify/NeteaseCloudMusicApi)** — a reference for encryption and login flows.
- **[folia-major](https://github.com/chthollyphile/folia-major)** — a reference for lyric animation.
- **[GD音乐台(music.gdstudio.xyz)](https://music.gdstudio.xyz)** — the optional fallback source, an API by GD Studio, credited as the site asks.
- **[LINUX DO](https://linux.do)** — the community where this project is shared and discussed.

Source code continues under **[AGPL-3.0](LICENSE)**. Keep upstream attribution and license notices; redistribution and modified network deployments must follow the applicable license requirements. The software license does not grant rights to music, lyrics, artwork, or third-party trademarks. See [NOTICE.md](NOTICE.md).

Maintained by **Ruoyu / SysNomad** · [GitHub](https://github.com/yuanruoyu515) · [Threads @realtimyry](https://www.threads.com/@realtimyry)
