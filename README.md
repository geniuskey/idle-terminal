# idle-terminal

[한국어](README.ko.md) · **[Watch it live in your browser](https://pages.euiyun.com/idle-terminal/)**

Look busy at inhuman scale. A terminal full of AI agents that plan, code, test and merge software that does not exist, for as long as you leave it on.

![A production outage plays out across 13 agents, from alarm to recovery, at 6x speed](docs/demo.gif)

Everything on screen is **simulated** locally. It calls no LLM, opens no network connection and touches no files.

## Install

No Go, no runtime, no API key. macOS or Linux:

```bash
curl -fsSL https://pages.euiyun.com/idle-terminal/install.sh | sh
```

Or with Homebrew:

```bash
brew install geniuskey/tap/idle-terminal
```

Windows, in PowerShell:

```powershell
irm https://pages.euiyun.com/idle-terminal/install.ps1 | iex
```

The two install scripts fetch the latest [release](https://github.com/geniuskey/idle-terminal/releases/latest), check its SHA-256 and copy one file to `~/.local/bin` or `%LOCALAPPDATA%\Programs\idle-terminal` (set `IDLE_INSTALL_DIR` to change it). Delete that file to uninstall. On Windows the folder is also added to your `PATH`.

You can download a release by hand too. The files are not code-signed, so macOS or Windows may warn about a copy downloaded in a browser. With Go 1.26 or newer, `go install github.com/geniuskey/idle-terminal@latest` works as well.

## Use

```bash
idle-terminal            # tours every level
idle-terminal -lang en   # prompts and replies in English (default: Korean on Korean systems, else English)
idle-terminal -level 5   # straight to the singularity
idle-terminal -awake     # keep the display on (macOS)
```

| Key | Level | On screen |
|---|---|---|
| `1` | Solo agent | Claude Code, Codex, OpenCode or agy at work, full screen |
| `2` | Multi agent | tmux panes: agents next to builds, tests, htop, training curves |
| `3` | Herdr swarm | 6-8 projects in a sidebar; jumps to agents that need attention |
| `4` | Orchestration | a lead agent, a task graph, 12 workers and a message bus |
| `5` | Singularity | mission control for thousands of agents |

Every few minutes something happens to the whole screen for about a minute: a production outage, a merge storm or a release with a countdown. Every agent drops its task to deal with it, and logs, pods and charts follow along. Press `e` to start one yourself; each press brings the next kind.

`a` auto tour · `n` next scene · `e` event · `+`/`-` speed · `space` pause · `l` language · `?` help · `q` quit

Options: `-level 0-5` `-lang auto|ko|en` `-speed 0.2-8` `-fps 2-60` `-color auto|true|256` `-awake` `-snapshot 160x45` `-version`

## Development

```bash
go test .               # includes 3 simulated days per mode, about 20 s
go run web/build.go     # builds the website into dist/
./package.sh out        # builds the release files into out/
vhs docs/demo.tape      # records the GIF above, see the notes in the file
```

Pushing a tag like `v0.1.0` builds the release, runs the installers on macOS, Linux and Windows, and publishes it. The [Homebrew tap](https://github.com/geniuskey/homebrew-tap) picks it up within a day.

The website runs the same Go code as WebAssembly. Its text lives in `web/i18n.json`; every push to `main` tests and deploys it.

## License

[MIT](LICENSE). A fan project, not affiliated with Anthropic, OpenAI, Google, OpenCode or Herdr.
