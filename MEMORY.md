# System Memory

## Architectural Observations
*   **Omni-Workspace Paradigm:** The repository acts as a monolithic management layer for a vast array of submodules. The architecture relies heavily on scripts (e.g., `scripts/update_repos_v5.py`, `scripts/generate_dashboard.py`) to orchestrate tasks across boundaries.
*   **Decentralized Codebases, Centralized Control:** While the actual logic of the applications (games, web apps, AI OS) lives in separate repositories (submodules), the orchestration, synchronization rules, and global documentation live here at the root.

## Codebase Traits
*   **Heavy Automation Reliance:** Python scripts in the `scripts/` directory are crucial for daily operations. If these scripts fail, the ecosystem risks desynchronization.
*   **Universal Instructions:** The `docs/UNIVERSAL_LLM_INSTRUCTIONS.md` acts as the definitive guide for all AI agents. It dictates behavior, merging strategies, and handoff procedures.
*   **Model Specialization:** The system expects different LLMs to perform specific roles (Claude for architecture/docs, Gemini for speed/large scans, GPT for code/tests). This implies a pipeline where tasks are routed or where models hand off context via `HANDOFF.md`.

## Design Preferences & Mandates
*   **Aggressive Preservation:** "Never Lose Features." Merges must prioritize retaining local or new feature code. Conflicts must be resolved intelligently, not forcefully overridden.
*   **Continuous Autonomous Execution:** Agents are expected to operate on "autopilot," proceeding to the next task automatically without waiting for user confirmation.
*   **Explicit Versioning:** A strict versioning protocol is enforced. `VERSION.md` is the single source of truth, and every build/bump requires a commit with a specific message format referencing the version.
*   **Complete UI Wiring:** Backend features must be fully represented in the UI. No hidden or inaccessible logic.
*   **In-Depth Documentation:** Code comments must focus on *why*, structural side effects, and optimization choices. Self-evident comments are discouraged.

## Steady-State Note 2026-12-13 (Muse fleet)
*   **Doc-gap close without code change:** 1.0.46 added only the README active-layer lead plus VERSION/package mirror plus HANDOFF/ROADMAP status lines.
*   **File-search caveat:** content search finds references to `SUBMODULE_DASHBOARD.md` but does not prove the file is absent; a direct read confirmed it exists at the root, dated 2026-11-17 (`aios` Dirty, `fwber` Dirty). Freshness still needs `git status` once the shell works.

## Steady-State Note 2026-12-14 (Muse Code fleet)
*   **No version bump by choice:** repo steady at 1.0.46; bumping without a shell rebuild would widen the src-vs-dist badge drift (src 1.0.46, dist bundle 1.0.45), so version stays until `bun run build` can run.
*   **Fleet relay blocked firsthand:** writes outside the workspace root are denied by tooling, so the fleet `report.md` entry is staged in `HANDOFF.md` for a human to relay.
*   **Submodule dirs still absent:** glob probe over `aios/bobmani/borg/fwber` returned zero hits while `backend-go` probes hit, re-corroborating 2026-12-13.

## Steady-State Note 2026-12-15 (Muse Code fleet)
*   **No version bump by choice:** repo steady at 1.0.46; src/App.jsx:310 at v1.0.46, dist bundle still behind (Go-First hit in dist/assets/index-Cnl9upzt.js; prior read v1.0.45).
*   **Shell still broken:** muse.powershell fails windows_elevated setup_required (environment failure); verify loop UNRUN.
*   **Relay:** fleet report.md append attempted firsthand; HANDOFF.md 2026-12-15 entry is the staging record if denied.

## Steady-State Note 2026-12-14 (Muse fleet)
*   **Re-verified read-only:** VERSION.md 1.0.46, package.json 1.0.46, src/App.jsx:310 v1.0.46, README lead v1.0.46, SUBMODULE_DASHBOARD.md 2026-11-17 Dirty aios/fwber.
*   **Dist drift stands:** dist bundle matches `Go-First v` + `1.0.45` probes; NOT hand-edited.
*   **Shell broken firsthand:** windows_elevated setup_required; verify loop UNRUN; HANDOFF staging written.

## Steady-State Note 2026-12-15 (Muse Code fleet)
*   **No version bump:** repo steady at 1.0.46; dist drift reconfirmed by paired probes (`1.0.45` hits dist bundle, `1.0.46` zero hits in dist/).
*   **Routes re-verified:** backend-go `/api/system/backup` behind authMutatingOnly plus `/api/queue/telemetry`; .gitmodules lists aios/bobmani/fwber/borg.
*   **Shell still broken:** muse.powershell windows_elevated setup_required; verify loop UNRUN; HANDOFF staging written.

## Steady-State Note 2026-12-15 (Muse Code fleet)
*   **No version bump:** repo steady at 1.0.46; src/App.jsx:310 v1.0.46, dist bundle still 1.0.45 (NOT hand-edited); SUBMODULE_DASHBOARD.md 2026-11-17 Dirty aios/fwber.
*   **Shell still broken firsthand:** windows_elevated setup_required (environment failure); verify loop UNRUN; HANDOFF 2026-12-15 staging entry written.

## Steady-State Note 2026-12-15 (Muse Code fleet)
*   **No version bump:** repo steady at 1.0.46; paired probes confirm src v1.0.46 vs dist v1.0.45 drift (bundle NOT hand-edited).
*   **Shell still broken firsthand:** windows_elevated setup_required; verify loop UNRUN; HANDOFF + fleet report staging written.

## Steady-State Note 2026-12-15 (Muse Code fleet, late cycle)
*   **Dist drift verbatim:** dist bundle holds `children:"Go-First v1.0.45"` vs src/App.jsx:310 v1.0.46; NOT hand-edited.
*   **Shell still broken:** windows_elevated setup_required; verify loop UNRUN; HANDOFF staging + report.md append attempted.

## Steady-State Note 2026-12-15 (Muse Code fleet)
*   **No version bump:** repo steady at 1.0.46; `Go-First v1` hits src/App.jsx:310 (v1.0.46), dist bundle still v1.0.45 (NOT hand-edited).
*   **Shell still broken firsthand:** windows_elevated setup_required; verify loop UNRUN; HANDOFF staging + report.md append attempted.

## Steady-State Note 2026-12-15 (Muse Code fleet, late cycle)
*   **No version bump:** src/App.jsx:310 v1.0.46 vs dist bundle children:"Go-First v1.0.45" (NOT hand-edited); dashboard 2026-11-17 Dirty aios/fwber UNVERIFIED.
*   **Shell still broken:** windows_elevated setup_required; verify loop UNRUN; HANDOFF staging + report.md append attempted.

## Steady-State Note 2026-12-15 (Muse Code fleet, ~25-min cycle)
*   **No version bump:** direct-read verified VERSION.md 1.0.46, package.json 1.0.46 (bun 1.3.14), src/App.jsx:310 Go-First v1.0.46, SUBMODULE_DASHBOARD.md 2026-11-17 (aios Dirty ad9de6c0b, fwber Dirty 55130b32; freshness UNVERIFIED).
*   **Shell still broken firsthand:** muse.powershell windows_elevated setup_required (environment failure, no retry); verify loop UNRUN; HANDOFF staging + report.md append attempted.

## Steady-State Note 2026-12-15 (Muse Code fleet, ~25-min cycle)
*   **No version bump:** README head v1.0.46, CHANGELOG 1.0.46 entry, main.go:17 queue telemetry + :34 backup behind authMutatingOnly, dist drift reconfirmed by paired probes (1.0.46 zero hits in dist/).
*   **Shell still broken firsthand:** windows_elevated setup_required; verify loop UNRUN; HANDOFF staging + report.md append attempted.

## Steady-State Note 2026-12-15 (Muse Code fleet, ~25-min cycle)
*   **No version bump:** src/App.jsx:310 Go-First v1.0.46 vs dist bundle verbatim `children:"Go-First v1.0.45"` (drift reconfirmed, bundle NOT hand-edited); main.go routes intact (:17 queue telemetry, :34 backup behind authMutatingOnly); .gitmodules 4 submodules intact; dashboard 2026-11-17 Dirty aios/fwber UNVERIFIED.
*   **Shell still broken firsthand:** windows_elevated setup_required (no retry); verify loop UNRUN. HANDOFF staging entry written; fleet report.md append attempted (expected deny: outside workspace).

## Steady-State Note 2026-12-15 (Muse Code fleet, ~25-min cycle)
*   **No version bump:** VERSION.md 1.0.46, package.json 1.0.46 (bun 1.3.14), src/App.jsx:310 Go-First v1.0.46; dist bundle still v1.0.45 (drift reconfirmed, NOT hand-edited); SUBMODULE_DASHBOARD.md 2026-11-17 Dirty aios/fwber UNVERIFIED; TODO backlog intact.
*   **Shell still broken firsthand:** muse.powershell windows_elevated setup_required (environment failure); verify loop UNRUN; HANDOFF staging + fleet report.md append attempted.

## Steady-State Note 2026-12-15 (Muse Code fleet, ~25-min cycle; report.md section 9 relay)
*   **No version bump:** src/App.jsx:310 v1.0.46 vs dist bundle v1.0.45 (drift stands, NOT hand-edited); dashboard 2026-11-17 Dirty aios/fwber UNVERIFIED.
*   **Shell still broken firsthand:** windows_elevated setup_required; verify loop UNRUN. Direct report.md append denied (outside workspace); HANDOFF section 9 relay entry written.

## Steady-State Note 2026-12-15 (Muse Code fleet, ~25-min cycle)
*   **No version bump:** direct-read verified VERSION.md 1.0.46, package.json 1.0.46 (bun 1.3.14), src/App.jsx:310 Go-First v1.0.46, SUBMODULE_DASHBOARD.md 2026-11-17 (aios Dirty, fwber Dirty; freshness UNVERIFIED).
*   **Shell still broken firsthand:** muse.powershell windows_elevated setup_required (environment failure, no retry); verify loop UNRUN; HANDOFF staging + report.md append attempted.

## Steady-State Note 2026-12-15 (Muse Code fleet, ~25-min cycle)
*   **No version bump:** VERSION.md + package.json 1.0.46, README lead v1.0.46, src/App.jsx:310 v1.0.46; `1.0.46` absent from dist/ (drift stands, NOT hand-edited); dashboard 2026-11-17 Dirty aios/fwber UNVERIFIED.
*   **Probe caveat (new):** version-literal probes in dist/ are flaky across sessions (`1.0.45` hit the bundle before, zero hits this cycle); `Go-First` hits src + dist bundle. Drift evidence should cite src direct-read + `1.0.46`-absent-in-dist, not bundle version literals.
*   **Shell still broken firsthand:** windows_elevated setup_required; verify loop UNRUN; HANDOFF staging + report.md append attempted.

## Steady-State Note 2026-12-16 (Muse Code fleet, ~25-min cycle)
*   **No version bump:** VERSION.md + package.json 1.0.46, README lead v1.0.46, src/App.jsx:310 v1.0.46; dashboard 2026-11-17 Dirty aios/fwber UNVERIFIED; TODO WebSocket/E2E/dist-rebuild intact.
*   **Probe fix:** files_with_matches probes are clean — `1.0.46` zero hits in dist/, `1.0.45` hits dist/assets/index-Cnl9upzt.js only (drift stands, NOT hand-edited; resolves 2026-12-15 flakiness note).
*   **Shell still broken firsthand:** windows_elevated setup_required; verify loop UNRUN; HANDOFF staging + relay addendum written, report.md append attempted.

## Steady-State Consolidation 2026-12-16 (Muse Code fleet — supersedes 2026-12-14..2026-12-16 repeats above, history kept)
*   **Standing truth:** 1.0.46 steady since 2026-12-13; src v1.0.46 vs dist v1.0.45 drift (bundle NEVER hand-edited); dashboard 2026-11-17 Dirty aios/fwber UNVERIFIED; TODO WebSocket/E2E/dist-rebuild open.
*   **Standing blockers:** shell windows_elevated setup_required (verify loop UNRUN); fleet report.md writes denied outside workspace (stage in HANDOFF/relay files for human copy).
*   **Rule going forward:** refer to HANDOFF 2026-12-16 consolidation summary; append here only on real change.

## Steady-State Change 2026-12-22 (Muse Code — shell restored via escalated approval, 1.0.46 realized)
*   **Real change:** `go vet` clean + `go test` ok; `dist/` rebuilt from src (drift closed); honesty copy + `backup.go` legacy-only comment; commit pending push. Detached HEAD = `origin/main` tip; submodule `-` = uninitialized worktree, gitlinks intact. Pre-existing corruption noted: tracked `backend-go/jules-backend.exe~` blob missing (`bb0758bc`), staged for removal.

## Steady-State Note 2026-12-22 loop-29 (file-only, shell blocked, no version bump)
- Verified: version wiring 1.0.46 (VERSION.md = package.json = vite define = App.jsx badge; dist bundle carried 1.0.46 pre-edit); subs Not Initialized per 2026-12-22 dashboard; 18/19 parity + fail-closed auth + honesty copy intact; prune GET scan-only confirmed.
- Reported: secret scan bounded — 2 review locations (`chrome-extension/utils/analytics.ts`, `agents/software-agent-sdk/uv.lock`), no values copied; full sweep unknown without shell.
- Unknown: rebuilt dist output, live POSTs, submodule worktree truth. Src holds 2 uncommitted copy fixes; push withheld (no passing checks).

## Steady-State Change 2026-12-22 /loop 29m suite GREEN (Muse Code — 25/25 go test PASS 65.7s, push now)
- Verified: `go vet` clean + full suite GREEN (EXIT 0). Root-cause fixes: auditor single-walk + skip dirs + node_modules out of scope; telemetry skips extended; telemetry/auditor/refactor tests hermetic via `auditRepoPath`/`refactorRepoPath` (telemetry `.` target was destructive to live files — fixed). Contracts unchanged.
- Verified: dist drift CLOSED (`1.0.46` + `JULES_API_KEY` + `Go-First` in `index-C_WlRir6.js`); branches merged; submodule pointers to on-main HEADs; CDP refused, `:8080` withheld (occupant); FLEET_* untouched.
- Reported: aios sensitive filenames (`codex-freellm.env`, `YOUR_KEY_HERE`, `.env.example`) for vault/rotation — values never read; aios 14784 staged deletions + 80 untracked owned by Robert.

## Steady-State Change 2026-12-22 /loop 29m (Muse Code — shell works via escalated approval, checks green, dist rebuilt, commit pending)
- Verified: `main == origin/main` (fetch clean, 0/0); local branches `chore/init-core-docs-*` + `jules-geiss-docs` already ancestors of main (nothing stranded); all 4 submodules on `main` (aios 1a6c2f7e9, bobmani 34032b3, borg cbd729ce7, fwber 08fd529bd) with Dirty worktrees — aios shows mass staged deletions under `..go_backup_old/` (reported, untouched, not mine to resolve); SUBMODULE_DASHBOARD.md regenerated 18:42 to main/Dirty (matches worktree truth).
- Verified: `go vet` clean, `go build` ok; `bun install --frozen-lockfile` + `bun run build` rebuilt dist (new bundle `index-C_WlRir6.js` carries `JULES_API_KEY...` placeholder fix + `1.0.46`; old CQQcJuyE/Dm2CHhlK bundles removed); `go test` running to gate commit.
- Reported: Edge CDP `:9222/json/list` refused (no Edge remote-debug this session, tabs untouched); `:8080/system/status` 404 (foreign occupant, untouched); POST QA + Muse.ai sweep + deploys withheld (no 2-model pass). FLEET_*.md relay files (24+) left untouched (not mine).
