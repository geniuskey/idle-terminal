package main

import (
	"fmt"
	"math/rand/v2"
	"strings"
)

// Project is the fictional repository an agent works on.
type Project struct {
	Name, Lang, Desc string
	Nouns            []string // space-separated words, re-cased per language
	Dirs             []string
}

func pj(name, lang, desc, nouns, dirs string) Project {
	return Project{name, lang, desc, strings.Split(nouns, ","), strings.Split(dirs, ",")}
}

var projects = []Project{
	pj("yield-oracle", "py", "wafer yield prediction", "wafer map,die bin,defect cluster,lot history,etch recipe,overlay error,probe card,spatial signature,kill ratio", "yield_oracle/models,yield_oracle/features,yield_oracle/ingest"),
	pj("hbm-phy", "sv", "HBM4 controller RTL", "bank group,refresh scheduler,write leveling,ecc syndrome,read fifo,row buffer,lane margin,credit counter,cmd arbiter", "rtl/ctrl,rtl/phy,rtl/ecc"),
	pj("litho-sim", "cpp", "EUV lithography simulator", "aerial image,mask stack,resist profile,pupil function,source map,dose matrix,edge contour,kernel cache", "src/optics,src/resist,src/opc"),
	pj("ferrOS", "rust", "microkernel OS", "page table,run queue,capability slot,irq router,vm region,ipc channel,slab cache,futex bucket,dma ring", "kernel/mm,kernel/sched,kernel/ipc"),
	pj("quasar-db", "rust", "distributed SQL database", "raft log,sst block,mvcc snapshot,range lease,write batch,bloom filter,query plan,hash join,wal segment", "crates/storage,crates/raft,crates/exec"),
	pj("lumen", "rust", "GPU path tracer", "bvh node,light sample,ray packet,material graph,denoise pass,volume grid,camera path,tile queue", "src/render,src/accel,src/shading"),
	pj("orbit-guidance", "cpp", "rocket landing guidance", "thrust vector,state estimate,descent profile,imu sample,fin command,trajectory node,ignition window,slosh mode", "src/gnc,src/nav,src/control"),
	pj("tinygrad-wasm", "zig", "browser ML runtime", "tensor view,op graph,shader module,buffer pool,shape tracker,kernel fusion,memory plan", "src/ir,src/codegen,src/runtime"),
	pj("meshd", "go", "service mesh data plane", "route table,circuit breaker,endpoint set,retry budget,tls session,health probe,rate limiter,xds snapshot", "internal/proxy,internal/xds,internal/lb"),
	pj("kube-shepherd", "go", "autoscaling k8s operator", "node pool,pod disruption,scale decision,reconcile loop,drain plan,metric window,lease holder", "controllers,pkg/scaler,pkg/drain"),
	pj("storefront-next", "ts", "commerce platform", "cart session,checkout flow,price rule,inventory hold,coupon stack,shipping quote,order timeline,search facet", "src/app,src/features/checkout,src/lib"),
	pj("figmatic", "ts", "multiplayer design canvas", "vector path,crdt patch,cursor presence,layer tree,snap guide,undo stack,font atlas,selection box", "packages/canvas,packages/sync,packages/ui"),
	pj("pulse-ios", "swift", "health tracking app", "heart rate,sleep stage,workout session,widget entry,sync token,ring progress,health sample", "Pulse/Features,Pulse/Services,PulseKit/Sources"),
	pj("transit-kt", "kt", "realtime transit app", "stop time,vehicle position,route shape,trip update,fare zone,transfer hint,arrival estimate", "app/src/main/java/feature,core/data,core/model"),
	pj("fold-engine", "py", "protein structure model", "residue pair,msa block,torsion angle,distance map,template hit,attention bias,ligand pose", "fold/model,fold/data,fold/geometry"),
	pj("drive-stack", "cpp", "autonomous driving planner", "lane graph,occupancy grid,cost volume,lidar sweep,track hypothesis,merge gap,path spline,ego state", "planning/src,perception/src,localization/src"),
	pj("alpha-forge", "rust", "low-latency trading engine", "order book,fill report,risk limit,market tick,quote ladder,position ledger,latency probe", "engine/src/book,engine/src/risk,engine/src/feed"),
	pj("zk-rollup", "rust", "zero-knowledge prover", "witness table,polynomial commit,lookup argument,merkle path,proof batch,field element,constraint system", "prover/src,circuits/src,verifier/src"),
	pj("retro-synth", "cpp", "analog synth plugin", "voice bank,filter ladder,wavetable frame,lfo phase,envelope stage,delay line,mod matrix", "Source/DSP,Source/Voices,Source/UI"),
	pj("voxel-realm", "zig", "voxel game engine", "chunk mesh,light flood,biome noise,entity slot,physics body,greedy quad,region file", "src/world,src/render,src/physics"),
	pj("edge-lm", "py", "small language model training", "token batch,optimizer state,eval harness,data shard,checkpoint index,reward sample,tokenizer merge,loss mask", "edge_lm/train,edge_lm/data,edge_lm/eval"),
	pj("qubit-lab", "py", "quantum circuit compiler", "gate schedule,noise channel,qubit layout,pauli string,swap route,pulse shape,syndrome graph", "qubit_lab/transpile,qubit_lab/sim,qubit_lab/qec"),
	pj("ledger-core", "kt", "core banking ledger", "journal entry,account balance,settlement batch,idempotency key,interest accrual,audit trail,payment intent", "ledger/src/main,settlement/src/main,common/src/main"),
	pj("warehouse-sql", "sql", "analytics warehouse", "daily revenue,user cohort,order fact,session funnel,churn signal,campaign spend,inventory snapshot", "models/marts,models/staging,models/intermediate"),
	pj("nimbus-tf", "go", "multi-cloud provisioner", "state lock,resource graph,drift report,provider schema,plan diff,secret ref,module cache", "internal/graph,internal/state,internal/provider"),
	pj("browser-zero", "rust", "web browser from scratch", "layout box,style rule,paint layer,dom node,event target,text run,flex line,hit region,fetch task", "engine/layout,engine/css,engine/paint"),
	pj("storm-cast", "py", "neural weather model", "pressure level,wind field,ensemble member,grid patch,radar frame,boundary layer,precip mask", "stormcast/model,stormcast/assim,stormcast/io"),
	pj("robo-hand", "cpp", "dexterous robot control", "joint torque,grasp pose,tactile frame,contact patch,servo bus,impedance gain,finger chain", "control/src,kinematics/src,drivers/src"),
	pj("agent-os", "ts", "agent orchestration runtime", "tool call,context window,task graph,memory shard,worker lease,prompt cache,handoff note,eval trace", "packages/runtime,packages/planner,packages/tools"),
	pj("jit-lang", "rust", "optimizing JIT compiler", "basic block,phi node,live range,inline cache,register map,type feedback,deopt frame,loop header", "crates/ir,crates/opt,crates/backend"),
	pj("shader-park", "wgsl", "realtime shader playground", "noise octave,sdf scene,shadow ray,color ramp,fog density,normal map,bloom level", "shaders/scene,shaders/post,shaders/lib"),
	pj("sat-link", "zig", "satellite ground station", "telemetry frame,doppler shift,pass window,symbol clock,viterbi path,antenna track,beacon packet", "src/dsp,src/link,src/orbit"),
	pj("video-forge", "cpp", "AV1 encoder", "motion vector,transform block,rate model,tile group,loop filter,reference frame,entropy context", "src/enc,src/common,src/simd"),
	pj("med-vision", "py", "radiology imaging pipeline", "scan volume,lesion mask,slice stack,dicom series,contrast phase,report draft,anomaly score", "medvision/seg,medvision/io,medvision/serve"),
	pj("chat-scale", "go", "10M-connection chat server", "presence shard,fanout queue,read receipt,session ticket,message index,typing signal,push token", "internal/gateway,internal/fanout,internal/store"),
	pj("cad-kernel", "cpp", "parametric CAD kernel", "nurbs surface,half edge,fillet chain,boolean op,sketch constraint,face loop,tolerance zone", "kernel/brep,kernel/nurbs,kernel/solver"),
}

type langInfo struct {
	Name, Ext, Test, Build, Lint, Bench string
	Camel                               bool
}

var langs = map[string]langInfo{
	"rust":  {"Rust", "rs", "cargo nextest run", "cargo build --release", "cargo clippy --all-targets -- -D warnings", "cargo bench --bench hot_path", false},
	"go":    {"Go", "go", "go test -race ./...", "go build ./...", "golangci-lint run", "go test -bench=. -benchmem ./internal/...", true},
	"ts":    {"TypeScript", "ts", "pnpm vitest run", "pnpm build", "pnpm tsc --noEmit && pnpm eslint .", "pnpm vitest bench", true},
	"py":    {"Python", "py", "uv run pytest -q", "uv build", "uv run ruff check . && uv run mypy .", "uv run python -m bench.run --suite core", false},
	"cpp":   {"C++", "cpp", "ctest --test-dir build -j16", "cmake --build build -j16", "clang-tidy -p build $(git diff --name-only)", "./build/bench/hot_path --benchmark_min_time=2s", false},
	"sv":    {"SystemVerilog", "sv", "make sim TEST=regress SEED=random", "make synth CORNER=ss_0p72v_125c", "verilator --lint-only -Wall -f rtl.f", "make sta REPORT=wns", false},
	"swift": {"Swift", "swift", "swift test --parallel", "xcodebuild -scheme Pulse build", "swiftlint --strict", "swift package benchmark", true},
	"kt":    {"Kotlin", "kt", "./gradlew test", "./gradlew assembleRelease", "./gradlew detekt ktlintCheck", "./gradlew jmh", true},
	"zig":   {"Zig", "zig", "zig build test --summary all", "zig build -Doptimize=ReleaseFast", "zig fmt --check src", "zig build bench", true},
	"sql":   {"SQL", "sql", "dbt test --select state:modified+", "dbt run --select state:modified+", "sqlfluff lint models", "dbt run --full-refresh --vars '{bench: true}'", false},
	"wgsl":  {"WGSL", "wgsl", "cargo test -p shader-tests", "naga shaders --validate all", "naga shaders --strict", "cargo run -r --bin gpu-bench", false},
}

func words(noun string) []string { return strings.Fields(noun) }
func snake(n string) string      { return strings.ReplaceAll(n, " ", "_") }
func pascal(n string) string {
	var b strings.Builder
	for _, w := range words(n) {
		b.WriteString(strings.ToUpper(w[:1]) + w[1:])
	}
	return b.String()
}
func camel(n string) string { p := pascal(n); return strings.ToLower(p[:1]) + p[1:] }

func (p *Project) info() langInfo { return langs[p.Lang] }
func (p *Project) file(noun string) string {
	n := snake(noun)
	switch p.Lang {
	case "ts":
		n = strings.ReplaceAll(noun, " ", "-")
	case "swift", "kt":
		n = pascal(noun)
	}
	return pick(p.Dirs) + "/" + n + "." + p.info().Ext
}

var verbs = strings.Fields("resolve commit merge flush rebuild validate encode decode schedule allocate project reduce prune sample align balance refresh collect dispatch evict compact snapshot replay normalize fuse lower lift partition stitch hydrate reconcile speculate promote rotate drain probe settle")

// Vocab supplies slot values; a small pool keeps identifiers recurring inside one snippet.
type Vocab struct {
	p     *Project
	noun  string
	nouns []string
	meths []string
}

func newVocab(p *Project, noun string) *Vocab {
	v := &Vocab{p: p, noun: noun, nouns: []string{noun}}
	for _, i := range rand.Perm(len(p.Nouns)) {
		if len(v.nouns) < 3 && p.Nouns[i] != noun {
			v.nouns = append(v.nouns, p.Nouns[i])
		}
	}
	for range 3 {
		v.meths = append(v.meths, pick(verbs)+" "+pick(words(pick(v.nouns))))
	}
	return v
}

func (v *Vocab) id(n string) string {
	if v.p.info().Camel {
		return camel(n)
	}
	return snake(n)
}

// fill replaces $x slots. A slot letter only counts when no lowercase letter or digit follows it.
func (v *Vocab) fill(t string) string {
	var b strings.Builder
	types := rand.Perm(len(v.nouns)) // two $T in one template name different types
	nt := 0
	for i := 0; i < len(t); i++ {
		if t[i] != '$' || i+1 >= len(t) || (i+2 < len(t) && (t[i+2] >= 'a' && t[i+2] <= 'z' || t[i+2] >= '0' && t[i+2] <= '9')) {
			b.WriteByte(t[i])
			continue
		}
		s := ""
		switch t[i+1] {
		case 'N':
			s = v.noun
		case 'O':
			s = pick(v.nouns)
		case 'T':
			s = pascal(v.nouns[types[nt%len(types)]])
			nt++
		case 'v':
			s = v.id(pick(v.nouns))
		case 'w':
			s = pick(words(pick(v.nouns)))
		case 'm':
			s = v.id(pick(v.meths))
		case 'M':
			s = pascal(pick(v.meths))
		case 'K':
			s = strings.ToUpper(snake(pick(v.nouns)))
		case 'F':
			s = v.p.file(pick(v.nouns))
		case 'P':
			s = v.p.Name
		case 'n':
			s = fmt.Sprint(ri(2, 48))
		case 'k':
			s = fmt.Sprint(1 << ri(3, 12))
		case 'b':
			s = comma(int64(ri(1200, 980000)))
		case 'x':
			s = fmt.Sprintf("%.3f", rf(0.01, 0.99))
		case 'y':
			s = fmt.Sprintf("%.1f", rf(1.2, 9.8))
		case 'p':
			s = fmt.Sprint(ri(12, 94))
		case 'h':
			s = "0x" + hexs(4)
		case 'z':
			s = pick([]string{"0", "1", "2", "7", "15", "31", "63"})
		default:
			b.WriteByte('$')
			continue
		}
		b.WriteString(s)
		i++
	}
	return b.String()
}

func isAlnum(c byte) bool {
	return c >= '0' && c <= '9' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z'
}

// Prose, indexed by language: [0] Korean, [1] English.
type phrases [2][]string

var prompts = phrases{{
	"$N 처리할 때 p99가 $n ms까지 튀는데 원인 찾아서 고쳐줘",
	"$N 모듈 처음부터 다시 설계해줘. 할당은 0으로, 테스트도 같이",
	"$F 이 파일 너무 커졌어. 책임별로 쪼개고 동작은 그대로 유지해줘",
	"$N 쪽에 동시성 버그 있는 것 같아. 재현 테스트부터 만들고 수정해줘",
	"$N 지원 추가해줘. 기존 $O 인터페이스는 깨지지 않게",
	"$N 메모리 사용량 $p% 줄여봐. 벤치마크로 증명해줘",
	"어제 배포 이후 $N 에러율이 올랐어. 롤백 말고 제대로 고치자",
	"$N 퍼징 돌려서 나오는 크래시 전부 잡아줘",
	"$O 의존성 걷어내고 $N 직접 구현하자. 더 빠르게 만들 수 있지?",
	"$N 알고리즘을 SIMD로 바꿔줘. 최소 $y배는 빨라져야 해",
	"$N 관련 TODO 전부 처리하고 PR까지 올려줘",
	"테스트 커버리지 $p%밖에 안 돼. $N 위주로 엣지 케이스 채워줘",
	"$N 캐시 무효화 로직이 이상해. 불변식부터 정리하고 고쳐줘",
	"프로덕션에서 $N 작업이 가끔 두 번 처리돼. 멱등하게 만들어줘",
	"$N 하위 호환 유지하면서 v2 포맷으로 무중단 마이그레이션해줘",
	"이거 논문에 나온 방식으로 $N 다시 짜줘. 정확도 손실 없이",
	"$N 관측성이 너무 부족해. 트레이스랑 메트릭 붙여줘",
	"좋아. 이제 $N까지 확장하고 전체 회귀 테스트 돌려줘",
	"$N 보안 점검해줘. 입력 검증이랑 권한 체크 위주로",
	"내가 자는 동안 $N 끝까지 완성해놔. 막히면 알아서 판단해",
}, {
	"p99 spikes to $n ms on the $N path. Find out why and fix it",
	"redesign the $N module from scratch: zero allocations, with tests",
	"$F got too big. split it by responsibility, keep behavior identical",
	"I think there is a race in $N. write a repro test first, then fix",
	"add $N support without breaking the existing $O interface",
	"cut $N memory by $p% and prove it with a benchmark",
	"error rate on $N went up after yesterday's deploy. fix forward, no rollback",
	"fuzz $N and fix every crash you find",
	"drop the $O dependency and write our own $N. we can be faster",
	"vectorize the $N kernel. I want at least $y x",
	"clear every TODO around $N and open a PR",
	"coverage is only $p%. fill in the edge cases for $N",
	"$N cache invalidation looks wrong. write down the invariants, then fix",
	"$N is sometimes processed twice in prod. make it idempotent",
	"migrate $N to the v2 format with zero downtime",
	"finish $N while I sleep. use your judgment if you get stuck",
}}

var sayExplore = phrases{{
	"먼저 $N 관련 코드 경로와 호출 지점을 파악하겠습니다.",
	"구조를 이해하기 위해 $O 구현과 테스트를 같이 읽어보겠습니다.",
	"$N 데이터가 어디서 생성되고 어디서 소비되는지부터 추적합니다.",
	"최근 커밋에서 $O 쪽이 바뀌었네요. 거기서부터 살펴보겠습니다.",
	"추측하지 않고 프로파일부터 확인하겠습니다.",
}, {
	"I'll start by mapping the $N code path and its callers.",
	"Let me read the $O implementation alongside its tests.",
	"First, tracing where each $N is created and where it is consumed.",
	"$O changed in recent commits. Starting there.",
	"Not guessing here: profiling first.",
}}

var sayFound = phrases{{
	"원인을 찾았습니다. `$m`에서 락을 잡은 채로 $O 전체를 순회합니다. 항목이 $b개를 넘으면 바로 병목이 됩니다.",
	"문제는 `$F` 파일입니다. 경계 조건에서 $O 값을 한 번 더 읽고 있고, 그 값이 이미 해제된 상태일 수 있습니다.",
	"핫패스의 $p%가 `$m` 한 곳에서 소모됩니다. 매번 새로 할당하는 대신 버퍼를 재사용하면 됩니다.",
	"두 경로가 서로 다른 순서로 락을 잡습니다. 순서를 통일하고 불변식을 타입으로 강제하겠습니다.",
	"기존 설계는 $O 목록이 항상 정렬되어 있다고 가정하는데, 재시도 경로에서는 그 가정이 깨집니다.",
	"`$T`, `$T` 두 타입이 같은 상태를 따로 들고 있습니다. 단일 소스로 합치면 버그 자체가 사라집니다.",
}, {
	"Found it. `$m` walks every $O while holding the lock; past $b entries it becomes the bottleneck.",
	"The problem is in `$F`: at the boundary it reads $O one extra time, and that value may already be freed.",
	"$p% of the hot path is spent in `$m`. Reusing the buffer removes the allocation entirely.",
	"Two paths take the locks in different orders. I'll unify the order and encode the invariant in the type.",
	"The design assumes $O is always sorted, which the retry path violates.",
	"`$T` and `$T` each keep their own copy of the same state. One source of truth removes the bug.",
}}

var sayImpl = phrases{{
	"이제 `$m` 구현에 들어갑니다.",
	"핵심 로직을 `$T` 타입으로 분리하고 호출부를 옮기겠습니다.",
	"다음은 $O 쪽입니다. 기존 시그니처는 유지합니다.",
	"배치 크기를 $k개로 두고 캐시 라인에 맞춰 정렬하겠습니다.",
	"회귀를 막기 위해 실패하는 테스트를 먼저 추가합니다.",
	"여기까지 좋습니다. 이제 경계 조건을 처리합니다.",
	"타입이 의도를 드러내도록 `$T` 타입을 도입합니다.",
}, {
	"Now implementing `$m`.",
	"Pulling the core logic into `$T` and moving the callers over.",
	"Next up is $O. The existing signature stays.",
	"Setting the batch size to $k and aligning to cache lines.",
	"Adding a failing test first to lock in the behavior.",
	"Good so far. Handling the boundary conditions now.",
	"Introducing `$T` so the types carry the intent.",
}}

var sayFail = phrases{{
	"테스트 하나가 실패합니다. 제 수정이 $O 의 빈 입력을 놓쳤네요. 고치겠습니다.",
	"흥미롭네요. 기존에 숨어 있던 버그가 드러났습니다. `$m`의 순서 문제입니다.",
	"시드에 따라 실패합니다. 타이밍 의존성이 남아 있다는 뜻이라 근본 원인을 제거하겠습니다.",
	"기대값이 틀린 게 아니라 구현이 틀렸습니다. 오프바이원입니다.",
}, {
	"One test fails: my change missed empty $O input. Fixing.",
	"Interesting, this exposed a latent bug: an ordering issue in `$m`.",
	"It fails depending on the seed, so a timing dependency remains. Removing the root cause.",
	"The expectation is right and the implementation is wrong. Off by one.",
}}

var sayDone = phrases{{
	"완료했습니다. $N 처리량이 $y배 빨라졌고 p99는 $n ms로 내려왔습니다. 전체 테스트 통과, 공개 API 변경은 없습니다.",
	"모두 끝났습니다. `$m`의 할당이 0이 되었고 피크 메모리는 $p% 줄었습니다. 재현 테스트도 회귀 스위트에 넣었습니다.",
	"수정과 검증을 마쳤습니다. 원인은 `$T`의 이중 소유였고, 이제 컴파일 타임에 막힙니다. $b회 반복 실행에서 실패 0건입니다.",
	"PR을 올렸습니다. 커밋을 리뷰하기 쉽게 나눴고, 롤아웃은 플래그 뒤에 두었습니다. CI는 전부 초록불입니다.",
}, {
	"Done. $N throughput is $y x higher and p99 is down to $n ms. All tests pass, no public API changes.",
	"All finished. `$m` no longer allocates and peak memory dropped $p%. The repro is now in the regression suite.",
	"Fixed and verified. `$T` had two owners; the compiler now rejects that. Zero failures in $b runs.",
	"PR is up, split into reviewable commits with rollout behind a flag. CI is green.",
}}

var todoT = phrases{{
	"$N 호출 경로 분석", "실패 재현 테스트 작성", "`$T` 설계 및 구현", "`$m` 핫패스 최적화", "$O 연동부 수정", "엣지 케이스 테스트 추가", "벤치마크 전후 비교", "문서와 변경 로그 갱신", "$O 마이그레이션 처리", "린트와 타입 체크",
}, {
	"Trace $N call paths", "Write failing repro test", "Design and implement `$T`", "Optimize `$m` hot path", "Update $O integration", "Cover edge cases", "Benchmark before and after", "Update docs and changelog", "Handle $O migration", "Lint and type check",
}}

var thoughts = phrases{{
	"$O 목록이 비어 있을 때를 먼저 생각해보자. `$m` 쪽은 최소 한 개를 가정하고 있다. 그러면 재시도 경로에서는…",
	"두 가지 방법이 있다. 락을 쪼개거나, 스냅샷을 읽거나. 읽기가 압도적으로 많으니 스냅샷이 맞다.",
	"테스트는 통과하지만 이유를 설명할 수 없으면 고친 게 아니다. 불변식을 다시 확인하자.",
	"캐시 미스가 $p%다. 구조체 배열을 배열 구조체로 바꾸면 순회가 선형이 된다.",
}, {
	"What happens when $O is empty? `$m` assumes at least one entry. On the retry path that means…",
	"Two options: split the lock or read a snapshot. Reads dominate, so the snapshot wins.",
	"The test passes, but if I can't explain why, it isn't fixed. Rechecking the invariant.",
	"Cache misses at $p%. Switching to struct-of-arrays makes the scan linear.",
}}

var commitT = []string{
	"feat($w): add $N support", "fix($w): avoid double $w on retry", "perf($w): make $m allocation-free", "refactor($w): extract $T", "test($w): cover empty $O", "fix($w): close race in $m", "perf($w): batch $O by $k", "feat($w): stream $O incrementally", "chore($w): drop unused $w path", "docs($w): explain $N invariants", "feat($w): zero-downtime $w migration",
}
