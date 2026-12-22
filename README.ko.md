# idle-terminal

[English](README.md) · **[브라우저에서 바로 보기](https://pages.euiyun.com/idle-terminal/ko/)**

켜놓기만 해도 흐뭇해지는 터미널. AI 에이전트들이 끝없이 무언가를 개발하는 것처럼 보이는 TUI 프로그램입니다.

모든 화면은 로컬에서 절차적으로 생성한 **연출**입니다. LLM API 호출, 네트워크 접속, 파일 읽기·쓰기가 없습니다.

![프로덕션 장애가 감지되고 복구되기까지, 에이전트 13명의 대응을 6배속으로 담은 화면](docs/demo.gif)

## 설치

Go도, 다른 런타임도, API 키도 필요 없습니다. macOS, Linux:

```bash
curl -fsSL https://pages.euiyun.com/idle-terminal/install.sh | sh
```

Homebrew로도 됩니다:

```bash
brew install geniuskey/tap/idle-terminal
```

Windows PowerShell:

```powershell
irm https://pages.euiyun.com/idle-terminal/install.ps1 | iex
```

설치 스크립트는 최신 [릴리스](https://github.com/geniuskey/idle-terminal/releases/latest)를 받아 SHA-256을 확인한 뒤 파일 하나를 `~/.local/bin` 또는 `%LOCALAPPDATA%\Programs\idle-terminal`에 넣습니다. 위치는 `IDLE_INSTALL_DIR`로 바꿀 수 있고, 지울 때는 그 파일만 삭제하면 됩니다. Windows에서는 그 폴더를 `PATH`에도 추가합니다.

릴리스에서 직접 받아도 됩니다. 코드 서명이 없어서, 브라우저로 받은 파일은 macOS나 Windows가 경고를 띄울 수 있습니다. Go 1.26 이상이 있다면 `go install github.com/geniuskey/idle-terminal@latest`도 됩니다.

## 실행

```bash
idle-terminal            # 전 단계를 도는 자동 투어
idle-terminal -level 5   # 바로 특이점으로
idle-terminal -awake     # 화면이 꺼지지 않게 (macOS)
```

## 난이도

| 키 | 단계 | 화면 |
|---|---|---|
| `1` | 솔로 에이전트 | Claude Code, Codex, OpenCode, agy 중 하나가 전체 화면으로 작업 |
| `2` | 멀티 에이전트 | tmux 분할: 에이전트 2~3개 + 빌드·테스트·htop·학습 곡선 등 |
| `3` | herdr 군단 | 사이드바에 스페이스 6~8개, 주의가 필요한 에이전트로 자동 이동 |
| `4` | 오케스트레이션 | 지휘 에이전트, 작업 그래프, 워커 12명, 메시지 버스 |
| `5` | 특이점 | 에이전트 수천 개의 관제실, 에이전트 월, 코드 폭포를 순환 |

## 돌발 이벤트

몇 분에 한 번, 1분 남짓한 사건이 화면 전체에 벌어집니다. 에이전트들이 하던 일을 멈추고 대응하고, 로그와 파드, 그래프도 함께 반응합니다.

- **프로덕션 장애**: 감지 → 원인 분석 → 핫픽스 → 배포 → 복구
- **대규모 머지**: 줄줄이 충돌 난 PR을 순서대로 풀어 전부 병합
- **릴리스**: 최종 점검 → 카운트다운 → 리전별 배포 → 출시

`e`를 누르면 바로 시작하고, 누를 때마다 다음 종류로 바뀝니다.

## 키

`1`-`5` 단계 고정 · `a` 자동 투어 · `n` 다음 장면 · `e` 돌발 이벤트 · `+`/`-` 속도 · `space` 일시 정지 · `l` 한/영 · `?` 도움말 · `q` 종료

## 옵션

`-level 0-5` · `-lang auto|ko|en` · `-speed 0.2-8` · `-fps 2-60` · `-color auto|true|256` · `-awake` · `-snapshot 160x45` · `-version`

언어는 시스템이 한국어면 한국어, 아니면 영어로 시작합니다. `-lang`이나 `l` 키로 바꿀 수 있습니다.

창 크기를 바꾸면 대화 내용이 다시 줄바꿈되고, 좁아지면 패널 수가 줄어듭니다. 160x45 이상을 권장합니다.

## 구조

| 파일 | 역할 |
|---|---|
| `screen.go` | 셀 버퍼, 바뀐 칸만 출력하는 렌더러 |
| `content.go`, `codegen.go` | 가상 프로젝트 36개, 문장 템플릿, 11개 언어 코드 생성과 구문 강조 |
| `agent.go` | 에이전트 한 명의 작업 흐름 (지시 → 탐색 → 수정 → 실패 → 재수정 → PR) |
| `skins.go` | CLI별 화면 |
| `widgets.go` | 보조 패널 |
| `scenes.go` | 단계별 장면 |
| `events.go` | 돌발 이벤트의 진행, 대사, 화면 |
| `main.go`, `web.go` | 터미널용, 브라우저(WebAssembly)용 진입점 |
| `web/` | 웹사이트. `go run web/build.go`로 `dist/`에 생성, 문구는 `web/i18n.json` |

프로젝트를 추가하려면 `content.go`의 `projects`에 한 줄을 넣으면 됩니다.

`go test .`는 단계별로 사흘치 가상 시간을 돌려 크래시와 메모리 증가를 검사합니다 (약 20초).

`v0.1.0` 같은 태그를 푸시하면 릴리스 파일을 만들고, macOS, Linux, Windows에서 설치 스크립트를 실행해 본 뒤 공개합니다. 로컬에서는 `./package.sh out`으로 만듭니다.

위의 GIF는 `docs/demo.tape`를 [vhs](https://github.com/charmbracelet/vhs)로 녹화한 것입니다.

## 라이선스

[MIT](LICENSE)
