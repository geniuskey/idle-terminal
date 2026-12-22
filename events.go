package main

import (
	"fmt"
	"math"
	"slices"
	"strings"
)

// EvKind is a kind of incident that takes over the whole screen for a minute or so.
type EvKind int

const (
	EvOutage EvKind = iota
	EvMerge
	EvRelease
	evKinds
)

// Event is the incident in progress. Agents, widgets and scenes read it from World.Ev;
// its methods accept a nil receiver, which means that all is calm.
type Event struct {
	Kind  EvKind
	P     *Project
	Phase int
	T, pT float64 // seconds since the start of the event and of the phase
	Over  bool

	v     *Vocab
	rep   *strings.Replacer // names every pane agrees on: {fn}, {file}, …
	ver   string
	err   []float64 // error rate history, 0-1
	errT  float64
	wave  float64 // colored ring after each phase change, 1 → 0
	since []float64
	log   []string // recent commits to {file}, the culprit first
	said  string   // last message on the bus
	jobs  []evJob
}
type evJob struct {
	pr         int
	name, file string
}

type evPhase struct {
	dur  float64
	col  Color
	name [2]string
	say  phrases // what agents report when the phase starts
	bus  phrases
}
type evDef struct {
	title  [2]string
	prompt phrases
	branch string
	phases []evPhase
}

var (
	evRed    = hex(0xff3b55)
	evAmber  = hex(0xffa62b)
	evViolet = hex(0x9d7bff)
	evBlue   = hex(0x4da3ff)
	evGreen  = hex(0x2fd07a)
)

var evDefs = [evKinds]evDef{
	EvOutage: {[2]string{"SEV-1 장애", "SEV-1 OUTAGE"}, phrases{{
		"프로덕션 장애야! {proj} 5xx가 쏟아지고 있어. 하던 일 멈추고 원인부터 찾아줘",
		"긴급. {proj} 다운됐어. 전원 투입해서 복구해줘",
	}, {
		"production is down! {proj} is throwing 5xx. drop everything and find out why",
		"urgent: {proj} is down. all hands, get it back up",
	}}, "hotfix/restore-prod", []evPhase{
		{10, evRed, [2]string{"감지", "Detect"}, phrases{{
			"하던 작업을 중단하고 장애 대응으로 전환합니다. 먼저 영향 범위를 확인하겠습니다.",
			"5xx 비율이 급증했습니다. 어떤 파드가 죽었는지부터 봅니다.",
		}, {
			"Pausing my current task for the incident. Checking the blast radius first.",
			"The 5xx rate just spiked. Looking at which pods are down.",
		}}, phrases{{
			"SEV-1 선언, 전원 하던 작업 중단", "{proj} 헬스체크 실패", "온콜 호출됨, 상황실 개설",
		}, {
			"SEV-1 declared, everyone drop your tasks", "{proj} failing health checks", "on-call paged, war room open",
		}}},
		{22, evRed, [2]string{"원인 분석", "Diagnose"}, phrases{{
			"로그가 전부 `{fn}` 한 곳을 가리킵니다. {sha} 커밋 이후 시작됐습니다.",
			"재시작해도 같은 자리에서 죽습니다. `{file}` 파일의 최근 변경을 의심하고 있습니다.",
			"트래픽 문제가 아닙니다. `{fn}`에서 커넥션을 반환하지 않아 풀이 고갈됩니다.",
		}, {
			"Every log line points at `{fn}`. It started with commit {sha}.",
			"Pods die at the same spot after each restart. The last change to `{file}` is my suspect.",
			"This isn't load. `{fn}` never returns its connection, so the pool runs dry.",
		}}, phrases{{
			"{sha} 커밋이 유력한 용의자", "{fn} 커넥션 누수 확인", "DB와 네트워크는 정상, 앱 문제로 좁혀짐", "로그 $b줄 분석 완료",
		}, {
			"{sha} is the prime suspect", "confirmed connection leak in {fn}", "db and network are fine, it's the app", "went through $b log lines",
		}}},
		{26, evAmber, [2]string{"핫픽스", "Hotfix"}, phrases{{
			"원인 확정. `{fn}`의 오류 경로에서 커넥션이 새고 있습니다. 재현 테스트와 함께 고칩니다.",
			"수정 범위를 `{file}` 하나로 제한하겠습니다. 지금은 작은 변경이 안전합니다.",
		}, {
			"Root cause confirmed: the error path in `{fn}` leaks a connection. Fixing it with a repro test.",
			"Keeping the fix to `{file}` only. Small changes are the safe ones right now.",
		}}, phrases{{
			"{fn} 패치 초안 리뷰 요청", "재현 테스트 실패 확인, 수정 진행", "핫픽스 리뷰 승인, CI 대기", "보안 검토 이상 없음",
		}, {
			"draft patch for {fn} is up for review", "repro test fails as expected, fixing", "hotfix approved, waiting for CI", "security review is clean",
		}}},
		{18, evBlue, [2]string{"배포", "Roll out"}, phrases{{
			"핫픽스가 머지됐습니다. 카나리부터 순서대로 배포합니다.",
			"새 파드가 올라오고 있습니다. 오류율이 떨어지는지 지켜보겠습니다.",
		}, {
			"The hotfix is merged. Rolling out, canary first.",
			"New pods are coming up. Watching the error rate fall.",
		}}, phrases{{
			"핫픽스 {ver} 배포 시작", "카나리 정상, 전체로 확대", "오류율 하락 중",
		}, {
			"rolling out hotfix {ver}", "canary is healthy, going wide", "error rate is dropping",
		}}},
		{11, evGreen, [2]string{"복구 완료", "Recovered"}, phrases{{
			"복구됐습니다. 오류율은 평소 수준이고, 유실된 요청은 전부 재처리했습니다. `{fn}` 회귀 테스트도 추가했습니다.",
			"서비스가 정상입니다. 원인은 `{fn}`의 커넥션 누수였고, 같은 유형을 잡는 린트 규칙을 넣었습니다.",
		}, {
			"We're back. Errors are at the usual level and every dropped request was replayed. `{fn}` now has a regression test.",
			"Service is healthy. `{fn}` leaked connections; a new lint rule catches that whole class of bug.",
		}}, phrases{{
			"전 구간 정상, 장애 종료", "포스트모템 초안 작성 완료", "모두 수고했습니다. 원래 작업으로 복귀",
		}, {
			"all green, incident closed", "postmortem draft is ready", "nice work everyone, back to your tasks",
		}}},
	}},
	EvMerge: {[2]string{"대규모 머지", "MERGE STORM"}, phrases{{
		"{proj} 브랜치 {n}개가 한꺼번에 충돌 났어. 전부 정리해서 main에 넣어줘",
		"머지 큐가 막혔어. {proj} PR {n}개 충돌 풀고 다 병합해줘",
	}, {
		"{n} {proj} branches just collided. sort them all out and land them on main",
		"the merge queue is stuck. resolve all {n} {proj} PRs and merge them",
	}}, "merge/train", []evPhase{
		{12, evRed, [2]string{"충돌 발생", "Conflicts"}, phrases{{
			"main이 바뀌면서 열린 PR들이 줄줄이 충돌하고 있습니다. 규모부터 파악하겠습니다.",
			"충돌이 `{file}` 파일에 몰려 있습니다. 목록을 뽑겠습니다.",
		}, {
			"main moved and the open PRs are conflicting one after another. Sizing it up first.",
			"The conflicts cluster around `{file}`. Listing them.",
		}}, phrases{{
			"내 브랜치 충돌 발생", "{file} 양쪽에서 수정됨", "머지 큐 정지, 추가 푸시 금지",
		}, {
			"my branch just conflicted", "{file} modified on both sides", "merge queue halted, hold your pushes",
		}}},
		{15, evAmber, [2]string{"순서 정리", "Sequence"}, phrases{{
			"의존 관계를 그려 보니 `{type}` 변경이 먼저 들어가야 나머지가 쉽게 풀립니다.",
			"양쪽 의도를 모두 살려야 합니다. 어느 한쪽을 덮어쓰지 않도록 순서를 정합니다.",
		}, {
			"I mapped the dependencies: once the `{type}` change lands, the rest falls into place.",
			"Both sides have a point. Picking an order that doesn't throw either one away.",
		}}, phrases{{
			"{type} PR 먼저, 나머지는 그 위에 리베이스", "PR 담당 재배정 완료", "겹치는 PR 2개 하나로 합침",
		}, {
			"{type} lands first, rebase the rest on it", "PRs reassigned", "folded two overlapping PRs into one",
		}}},
		{32, evBlue, [2]string{"충돌 해결", "Resolve"}, phrases{{
			"순서대로 리베이스하면서 충돌을 풉니다. 하나 병합할 때마다 테스트를 돌립니다.",
			"`{fn}` 쪽은 두 변경을 합쳐야 합니다. 새 시그니처에 기존 동작을 얹겠습니다.",
		}, {
			"Rebasing in order and running the tests after every merge.",
			"`{fn}` needs both changes. Putting the old behavior on top of the new signature.",
		}}, phrases{{
			"내 충돌 해결, 테스트 통과", "다음 PR 넣어도 됨", "{fn} 양쪽 변경 통합 완료", "리베이스 끝, 큐에 다시 등록",
		}, {
			"mine is resolved, tests pass", "next PR is clear to land", "combined both changes to {fn}", "rebased, back in the queue",
		}}},
		{10, evGreen, [2]string{"전부 병합", "All merged"}, phrases{{
			"PR {n}개가 모두 main에 들어갔습니다. 버려진 변경은 없고 전체 테스트도 통과합니다.",
		}, {
			"All {n} PRs are on main. Nothing was dropped and the full suite passes.",
		}}, phrases{{
			"PR {n}개 전부 병합 완료", "main 초록불, 큐 재개", "worktree 정리 끝",
		}, {
			"all {n} PRs merged", "main is green, queue reopened", "worktrees cleaned up",
		}}},
	}},
	EvRelease: {[2]string{"릴리스", "RELEASE"}, phrases{{
		"{proj} {ver} 오늘 나간다. 최종 점검하고 문제없으면 바로 배포해",
		"{ver} 릴리스 시작하자. 게이트 전부 확인하고 전 세계로 배포해줘",
	}, {
		"{proj} {ver} ships today. run the final checks and send it",
		"let's release {ver}. clear every gate, then roll it out worldwide",
	}}, "release/next", []evPhase{
		{22, evViolet, [2]string{"최종 점검", "Final checks"}, phrases{{
			"{ver} 릴리스 후보를 고정하고 게이트를 하나씩 통과시키겠습니다.",
			"전체 테스트, 성능, 서명, 롤백까지 확인한 뒤에 출시합니다.",
		}, {
			"Freezing the {ver} release candidate and clearing the gates one by one.",
			"Tests, performance, signatures and rollback all get checked before this ships.",
		}}, phrases{{
			"{ver} 코드 프리즈", "성능 회귀 없음", "롤백 리허설 성공", "릴리스 노트 확정",
		}, {
			"code freeze for {ver}", "no performance regressions", "rollback rehearsal passed", "release notes are final",
		}}},
		{10, evAmber, [2]string{"카운트다운", "Countdown"}, phrases{{
			"모든 게이트를 통과했습니다. 출시 준비 완료.",
		}, {
			"Every gate is green. Ready for launch.",
		}}, phrases{{
			"빌드 GO", "테스트 GO", "보안 GO", "인프라 GO",
		}, {
			"build is GO", "tests are GO", "security is GO", "infra is GO",
		}}},
		{22, evBlue, [2]string{"배포", "Roll out"}, phrases{{
			"{ver} 배포를 시작합니다. 리전별로 넓혀 가면서 지표를 봅니다.",
			"카나리 지표가 이전 버전보다 좋습니다. 계속 확대합니다.",
		}, {
			"{ver} is going out. Expanding region by region while I watch the metrics.",
			"The canary beats the previous version. Continuing.",
		}}, phrases{{
			"카나리 정상, 다음 리전으로", "p99 이전 버전보다 $p% 낮음", "신규 오류 0건",
		}, {
			"canary healthy, next region", "p99 is $p% below the last version", "zero new errors",
		}}},
		{12, evGreen, [2]string{"출시 완료", "Shipped"}, phrases{{
			"{proj} {ver} 출시했습니다. 전 리전 100%, 오류 0건입니다.",
		}, {
			"{proj} {ver} is live: 100% in every region, zero errors.",
		}}, phrases{{
			"{ver} 출시 완료!", "사용자 반응 최고", "다음 버전 계획 시작",
		}, {
			"{ver} is live!", "users love it", "planning the next one already",
		}}},
	}},
}

var evGates = [2][]string{
	{"단위 테스트", "통합 테스트", "E2E 시나리오", "성능 회귀", "보안 스캔", "SBOM과 서명", "마이그레이션", "롤백 리허설", "릴리스 노트"},
	{"Unit tests", "Integration tests", "E2E scenarios", "Performance", "Security scan", "SBOM and signing", "Migrations", "Rollback rehearsal", "Release notes"},
}
var evRegions = []string{"ap-northeast-2", "ap-northeast-1", "us-west-2", "us-east-1", "eu-central-1", "sa-east-1", "ap-south-1", "af-south-1"}

func newEvent(k EvKind, p *Project) *Event {
	e := &Event{Kind: k, P: p, v: newVocab(p, pick(p.Nouns)), wave: 1, since: []float64{0}}
	major, minor := ri(1, 9), ri(1, 40)
	e.ver = fmt.Sprintf("v%d.%d.0", major, minor)
	if k == EvOutage {
		e.ver = fmt.Sprintf("v%d.%d.%d", major, minor, ri(1, 9))
	}
	for range ri(12, 18) {
		f := p.file(pick(p.Nouns))
		e.jobs = append(e.jobs, evJob{ri(1000, 9999), newVocab(p, pick(p.Nouns)).fill(pick(commitT)), f})
	}
	e.rep = strings.NewReplacer("{proj}", p.Name, "{fn}", e.v.fill("$m"), "{file}", p.file(e.v.noun), "{type}", pascal(e.v.noun),
		"{sha}", hexs(7), "{ver}", e.ver, "{n}", fmt.Sprint(len(e.jobs)))
	for _, h := range []string{"{sha}", hexs(7), hexs(7)} {
		e.log = append(e.log, h+" "+e.v.fill(pick(commitT)))
	}
	for range 600 {
		e.err = append(e.err, rf(.001, .012))
	}
	return e
}

func (e *Event) def() *evDef          { return &evDefs[e.Kind] }
func (e *Event) phase() *evPhase      { return &e.def().phases[e.Phase] }
func (e *Event) p() float64           { return min(1, e.pT/e.phase().dur) }
func (e *Event) last() bool           { return e.Phase == len(e.def().phases)-1 }
func (e *Event) fill(s string) string { return e.v.fill(e.rep.Replace(s)) }

func (e *Event) Update(dt float64) {
	e.T += dt
	e.pT += dt
	e.wave = max(0, e.wave-dt/1.3)
	if e.pT >= e.phase().dur {
		if e.last() {
			e.Over = true
			return
		}
		e.Phase++
		e.pT, e.wave = 0, 1
		e.since = append(e.since, e.T)
	}
	for e.errT += dt; e.errT > .2; e.errT -= .2 {
		b := e.bad(EvOutage)
		e.err = append(e.err, max(0, .005+b*.42+rf(-.05, .05)*b+rf(-.004, .006)))
	}
}

// bad says how broken things are, 0-1, during an event of kind k.
func (e *Event) bad(k EvKind) float64 {
	if e == nil || e.Kind != k || k == EvRelease {
		return 0
	}
	switch {
	case e.Phase == 0:
		return min(1, e.p()*2.2)
	case k == EvOutage && e.Phase < 3:
		return 1
	case k == EvOutage && e.Phase == 3:
		return max(0, 1-e.p()*1.25)
	case k == EvMerge && e.Phase == 1:
		return 1
	case k == EvMerge && e.Phase == 2:
		return 1 - e.p()
	}
	return 0
}

// at reports whether an event of kind k has reached the given phase.
func (e *Event) at(k EvKind, phase int) bool { return e != nil && e.Kind == k && e.Phase >= phase }

// tint pulls a decorative color toward the color of the event.
func (e *Event) tint(c Color) Color {
	if e == nil {
		return c
	}
	return mix(c, e.phase().col, .65)
}

// done counts how many of n things that finish during the given phase are finished.
func (e *Event) done(phase, n int) int {
	switch {
	case e.Phase < phase:
		return 0
	case e.Phase > phase:
		return n
	}
	return min(n, int(e.p()*1.08*float64(n)))
}

func (e *Event) conflicts() int { return e.done(0, len(e.jobs)) }
func (e *Event) merged() int    { return e.done(2, len(e.jobs)) }

// traffic is the share of users on the new release, in percent.
func (e *Event) traffic() int {
	if e.Phase != 2 {
		return 100 * b2i(e.Phase > 2)
	}
	return []int{1, 5, 10, 25, 50, 75, 100}[min(6, int(e.p()*7.4))]
}

// busLine is a message about the event, or "" to talk about something else.
func (w *World) busLine() string {
	e := w.Ev
	if e == nil || chance(.3) {
		return ""
	}
	t := w.say(e.phase().bus)
	for range 4 {
		if t != e.said {
			break
		}
		t = w.say(e.phase().bus)
	}
	e.said = t
	return e.fill(t)
}

// ---------------------------------------------------------------- agents on duty

// join drops whatever the agent is doing and puts it on the event.
func (a *Agent) join(e *Event) {
	if a.ev == e {
		return
	}
	if a.ev == nil {
		a.home = a.P
	}
	if c := a.Cur; c != nil {
		c.Done, c.cache = true, nil
	}
	a.ev, a.evPhase, a.P = e, -1, e.P
	a.Cur, a.Q, a.Todos = nil, nil, nil
	a.Launch, a.Status = 0, Working
	a.Task = e.def().title[a.W.Lang] + " · " + e.P.Name
	a.Branch = e.def().branch
	text := e.fill(a.W.say(e.def().prompt))
	a.push(&Step{K: KPrompt, Text: text, Dur: min(3, .6+float64(strW(text))/30)})
}

// leave sends the agent back to its own project.
func (a *Agent) leave() {
	a.P, a.ev, a.home = a.home, nil, nil
	a.Q, a.Todos = nil, nil
}

// duty refills the queue with work that fits the current phase.
func (a *Agent) duty() {
	e := a.ev
	d := e.def()
	if a.evPhase != e.Phase {
		a.evPhase = e.Phase
		var todos []Todo
		for i, p := range d.phases {
			todos = append(todos, Todo{p.name[a.W.Lang], b2i(i == e.Phase && !e.last()) + 2*b2i(i < e.Phase || e.last())})
		}
		a.push(&Step{K: KTodo, Todos: todos, Dur: .3})
		if !e.last() {
			a.push(&Step{K: KThink, Text: a.ev.v.fill(a.W.say(thoughts)), Dur: rf(.6, 2)})
		}
		t := e.fill(a.W.say(e.phase().say))
		a.push(&Step{K: KSay, Text: t, Dur: .6 + float64(strW(t))/60})
		if e.last() {
			a.push(&Step{K: KDone})
		}
	}
	if e.last() {
		a.push(&Step{K: KRest, Dur: 2})
		return
	}
	a.push(a.dutySteps(e)...)
}

func (a *Agent) dutySteps(e *Event) []*Step {
	li := e.P.info()
	bash := func(cmd string, d float64, out ...string) *Step {
		for i := range out {
			out[i] = e.fill(out[i])
		}
		return tool("Bash", e.fill(cmd), d, out...)
	}
	bad := func(s *Step) *Step { s.Fail = true; return s }
	edit := func(f string) *Step {
		d, pl, mi := genDiff(e.v, false)
		return &Step{K: KEdit, Tool: "Update", Arg: f, Diff: d, Plus: pl, Minus: mi, Dur: .8 + float64(len(d))*.14}
	}
	read := func() *Step {
		return tool("Read", e.rep.Replace("{file}"), rf(.5, 1), fmt.Sprintf("Read %d lines", ri(60, 900)))
	}
	pod := func() string { return "{proj}-" + hexs(8) + "-" + hexs(5) }
	some := func(n int, s ...*Step) []*Step { // n of them, in order
		for len(s) > n {
			i := ri(0, len(s)-1)
			s = append(s[:i:i], s[i+1:]...)
		}
		return s
	}
	j := pick(e.jobs)

	switch e.Kind {
	case EvOutage:
		switch e.Phase {
		case 0:
			return some(2,
				bad(bash("kubectl get pods -n prod | grep -v Running", rf(1, 2), pod()+"   0/1  CrashLoopBackOff  4", pod()+"   0/1  CrashLoopBackOff  6", pod()+"   0/1  Error             2")),
				bad(bash("curl -sS -o /dev/null -w '%{http_code}' https://{proj}.prod/healthz", rf(.8, 1.6), "ERROR 503 Service Unavailable")),
				bash("kubectl top pods -n prod --sort-by=memory | head -4", rf(.8, 1.6), pod()+"   3980m   15.8Gi", pod()+"   3912m   15.6Gi", pod()+"   3875m   15.1Gi"))
		case 1:
			return some(3,
				bad(bash("kubectl logs deploy/{proj} -n prod --since=5m | grep ERROR | tail -4", rf(1.4, 2.6), "ERROR {fn}: pool exhausted (512/512)", "ERROR {fn}: deadline exceeded after 5000ms", "ERROR {fn}: pool exhausted (512/512)", "ERROR liveness probe failed, restarting")),
				bash("git log --oneline -3 -- {file}", rf(.7, 1.2), slices.Clone(e.log)...),
				read(),
				tool("Grep", e.rep.Replace("{fn}"), rf(.6, 1.2), e.fill("{file}:$n: {fn}"), e.fill("$F:$n: {fn}"), e.fill("$F:$n: {fn}")),
				bash("git bisect run ./scripts/repro.sh", rf(2, 3.6), "Bisecting: 3 revisions left to test after this", "Bisecting: 1 revision left to test after this", "{sha} is the first bad commit"))
		case 2:
			ok := a.test(e.v, false)
			ship := bash(`git commit -am "fix: release connection in {fn}" && git push`, rf(1.2, 2), "[hotfix/restore-prod "+hexs(7)+"] fix: release connection in {fn}", " 2 files changed, 31 insertions(+), 4 deletions(-)")
			if e.p() < .3 {
				return []*Step{a.test(e.v, true), edit(e.rep.Replace("{file}")), ok, ship}
			}
			return []*Step{edit(e.rep.Replace("{file}")), ok, bash("gh pr checks --watch", rf(2, 4), "✓ build        "+rfs(1, 2)+"m", "✓ unit-tests   "+rfs(1, 3)+"m", "✓ security     "+rfs(.3, 1)+"m")}
		}
		up := min(12, int(e.p()*16)) // replicas on the new version
		roll, health := fmt.Sprintf("Waiting: %d of 12 updated replicas are available…", up), `ok {"version":"{ver}","pool":"$n/512"}`
		if up == 12 {
			roll = `✓ deployment "{proj}" successfully rolled out`
		}
		check := bash("curl -sS https://{proj}.prod/healthz", rf(.7, 1.4), health)
		if up < 4 {
			check = bad(bash("curl -sS https://{proj}.prod/healthz", rf(.7, 1.4), "ERROR 503 Service Unavailable"))
		}
		s := []*Step{bash("kubectl rollout status deploy/{proj} -n prod", rf(2, 3.4), roll), check}
		if e.p() < .2 && chance(.5) {
			s = append([]*Step{{K: KAsk, Text: e.fill("kubectl set image deploy/{proj} app={proj}:{ver} -n prod"), Dur: rf(1.6, 2.8)}}, s...)
		}
		return s

	case EvMerge:
		switch e.Phase {
		case 0:
			return some(2,
				bash("gh pr list --search 'is:open label:conflict' --limit 4", rf(1, 2), fmt.Sprintf("#%d  %s", e.jobs[0].pr, e.jobs[0].name), fmt.Sprintf("#%d  %s", e.jobs[1].pr, e.jobs[1].name), fmt.Sprintf("#%d  %s", e.jobs[2].pr, e.jobs[2].name)),
				bad(bash(fmt.Sprintf("git merge origin/pr-%d", j.pr), rf(1, 2), "CONFLICT (content): Merge conflict in "+j.file, "CONFLICT (content): Merge conflict in {file}", "Automatic merge failed; fix conflicts and then commit the result.")))
		case 1:
			return some(2,
				bash("git diff --name-only --diff-filter=U", rf(.7, 1.3), "{file}", j.file, pick(e.jobs).file),
				bash("git log --merge --oneline -- {file}", rf(.8, 1.4), hexs(7)+" "+e.jobs[0].name, hexs(7)+" "+e.jobs[1].name),
				read(),
				bash("git range-diff main...HEAD | tail -3", rf(1, 2), "1:  "+hexs(7)+" = 1:  "+hexs(7)+" "+e.jobs[2].name, "2:  "+hexs(7)+" ! 2:  "+hexs(7)+" "+e.jobs[3].name))
		}
		return []*Step{edit(j.file), a.test(e.v, false),
			bash("git add -A && git rebase --continue", rf(.8, 1.4), fmt.Sprintf("Successfully rebased and updated refs/heads/pr-%d.", j.pr)),
			bash(fmt.Sprintf("gh pr merge %d --squash", j.pr), rf(.8, 1.4), fmt.Sprintf("✓ Squashed and merged pull request #%d", j.pr))}
	}

	switch e.Phase {
	case 0:
		return some(2, a.test(e.v, false),
			tool("Bash", li.Bench, rf(2, 3.4), benchOut(e.v)...),
			tool("Bash", li.Lint, rf(1, 2), "0 warnings, 0 errors"),
			bash("cosign sign ghcr.io/acme/{proj}:{ver}", rf(1, 2), "✓ signature pushed to ghcr.io/acme/{proj}"),
			bash("./scripts/rollback-drill.sh {ver}", rf(1.6, 2.8), "✓ rolled back in "+rfs(2, 9)+"s", "✓ rolled forward in "+rfs(2, 9)+"s"))
	case 1:
		return []*Step{bash("./scripts/go-no-go.sh {ver}", rf(3, 5), "✓ build      GO", "✓ tests      GO", "✓ security   GO", "✓ infra      GO", "✓ rollback   GO"),
			{K: KThink, Text: e.v.fill(a.W.say(thoughts)), Dur: 4}}
	}
	return some(2,
		bash("kubectl argo rollouts promote {proj} -n prod", rf(1, 2), fmt.Sprintf("✓ rollout '{proj}' promoted, %d%% of traffic", e.traffic())),
		bash("./scripts/compare-metrics.sh {ver} --baseline previous", rf(1.4, 2.6), "✓ error rate   0.00%  (was 0.02%)", "✓ p99 latency  $n ms", "✓ saturation   $p%"),
		bash("kubectl get rollout {proj} -n prod -w", rf(1.4, 2.4), "✓ Healthy   {ver}"))
}

// ---------------------------------------------------------------- drawing

func clock(sec float64) string { return fmt.Sprintf("%02d:%02d", int(sec)/60, int(sec)%60) }

// metric is the number everybody is watching.
func (e *Event) metric(w *World) string {
	switch e.Kind {
	case EvOutage:
		r := e.err[len(e.err)-1]
		return fmt.Sprintf(w.tr("오류율 %.1f%% · p99 %s ms", "errors %.1f%% · p99 %s ms"), r*100, comma(int64(38+r*9400)))
	case EvMerge:
		return fmt.Sprintf(w.tr("충돌 %d · 병합 %d/%d", "%d conflicts · %d/%d merged"), e.conflicts()-e.merged(), e.merged(), len(e.jobs))
	}
	switch e.Phase {
	case 0:
		return fmt.Sprintf(w.tr("점검 %d/%d", "checks %d/%d"), e.done(0, len(evGates[0])), len(evGates[0]))
	case 1:
		return fmt.Sprintf("T-%d", e.countdown())
	}
	return fmt.Sprintf(w.tr("트래픽 %d%%", "%d%% of traffic"), e.traffic())
}

func (e *Event) countdown() int { return max(1, int(math.Ceil(e.phase().dur-e.pT))) }

// strip is the one-line status bar on top of every level.
func (e *Event) strip(v View, w *World) {
	c := e.phase().col
	dark := hex(0x14161d)
	pulse := .22
	if !e.last() {
		pulse += .12 * math.Sin(e.T*5)
	}
	v.Fill(mix(dark, c, pulse))
	mark := map[bool]string{true: "●", false: "○"}[int(e.T*3)%2 == 0]
	if e.last() {
		mark = "✔"
	}
	title := e.def().title[w.Lang]
	if e.Kind == EvRelease {
		title += " " + e.ver
	}
	x := v.Text(0, 0, " "+mark+" "+title+" ", fg(dark).bg(c).bold())
	white := fg(hex(0xffffff))
	x = v.Text(x+1, 0, e.P.Name+" ", white.bold())
	r := e.metric(w) + "  " + clock(e.T) + " "
	name := " " + e.phase().name[w.Lang]
	if x+strW(name)+strW(r) >= v.W { // narrow: the step matters more than the number
		r = clock(e.T) + " "
	}
	room := v.W - strW(r) - 1
	n := 0
	for _, p := range e.def().phases {
		n += strW(p.name[w.Lang]) + 4
	}
	if x+n < room { // every step, or only the current one when it is tight
		for i, p := range e.def().phases {
			g, st := " ○ ", fg(mix(dark, hex(0xffffff), .5))
			if i < e.Phase || e.last() {
				g, st = " ✔ ", fg(mix(evGreen, hex(0xffffff), .3))
			} else if i == e.Phase {
				g, st = " "+string(brSpin[int(e.T*10)%len(brSpin)])+" ", white.bold()
			}
			x = v.Text(x, 0, g+p.name[w.Lang]+" ", st)
		}
	} else if x+strW(name) < room {
		x = v.Text(x, 0, name, white)
	}
	if x < room {
		v.Right(0, r, white.bold())
	}
}

// ring sends a wave of color from the center of the screen after each phase change.
func (e *Event) ring(b *Buf) {
	if e.wave <= 0 {
		return
	}
	front := (1 - e.wave) * 1.35
	c := e.phase().col
	cx, cy := float64(b.W)/2, float64(b.H)/2
	for i := range b.C {
		dx, dy := (float64(i%b.W)-cx)/cx, (float64(i/b.W)-cy)/cy
		g := 1 - math.Abs(math.Sqrt((dx*dx+dy*dy)/2)-front)*6
		if g <= 0 {
			continue
		}
		s := &b.C[i].S
		if s.Fg == 0 {
			s.Fg = cWhite
		}
		if s.Bg == 0 {
			s.Bg = hex(0x101218)
		}
		s.Fg, s.Bg = mix(s.Fg, c, g*.8), mix(s.Bg, c, g*.4)
	}
}

// launch is the countdown in the middle of the screen before a release.
func (e *Event) launch(v View) {
	if e.Kind != EvRelease || e.Phase != 1 || v.H < 14 || v.W < 34 {
		return
	}
	s := fmt.Sprint(e.countdown())
	c := e.phase().col
	y := (v.H - 9) / 2
	t := v.Sub((v.W-30)/2, y, 30, 9)
	t.Fill(hex(0x171208))
	t.Box(e.P.Name+" "+e.ver, fg(c), fg(hex(0xffffff)).bold(), true)
	x := (v.W - len(s)*8 + 2) / 2
	if x+len(s)*8 > v.W-34 { // big draws narrow digits then
		x = (v.W - len(s)*4 + 1) / 2
	}
	big(v, x, y+2, s, hex(0xffffff), c)
}

// evPanel is the pane that replaces something less urgent during an event.
type evPanel struct{ w *World }

func (p evPanel) Update(float64) {}
func (p evPanel) Title() string {
	e := p.w.Ev
	if e == nil {
		return ""
	}
	return []string{p.w.tr("상황실", "war room"), p.w.tr("머지 큐", "merge queue"), p.w.tr("출시 관제", "launch control")}[e.Kind] + " · " + e.P.Name
}
func (p evPanel) Draw(v View) {
	e := p.w.Ev
	if e == nil || v.W < 8 || v.H < 2 {
		return
	}
	switch e.Kind {
	case EvOutage:
		e.warRoom(v, p.w)
	case EvMerge:
		e.mergeQueue(v, p.w)
	default:
		e.launchControl(v, p.w)
	}
}

func (e *Event) warRoom(v View, w *World) {
	c := e.phase().col
	v.Text(0, 0, e.metric(w), fg(c).bold())
	names := []string{e.P.Name, "api-gateway", "auth", "payments", "edge-cache"}
	rows := min(len(names), max(0, v.H-6))
	hist := min(len(e.since), max(0, v.H-rows-7))
	ph := v.H - 1 - rows - hist
	hot, cold := evRed, hex(0x4a1626)
	if e.bad(EvOutage) == 0 {
		hot, cold = evGreen, hex(0x123a2a)
	}
	plot(v.Sub(0, 1, v.W, ph), e.err, 0, .5, hot, cold, true)
	y := 1 + ph
	for i := range rows {
		b := e.bad(EvOutage) * []float64{1, .85, .45, .6, .3}[i]
		if e.Phase == 0 { // the failure spreads from the project outward
			b *= min(1, max(0, e.p()*2.5-float64(i)*.35))
		}
		g, s, sc := "●", w.tr("정상", "healthy"), evGreen
		if b > .7 {
			g, s, sc = "✗", w.tr("중단", "down"), evRed
		} else if b > .2 {
			g, s, sc = "▲", w.tr("지연", "degraded"), evAmber
		}
		x := v.Text(0, y+i, g+" ", fg(sc))
		x = v.Text(x, y+i, pad(names[i], 16), fg(cWhite))
		x = v.Text(x, y+i, pad(s, 10), fg(sc))
		f, r := bar(1-b, clamp(v.W-x-1, 0, 24))
		x = v.Text(x, y+i, f, fg(sc))
		v.Text(x, y+i, r, fg(cFaint))
	}
	from := len(e.since) - hist
	for i := range hist {
		k := from + i
		p := e.def().phases[k]
		x := v.Text(0, y+rows+i, "+"+clock(e.since[k])+" ", fg(cDim))
		v.Text(x, y+rows+i, p.name[w.Lang], fg(p.col))
	}
}

func (e *Event) mergeQueue(v View, w *World) {
	m, k, n := e.merged(), e.conflicts(), len(e.jobs)
	h := v.H - 1
	from := clamp(max(m-h/2, b2i(e.Phase == 0)*(k-h+1)), 0, max(0, n-h))
	for y := range min(h, n-from) {
		i := from + y
		g, s, c := "○", w.tr("대기", "queued"), cDim
		switch {
		case i < m:
			g, s, c = "✔", w.tr("병합됨", "merged"), evGreen
		case e.Phase == 2 && i < m+3:
			g, s, c = string(brSpin[int(e.T*10+float64(i)*3)%len(brSpin)]), w.tr("해결 중", "resolving"), evAmber
		case i < k:
			g, s, c = "✗", w.tr("충돌", "conflict"), evRed
		}
		x := v.Text(0, y, g+" ", fg(c))
		x = v.Text(x, y, fmt.Sprintf("#%d ", e.jobs[i].pr), fg(cBlue))
		x = v.Text(x, y, pad(s, 10), fg(c))
		v.Text(x, y, cut(e.jobs[i].name, v.W-x), fg(cWhite))
	}
	t := " " + e.metric(w)
	f, r := bar(float64(m)/float64(n), max(0, v.W-strW(t)))
	x := v.Text(0, v.H-1, f, fg(evGreen))
	x = v.Text(x, v.H-1, r, fg(mix(cFaint, evRed, e.bad(EvMerge)*.6)))
	v.Text(x, v.H-1, t, fg(cWhite).bold())
}

func (e *Event) launchControl(v View, w *World) {
	c := e.phase().col
	v.Text(0, 0, e.ver+"  "+e.metric(w), fg(c).bold())
	if e.Phase < 2 {
		gates := evGates[w.Lang]
		d := e.done(0, len(gates))
		from := clamp(d-(v.H-1)/2, 0, max(0, len(gates)-v.H+1))
		for y := 1; y < v.H && from+y-1 < len(gates); y++ {
			i := from + y - 1
			g, gc, tc := "○", cFaint, cDim
			if i < d {
				g, gc, tc = "✔", evGreen, cWhite
			} else if i == d {
				g, gc, tc = string(brSpin[int(e.T*10)%len(brSpin)]), evAmber, cWhite
			}
			v.Text(0, y, g+" ", fg(gc))
			v.Text(2, y, cut(gates[i], v.W-2), fg(tc))
			if i < d && v.W > 30 {
				v.Text(26, y, "GO", fg(evGreen).bold())
			}
		}
		return
	}
	// regions fill up one after another
	p := 1.0
	if e.Phase == 2 {
		p = e.p()
	}
	n := min(len(evRegions), v.H-1)
	for i := range n {
		q := min(1, max(0, p*float64(n+2)/2.5-float64(i)*.4))
		rc := mix(evBlue, evGreen, q)
		x := v.Text(0, 1+i, pad(evRegions[i], 16), fg(cWhite))
		f, r := bar(q, max(0, v.W-x-6))
		x = v.Text(x, 1+i, f, fg(rc))
		x = v.Text(x, 1+i, r, fg(cFaint))
		v.Text(x+1, 1+i, fmt.Sprintf("%3d%%", int(q*100)), fg(rc))
	}
	for i := range (v.H - 1 - n) * v.W / 6 * b2i(e.last()) { // fireworks in the space below
		k := i*7919 + 13
		b := math.Sin(e.T*4 + float64(k%17))
		if b > 0 {
			cs := []Color{evGreen, evAmber, evViolet, evBlue, hex(0xff6ac1)}
			v.Set(k%v.W, 1+n+k/v.W%(v.H-1-n), []rune("·✦*•")[k%4], fg(mix(hex(0x101218), cs[k%5], b)))
		}
	}
}
