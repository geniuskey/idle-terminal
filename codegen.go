package main

import "strings"

type codeT struct {
	heads, stmts, tails []string
	com                 string
}

var codeTs = map[string]codeT{
	"rust": {[]string{"pub fn $m(&mut self, $v: &$T) -> Result<$T> {", "pub async fn $m(&self, $v: Arc<$T>) -> anyhow::Result<()> {", "impl<'a> Iterator for $T<'a> {\n    type Item = &'a $T;\n    fn next(&mut self) -> Option<Self::Item> {", "#[inline]\nunsafe fn $m($v: *mut $T, len: usize) -> usize {"},
		[]string{"let $v = self.$v.read().await;", "let mut $v = Vec::with_capacity($k);", "if $v.len() > $k {\n    return Err(Error::$T { limit: $k });\n}", "for ($w, slot) in self.$v.iter_mut().enumerate() {\n    slot.$w = $w.wrapping_mul($h);\n}", "let $v = match self.$m(&$v) {\n    Some(hit) => hit,\n    None => return Ok(Default::default()),\n};", "self.$v.fetch_add(1, Ordering::Release);", "debug_assert!($v.is_sorted(), \"$O must stay sorted\");", "let $w = $v.chunks_exact($k).map(|c| c.iter().sum::<u64>()).max();", "tracing::debug!(?$v, \"$m\");", "tokio::select! {\n    _ = self.shutdown.notified() => return Ok(()),\n    r = self.$m() => r?,\n}", "$v.retain(|e| e.epoch >= self.epoch);", "std::mem::swap(&mut self.$v, &mut $v);", "let guard = self.$v.lock().unwrap_or_else(|e| e.into_inner());"},
		[]string{"Ok(())\n}", "self.$m()\n}"}, "//"},
	"go": {[]string{"func (s *$T) $M(ctx context.Context, $v *$T) error {", "func $M[K comparable, V any]($v map[K]V, limit int) []V {", "func new$T(cfg Config) (*$T, error) {"},
		[]string{"s.mu.Lock()\ndefer s.mu.Unlock()", "if err := s.$m(ctx); err != nil {\n\treturn fmt.Errorf(\"$m: %w\", err)\n}", "$v := make([]$T, 0, $k)", "for i := range $v {\n\tif $v[i].expired(now) {\n\t\tcontinue\n\t}\n\tout = append(out, $v[i])\n}", "select {\ncase s.$v <- item:\ncase <-ctx.Done():\n\treturn ctx.Err()\n}", "$v, ok := s.$v.Load(key)\nif !ok {\n\treturn ErrNo$T\n}", "g, ctx := errgroup.WithContext(ctx)\ng.SetLimit($n)", "metrics.$T.Observe(time.Since(start).Seconds())", "defer func() { s.$v.Put(buf[:0]) }()", "atomic.AddInt64(&s.$v, 1)", "sort.Slice($v, func(i, j int) bool { return $v[i].seq < $v[j].seq })"},
		[]string{"return nil\n}", "return s.$m(ctx)\n}"}, "//"},
	"ts": {[]string{"export async function $m($v: $T, opts: $TOptions = {}): Promise<$T[]> {", "export const use$T = (id: string) => {", "export class $T extends Emitter<$TEvents> {\n  $m($v: ReadonlyArray<$T>) {"},
		[]string{"const $v = await this.$v.get(id);", "if (!$v) throw new $TError(`missing ${id}`);", "const $v = useMemo(() => $m(items), [items]);", "const next = $v.filter((it) => it.version > since).map($m);", "for await (const chunk of stream) {\n  $v.push(decoder.decode(chunk, { stream: true }));\n}", "const { data, isPending } = useQuery({\n  queryKey: ['$v', id],\n  queryFn: () => api.$m(id),\n  staleTime: $k,\n});", "await db.transaction(async (tx) => {\n  await tx.insert($v).values(rows).onConflictDoNothing();\n});", "return () => controller.abort();", "const $w = Math.min($n, retries) * 2 ** attempt;", "this.emit('$w', { id, at: performance.now() });", "queueMicrotask(() => this.$m());", "const $v = structuredClone(state.$v);"},
		[]string{"return $v;\n}", "return { ok: true, value: $v };\n}"}, "//"},
	"py": {[]string{"def $m(self, $v: Tensor, *, eps: float = 1e-6) -> Tensor:", "async def $m($v: list[$T], limit: int = $k) -> dict[str, float]:", "@dataclass(slots=True)\nclass $T:\n    $v: np.ndarray\n\n    def $m(self) -> np.ndarray:", "@torch.compile\ndef $m(x: Tensor, $v: Tensor) -> Tensor:"},
		[]string{"b, n, d = x.shape", "$v = rearrange($v, \"b (h n) d -> b h n d\", h=self.heads)", "mask = torch.isfinite($v) & ($v > $x)", "$v = F.scaled_dot_product_attention(q, k, v, attn_mask=mask)", "with torch.no_grad():\n    $v = self.$v.lerp($v, $x)", "if $v.ndim != 3:\n    raise ValueError(f\"expected 3 dims, got {$v.shape}\")", "for step, batch in enumerate(loader):\n    loss = self.$m(batch).mean()\n    loss.backward()", "$v = df.groupby(\"$w\")[\"$w\"].rolling($n).mean()", "results = await asyncio.gather(*(self.$m(c) for c in chunks))", "$v = np.einsum(\"ij,jk->ik\", $v, kernel, optimize=True)", "logger.info(\"$m done\", extra={\"$w\": len($v)})", "$v = jnp.where(mask, $v, 0.0)", "score = roc_auc_score(y_true, model.predict_proba($v)[:, 1])"},
		[]string{"return $v", "return $v / $v.norm(dim=-1, keepdim=True).clamp_min(eps)"}, "#"},
	"cpp": {[]string{"auto $T::$m(std::span<const float> $v) noexcept -> Status {", "template <typename T, std::size_t N>\nconstexpr T $m(const std::array<T, N>& $v) {", "void $T::$m(const $T& $v, double dt) {"},
		[]string{"const auto $v = _mm256_loadu_ps(src + i);", "alignas(64) std::array<float, $k> $v{};", "for (std::size_t i = 0; i + 8 <= n; i += 8) {\n    acc = _mm256_fmadd_ps(acc, gain, load(i));\n}", "if (!$v.valid()) [[unlikely]] {\n    return Status::k$T;\n}", "std::scoped_lock lock{mutex_};", "auto it = std::ranges::lower_bound($v_, key, {}, &$T::id);", "$v_.reserve($k);", "const Eigen::Vector3d $v = R * (goal - state_.position);", "P_ = F * P_ * F.transpose() + Q * dt;", "std::unique_ptr<$T> $v = std::make_unique<$T>(cfg_);", "$v = std::clamp($v, -k$T, k$T);", "#pragma omp parallel for schedule(static)", "static_assert(sizeof($T) <= $k);"},
		[]string{"return Status::kOk;\n}", "}"}, "//"},
	"sv": {[]string{"module $v #(parameter int DEPTH = $k) (\n    input  logic clk_i, rst_ni,\n    output logic [$z:0] $v_o\n);", "always_ff @(posedge clk_i or negedge rst_ni) begin : $v_ff", "always_comb begin : $m_comb"},
		[]string{"if (!rst_ni) begin\n    $v_q <= '0;\nend else if ($w_en) begin\n    $v_q <= $v_d;\nend", "assign $v_ready = ~|$v_cnt & $w_gnt;", "unique case (state_q)\n    ST_IDLE:  state_d = req_i ? ST_$K : ST_IDLE;\n    ST_$K: state_d = done ? ST_IDLE : ST_$K;\n    default: state_d = ST_IDLE;\nendcase", "logic [$z:0] $v_d, $v_q;", "$v_d = $v_q ^ {$n{syndrome[$z]}};", "assert property (@(posedge clk_i) req_i |-> ##[1:$n] gnt_o);", "for (int i = 0; i < DEPTH; i++) begin\n    $v_mask[i] = $v_valid[i] & (tag[i] == addr_i);\nend", "$w_ptr <= $w_ptr + 1'b1;", "covergroup cg_$v @(posedge clk_i);"},
		[]string{"end", "endmodule"}, "//"},
	"swift": {[]string{"func $m(_ $v: [$T]) async throws -> $T {", "@Observable final class $TModel {", "struct $TView: View {\n    var body: some View {"},
		[]string{"guard let $v = await store.$v(for: id) else { throw $TError.missing }", "let $v = $v.sorted { $0.date < $1.date }", "async let $v = client.$m(limit: $n)", "withAnimation(.spring(duration: $x)) { $w += 1 }", "try await context.perform {\n    try context.save()\n}", "for try await sample in stream {\n    buffer.append(sample)\n}", "Chart($v) { LineMark(x: .value(\"t\", $0.date), y: .value(\"v\", $0.value)) }", "await MainActor.run { self.$v = $v }", "Task(priority: .utility) { await self.$m() }", ".task(id: $w) { await model.$m() }"},
		[]string{"return $v\n}", "}"}, "//"},
	"kt": {[]string{"suspend fun $m($v: List<$T>): Result<$T> = coroutineScope {", "@Transactional\nfun $m(command: $TCommand): $T {", "fun $m(): Flow<$T> = flow {"},
		[]string{"val $v = repository.find$T(id) ?: throw $TNotFound(id)", "require($v.amount > BigDecimal.ZERO) { \"$O must be positive\" }", "val $v = async(Dispatchers.IO) { api.$m() }", "_state.update { it.copy($v = $v, loading = false) }", "$v.groupBy { it.$w }.mapValues { (_, v) -> v.sumOf { it.amount } }", "when (val r = $m(id)) {\n    is Ok -> emit(r.value)\n    is Err -> log.warn { \"$m failed: ${r.error}\" }\n}", "mutex.withLock { $v[key] = value }", "events.publish($TChanged(id, version = $n))", "delay($k.milliseconds)", "check(debit == credit) { \"ledger out of balance\" }"},
		[]string{"}", "return $v\n}"}, "//"},
	"zig": {[]string{"pub fn $m(self: *Self, $v: []const $T) !usize {", "fn $m(comptime T: type, $v: []T) void {"},
		[]string{"const $v = try self.arena.alloc($T, $k);\nerrdefer self.arena.free($v);", "for ($v, 0..) |item, i| {\n    self.$v[i] = item.$w *% $h;\n}", "const $v: @Vector(8, f32) = @splat($x);", "if ($v.len == 0) return error.Empty$T;", "while (it.next()) |node| : (count += 1) {\n    try self.$m(node);\n}", "@prefetch(&$v[i + $n], .{ .rw = .read });", "std.debug.assert($v.len <= $k);", "const $w = @reduce(.Add, $v * $v);", "defer self.$v.unlock();", "switch (self.state) {\n    .$w => |*s| s.tick += 1,\n    else => unreachable,\n}"},
		[]string{"return $v.len;\n}", "}"}, "//"},
	"sql": {[]string{"with $v as (", "create or replace materialized view mart_$v as\nwith base as ("},
		[]string{"select user_id, date_trunc('day', created_at) as day, sum($w) as $v\nfrom {{ ref('stg_$v') }}\ngroup by 1, 2", "row_number() over (partition by user_id order by created_at desc) as rn", "left join $v using (user_id, day)", "where created_at >= current_date - interval '$n days'", "coalesce(sum($w) filter (where status = 'paid'), 0) as paid_$w", "percentile_cont(0.99) within group (order by $w) as p99_$w", "lag($w, 7) over (partition by region order by day) as prev_$w", "having count(distinct session_id) > $n", "qualify rn = 1"},
		[]string{")\nselect * from $v", ")\nselect day, $w from base order by day"}, "--"},
	"wgsl": {[]string{"@compute @workgroup_size(8, 8)\nfn $m(@builtin(global_invocation_id) id: vec3<u32>) {", "fn $m(p: vec3<f32>, $w: f32) -> f32 {", "@fragment\nfn fs_$w(in: VertexOut) -> @location(0) vec4<f32> {"},
		[]string{"let uv = (vec2<f32>(id.xy) + 0.5) / params.resolution;", "var $w = 0.0;", "for (var i = 0u; i < u32($n); i++) {\n    let d = scene_sdf(ro + rd * t);\n    if (d < 0.001) { break; }\n    t += d;\n}", "let n = normalize(cross(dpdx(p), dpdy(p)));", "color = mix(color, vec3<f32>($x, $x, $x), exp(-t * $x));", "$w += amp * noise(p * freq); amp *= 0.5; freq *= 2.02;", "let q = abs(p) - vec3<f32>($x);", "textureStore($v, id.xy, vec4<f32>(color, 1.0));", "let h = fract(sin(dot(p.xy, vec2<f32>(12.9898, 78.233))) * 43758.5453);"},
		[]string{"return $w;\n}", "}"}, "//"},
}

func splitIndent(s, ind string) []string {
	ls := strings.Split(strings.ReplaceAll(s, "\t", "    "), "\n")
	for i := range ls {
		ls[i] = ind + ls[i]
	}
	return ls
}

// genFunc writes one function of fresh code, n statements long.
func genFunc(v *Vocab, n int) []string {
	t := codeTs[v.p.Lang]
	head := splitIndent(v.fill(pick(t.heads)), "")
	last := head[len(head)-1]
	base := last[:len(last)-len(strings.TrimLeft(last, " "))]
	if v.p.Lang == "sv" && last == ");" {
		base = ""
	}
	ind := base + "    "
	if v.p.Lang == "ts" {
		ind = base + "  "
	}
	var out []string
	if chance(.45) {
		out = append(out, t.com+" "+v.fill(pick(codeComments)))
	}
	out = append(out, head...)
	prev := -1
	for range n {
		i := ri(0, len(t.stmts)-1)
		if i == prev {
			i = (i + 1) % len(t.stmts)
		}
		prev = i
		out = append(out, splitIndent(v.fill(t.stmts[i]), ind)...)
	}
	tail := splitIndent(v.fill(pick(t.tails)), "")
	for i := range tail {
		if i < len(tail)-1 || v.p.Lang == "py" {
			tail[i] = ind + tail[i]
		} else {
			tail[i] = base + tail[i]
		}
	}
	out = append(out, tail...)
	if base != "" && v.p.Lang != "py" {
		out = append(out, "}")
	}
	return out
}

var codeComments = []string{
	"Invariant: every $O is owned by exactly one $T.", "Hot path: no allocation below this line.", "$m is idempotent, so retries are safe.", "Batches of $k keep this inside L2.", "SAFETY: $O outlives the borrow; see $T.", "Falls back to a full scan when $O is cold.", "Order matters: $w before $w.", "Amortized O(1); worst case O(log n).",
}

// DiffLine: Op is ' ', '+' or '-'.
type DiffLine struct {
	Op byte
	No int
	T  string
}

func genDiff(v *Vocab, create bool) (d []DiffLine, plus, minus int) {
	src := genFunc(v, ri(3, 6))
	no := ri(8, 900)
	if create {
		no = 1
		src = append(append(src, ""), genFunc(v, ri(2, 4))...)
	}
	t := codeTs[v.p.Lang]
	from := ri(1, max(1, len(src)/3))
	to := len(src) - ri(1, 2)
	for i, s := range src {
		op := byte(' ')
		if create || i >= from && i < to {
			op = '+'
		}
		if i == from && !create {
			for _, o := range splitIndent(v.fill(pick(t.stmts)), "    ") {
				d = append(d, DiffLine{'-', no + minus, o})
				minus++
			}
		}
		d = append(d, DiffLine{op, no, s})
		if op == '+' {
			plus++
		}
		no++
	}
	return
}

// ---------------------------------------------------------------- highlighting

var keywords = func() map[string]bool {
	m := map[string]bool{}
	for _, k := range strings.Fields("fn pub let mut impl for in if else match return async await use struct enum trait type where while loop break continue unsafe const static move self Self crate mod ref as dyn " +
		"func package import var range defer go select case switch default map chan interface nil " +
		"export function class extends new throw try catch finally of typeof readonly this null undefined true false " +
		"def from with raise yield lambda not and or is None True False pass elif except global " +
		"auto void template typename constexpr noexcept namespace using private public protected virtual override unique " +
		"module endmodule begin end always_ff always_comb assign logic input output parameter posedge negedge assert property endcase covergroup int " +
		"guard some final suspend val fun when require check by errdefer comptime error orelse unreachable " +
		"create replace materialized view group order partition over left join using on having qualify coalesce sum count distinct row_number interval filter within lag") {
		m[k] = true
	}
	return m
}()

var (
	cKey  = hex(0xc678dd)
	cStr  = hex(0x98c379)
	cNum  = hex(0xd19a66)
	cTyp  = hex(0xe5c07b)
	cFun  = hex(0x61afef)
	cCom  = hex(0x7f848e)
	cTxt  = hex(0xd4d8e0)
	cPunc = hex(0x9da5b4)
)

func highlight(s string) []Span {
	var out []Span
	add := func(t string, c Color) {
		if n := len(out); n > 0 && out[n-1].S.Fg == c {
			out[n-1].T += t
			return
		}
		out = append(out, Span{t, fg(c)})
	}
	for i := 0; i < len(s); {
		c := s[i]
		j := i + 1
		switch {
		case strings.HasPrefix(s[i:], "//") || strings.HasPrefix(s[i:], "-- ") || c == '#' && (i+1 < len(s) && s[i+1] == ' '):
			add(s[i:], cCom)
			return out
		case c == '"' || c == '`' || c == '\'' && strings.IndexByte(s[i+1:], '\'') >= 0:
			for j < len(s) && s[j] != c {
				j++
			}
			j = min(len(s), j+1)
			add(s[i:j], cStr)
		case c >= '0' && c <= '9':
			for j < len(s) && (isAlnum(s[j]) || s[j] == '.' && j+1 < len(s) && s[j+1] >= '0' && s[j+1] <= '9') {
				j++
			}
			add(s[i:j], cNum)
		case isAlnum(c) || c == '_' || c == '@':
			for j < len(s) && (isAlnum(s[j]) || s[j] == '_') {
				j++
			}
			w := s[i:j]
			switch {
			case keywords[w] || c == '@':
				add(w, cKey)
			case j < len(s) && (s[j] == '(' || s[j] == '!'):
				add(w, cFun)
			case c >= 'A' && c <= 'Z':
				add(w, cTyp)
			default:
				add(w, cTxt)
			}
		default:
			for j < len(s) && s[j] >= 0x80 {
				j++
			}
			add(s[i:j], cPunc)
		}
		i = j
	}
	return out
}
