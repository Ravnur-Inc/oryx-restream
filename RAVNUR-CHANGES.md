# Ravnur Fork Change Log

Upstream: https://github.com/ossrs/oryx  
Fork purpose: SRT → RTMP restreamer only  
Baseline tag: upstream-baseline-YYYYMMDD  
ISO 27001 evidence: This document satisfies Third-Party Component
Risk Assessment requirements for modified open-source software.

---

## Baseline
- Forked from ossrs/oryx main branch
- Upstream last release: v5.14.25 (July 10, 2024)
- All upstream code present; no modifications at baseline

---

## Changes

<!-- Sessions append entries here in the format below:

### YYYY-MM-DD — Strip: <feature name>
**Removed files:**
- platform/example.go — reason

**Removed Go dependencies (go.mod):**
- github.com/example/pkg — reason

**Retained from this feature area:**
- None / <description of any partial retention>

**Compile verification:** PASS — go build ./... clean
**Test verification:** PASS — go test ./... (N tests)

-->

### 2026-06-02 — Strip: nginx-hls-cdn, focal, aaPanel/BT shell references (Session 1)

**Removed directories/files (non-Go assets):**
- scripts/nginx-hls-cdn/ — standalone Nginx HLS edge-CDN Docker image; not used by the SRT→RTMP restreamer
- focal/ — Ubuntu Focal Docker build variant
- scripts/setup-aapanel/ — aaPanel control-panel plugin installer
- scripts/setup-bt/ — BaoTa (BT) control-panel plugin installer
- scripts/tools/bt_api_create_site.py, bt_api_remove_site.py, bt_api_setup_site.py, bt_tools.py — BT/aaPanel panel API helpers (only consumed by the removed installers)
- .github/workflows/focal.yml — CI workflow that built focal/Dockerfile
- .github/workflows/nginx-hls-cdn.yml — CI workflow that built scripts/nginx-hls-cdn/

**Edited to drop dangling references to the removed assets:**
- .github/workflows/release.yml — removed BT/aaPanel zip + asset-upload steps and release-note links; fixed example-var comment
- auto/pub.sh — removed setup-aapanel/setup-bt info.json version-bump blocks (VERSION1/VERSION2)
- scripts/tools/local-test-all.sh — removed aapanel/bt test targets; trimmed help/validation/CONTAINERS; fixed stray `bt` container ref in the kept `script` target
- scripts/tools/secret.sh — removed BT/aaPanel secret-retrieval branches
- .claudeignore — removed stale /scripts/nginx-hls-cdn/ entry

**Removed Go dependencies (go.mod):**
- None — this session removed only shell/Docker/CI assets; no Go code or imports changed

**Retained from this feature area:**
- platform/utils.go AAPANEL install-type enum and the BT/aaPanel SSL comment — runtime Go logic, a KEEP file, and out of scope for "shell references"
- DEVELOPER.md / README.md and UI references (TutorialsButton.js aaPanel link, locale.json HTTPS guidance) — left for a later docs/UI pass (ui/ is minimal-changes-only)

**Compile verification:** PASS — `cd platform && GOOS=linux go build ./...` clean (host Windows build fails only on pre-existing Linux-only syscall.Kill, unrelated to this session). No Go files were modified.
**go mod tidy:** Skipped intentionally — no Go dependencies changed this session.

### 2026-06-02 — Strip: AI features (Session 2)

**Removed Go source files:**
- platform/ai-talk.go — AI Talk conversational assistant (TalkServer, Stage, TTS/ASR/Chat services)
- platform/transcript.go — AI live transcription worker (TranscriptWorker + tasks/queues)
- platform/ocr.go — OCR worker over HLS (OCRWorker + tasks/queues)
- platform/dubbing.go — AI dubbing / VoD translation (SrsDubbingServer, projects, tasks)
- platform/openai.go — OpenAI model capability helpers (gptModelSupport*)
- platform/live-room.go — AI assistant "live room" (SrsLiveRoom, SrsAssistant config types) — only consumed by the AI files above

**Edited KEEP files to remove wiring to the deleted features:**
- platform/main.go — removed transcript/OCR/AI-Talk/AI-Dubbing worker creation + defer/Start blocks; removed containers/data/{transcript,ai-talk,dubbing,ocr} from the data-dir bootstrap
- platform/service.go — removed transcriptWorker.Handle / ocrWorker.Handle registrations and handleLiveRoomService / handleDubbingService / handleAITalkService route registrations
- platform/srs-hooks.go — removed the HLS-TS dispatch branches that fed transcriptWorker / ocrWorker (record/dvr/vod dispatch retained)

**Removed Go dependencies (go.mod, via go mod tidy + go mod vendor):**
- github.com/sashabaranov/go-openai — OpenAI client (ASR/chat/TTS/OCR/dubbing)
- github.com/go-audio/audio, github.com/go-audio/wav — WAV/audio processing for dubbing
- github.com/go-audio/riff (indirect) — pulled in by go-audio/wav
- Corresponding vendor/ trees removed (vendor/github.com/sashabaranov, vendor/github.com/go-audio)

**Retained / out of scope:**
- Shared HLS types SrsOnHlsMessage / SrsOnHlsObject / SrsStream live in utils.go (KEEP) — unaffected
- UI references to AI features (transcript/OCR/dubbing/AI-talk/live-room screens, locale strings) left for a later docs/UI pass (ui/ is minimal-changes-only)
- Tencent/cos deps remain (still used by srs-hooks.go + dvr-tencent-*.go) — Session 4

**Compile verification:** PASS — `GOOS=linux go build ./...` clean before and after `go mod tidy`/`go mod vendor`. No remaining references to AI symbols. (Native Windows build still fails only on the pre-existing Linux-only syscall.Kill.)
**Test verification:** Not run — code is Linux-only (syscall.Kill); cross-compiled tests build but cannot execute on the Windows dev host.

### 2026-06-02 — Strip: DVR local disk / record worker (Session 3)

**Removed Go source files:**
- platform/dvr-local-disk.go — local-disk recording worker (RecordWorker, recordWorker, RecordM3u8Stream, RecordPostProcess); records live streams to local .mp4/.ts files

**Edited KEEP files to remove wiring to the deleted feature:**
- platform/main.go — removed the RecordWorker creation + defer/Start block; removed the SRS_RECORD_M3U8_METADATA→SRS_RECORD_M3U8_ARTIFACT entry from the version-migration loop (DVR/VoD migration entries retained)
- platform/srs-hooks.go — removed the HLS-TS dispatch branch feeding recordWorker and the recordWorker.Handle registration (DVR/VoD dispatch + handlers retained)

**Removed Go dependencies (go.mod):**
- None — dvr-local-disk.go used only shared deps (go-redis, go-oryx-lib, stdlib); go.mod/go.sum unchanged

**Retained / out of scope:**
- Shared type M3u8VoDArtifact lives in utils.go (KEEP) — used by DVR/VoD; unaffected
- Redis key constants SRS_RECORD_PATTERNS / SRS_RECORD_M3U8_WORKING / SRS_RECORD_M3U8_ARTIFACT remain in utils.go (KEEP) — now unused (harmless dead constants; Go does not error on unused package-level consts). utils.go constant cleanup not in Session 3 scope; left for a later utils pass
- DvrWorker (dvr-tencent-cos.go) and VodWorker (dvr-tencent-vod.go) remain — they reference zero Record* symbols — Session 4
- UI references to the record feature left for a later docs/UI pass (ui/ is minimal-changes-only)

**Compile verification:** PASS — `GOOS=linux go build ./...` clean. The Tencent DVR/VoD files were verified to have no dependency on dvr-local-disk.go before removal.
**Test verification:** Not run — code is Linux-only (syscall.Kill); cross-compiled tests build but cannot execute on the Windows dev host.

### 2026-06-02 — Strip: Tencent Cloud (DVR/COS, VoD, CAM) (Session 4)

**Removed Go source files:**
- platform/dvr-tencent-cos.go — DvrWorker: DVR live streams to Tencent COS (DvrWorker, dvrWorker, DvrM3u8Stream)
- platform/dvr-tencent-vod.go — VodWorker: live → Tencent VoD (VodWorker, vodWorker, VodM3u8Stream, VodCosToken)

**Edited KEEP files to remove Tencent branches + wiring:**
- platform/srs-hooks.go — removed the entire `/terraform/v1/tencent/cam/secret` HTTP handler (~390 lines of CAM/COS/VoD provisioning), the `/terraform/v1/tencent/versions` alias registration, the DVR/VoD HLS-TS dispatch branches, the dvrWorker/vodWorker `.Handle` registrations, and the now-unused tencentcloud (cam/common/profile/vod) + cos-go-sdk-v5 imports and stdlib imports (math/rand, net/url, strconv)
- platform/main.go — removed DvrWorker/VodWorker bootstrap; removed DVR/VoD version-migration loop; removed containers/data/{dvr,vod,srs-s3-bucket} from data-dir bootstrap and dvr/vod from the reset-dirs list
- platform/utils.go — removed orphaned redis-key constants (SRS_TENCENT_CAM/COS/VOD, SRS_DVR_*, SRS_VOD_*, SRS_VOD_COS_TOKEN) and the TENCENT_CLOUD_CAM/VOD_ENDPOINT consts. Also removed the now-orphaned SRS_RECORD_* constants left over from Session 3 (verified orphaned across the tree)

**Removed Go dependencies (go.mod, via go mod tidy + go mod vendor):**
- github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/{cam,common,vod}
- github.com/tencentyun/cos-go-sdk-v5
- Orphaned indirects auto-dropped: github.com/clbanning/mxj, github.com/google/go-querystring, github.com/mozillazg/go-httpheader, github.com/mitchellh/mapstructure
- Corresponding vendor/ trees removed. go.mod now only requires go-redis/redis (+xxhash, go-rendezvous indirect), golang-jwt, google/uuid, godotenv, go-oryx-lib

**Retained / out of scope (intentional):**
- SRS_TENCENT_LH constant + Tencent Lighthouse cloud/region auto-detection (metadata.tencentyun.com probes) in utils.go — still referenced by main.go/service.go for general cloud-environment detection (not DVR/VoD); removing it would expand scope into those KEEP files
- Shared type M3u8VoDArtifact + m3u8-builder helpers in utils.go — still used by callback.go (KEEP); left in place
- on_hls callback endpoint (handleOnHls) kept as a validating pass-through — SRS may still POST to it; it no longer dispatches anywhere
- containers/data/record dir + "record" reset-dir entry — Session 3 scope, left as-is

**Compile verification:** PASS — `GOOS=linux go build ./...` clean before and after `go mod tidy`/`go mod vendor`. Zero dangling references to dvrWorker/vodWorker/recordWorker or any removed Tencent constant. Vendor trees for tencentcloud/tencentyun/clbanning/mozillazg/mitchellh confirmed removed.
**Test verification:** Not run — code is Linux-only (syscall.Kill); cross-compiled tests build but cannot execute on the Windows dev host.

### 2026-06-02 — Strip: Virtual live + youtube-dl (Session 5)

**Removed Go source files:**
- platform/virtual-live-stream.go — virtual live worker (VLiveWorker, vLiveWorker, VLiveTask, VLiveConfigure); ingested a file/stream/youtube-dl source and republished it as a live stream. Contained the only `youtube-dl` invocation (exec.CommandContext "youtube-dl").

**Edited KEEP files to remove vLive + youtube-dl wiring:**
- platform/main.go — removed VLiveWorker bootstrap; removed envYtdlProxy() (and YTDL_PROXY=%v) from the startup env log; removed containers/data/vlive from data-dir bootstrap and "vlive" from the reset-dirs list
- platform/service.go — removed vLiveWorker.Handle registration
- platform/utils.go — removed envYtdlProxy() (YTDL_PROXY getter, youtube-dl only) and the dirVLivePath var (vlive-only, orphaned after file removal)

**Removed Go dependencies (go.mod):**
- None — youtube-dl is an external binary invoked via exec, not a Go module; virtual-live-stream.go used only shared deps. go.mod/go.sum unchanged.

**Retained / deferred (intentional):**
- The shared vLive+IP-camera limits API (handleMgmtEnvs vLiveLimit field, handleMgmtLimitsQuery/Update vlive entries) plus envVLiveLimit() and SrsSysLimitsVLive — co-owned with IP camera (Session 7). Deferred so both limit features are removed together rather than editing the UI-facing limits contract piecemeal. These compile fine without the worker.
- FFprobeSourceTypeYTDL enum member kept with the shared FFprobeSourceType enum (FFprobeSource/FFprobeSourceType are used by camera-live-stream.go) — harmless unused const; no source of that type can be created now
- dirDubbingPath var in utils.go — dead leftover from Session 2 (dubbing); unused package var, harmless; noted for a later utils pass
- UI references to vLive screens left for a later docs/UI pass (ui/ is minimal-changes-only)

**Compile verification:** PASS — `GOOS=linux go build ./...` clean. Zero dangling references to vLiveWorker/VLiveTask/envYtdlProxy/dirVLivePath/youtube-dl. No vendor changes.
**Test verification:** Not run — code is Linux-only (syscall.Kill); cross-compiled tests build but cannot execute on the Windows dev host.

### 2026-06-02 — Strip: LEGO / Let's Encrypt automation (Session 6)

Scope per plan: "binary exec removal only". LEGO is an external binary invoked
via exec("lego"), not a Go module. cert.go is NOT removed — CertManager also
provides self-signed and manually-uploaded SSL cert handling that the HTTPS API
server depends on. Only the Let's Encrypt/LEGO automation was excised.

**Edited platform/cert.go (KEEP file — surgical removal):**
- Removed updateLetsEncrypt() and renewLetsEncrypt() (the two exec("lego") call sites) and refreshSSLCert() (the periodic renewal driver that called renewLetsEncrypt)
- Removed now-unused imports "bytes" and "fmt" ("os/exec" retained — still used by updateSslFiles for rm)

**Edited other KEEP files to remove LEGO wiring:**
- platform/crontab.go — removed the 24h goroutine that called certManager.refreshSSLCert (the cert-file reload cron and certManager.Initialize retained)
- platform/service.go — removed the /terraform/v1/mgmt/letsencrypt handler (handleMgmtLetsEncrypt) and its registration
- platform/main.go — removed containers/data/lego from the data-dir bootstrap

**Removed Go dependencies (go.mod):**
- None — LEGO is an external binary (exec), not a Go module. go.mod/go.sum unchanged.

**Retained (HTTPS still works without Let's Encrypt):**
- CertManager + createSelfSignCertificate, updateSslFiles, QueryCertificate, ReloadCertificate, reloadCertificateFile, Initialize
- service.go handlers handleMgmtAutoSelfSignedCertificate, handleMgmtSsl (manual upload), handleMgmtCertQuery
- SRS_HTTPS / SRS_HTTPS_DOMAIN redis constants (still used by SSL handlers)
- containers/data/.well-known dir kept (ACME http-01 webroot; harmless empty dir, may be referenced by generated nginx config) — noted for a later nginx/UI pass
- UI Let's Encrypt screen + any nginx-config references left for a later docs/UI pass (ui/ is minimal-changes-only)

**Compile verification:** PASS — `GOOS=linux go build ./...` clean. Zero dangling references to lego/letsencrypt/refreshSSLCert. No vendor changes.
**Test verification:** Not run — code is Linux-only (syscall.Kill); cross-compiled tests build but cannot execute on the Windows dev host.

### 2026-06-02 — Strip: Cleanup — IP camera, version report, limits API (Session 7)

Per plan, each cleanup-candidate file was verified against forward.go and the
other KEEP files first. Two of the four candidates were KEPT because they are
core HTTP-service infrastructure, not standalone features:
- candidate.go — CandidateWorker.Resolve(host) is used by the WebRTC (WHIP/WHEP) proxy path in service.go to compute the eip param. RETAINED.
- fastcache.go — FastCache.HLSHighPerformance/HLSLowLatency drive HLS .m3u8 delivery caching in service.go and a crontab refresh. RETAINED.

**Removed Go source files:**
- platform/camera-live-stream.go — IP camera worker (CameraWorker, cameraWorker, CameraTask, CameraConfigure); ingested an IP camera source and republished it
- platform/report.go — queryLatestVersion (upgrade-check stub returning hardcoded version strings)

**Edited KEEP files:**
- platform/main.go — removed CameraWorker bootstrap; removed `go refreshLatestVersion(ctx)` and the refreshLatestVersion function; removed SRS_VLIVE_LIMIT/SRS_CAMERA_LIMIT setEnvDefaults and their startup env-log entries (SRS_FORWARD_LIMIT retained)
- platform/service.go — removed cameraWorker.Handle; removed vLiveLimit/cameraLimit from handleMgmtEnvs (forwardLimit retained); removed handleMgmtLimitsQuery + handleMgmtLimitsUpdate (the /terraform/v1/mgmt/limits/{query,update} endpoints, purely vLive+camera) and their registrations
- platform/crontab.go — removed the periodic queryLatestVersion goroutine (fastCache.Refresh and cert reload goroutines retained)
- platform/utils.go — NewConfig now seeds Versions from the `version` const (was "v0.0.0") so the status API still reports the app version without the upgrade poll; removed envVLiveLimit/envCameraLimit, SrsSysLimitsVLive/SrsSysLimitsCamera, SRS_SYS_LIMITS const, and the dead dirDubbingPath var (Session 2 leftover)

**Removed Go dependencies (go.mod):**
- None — all removed code used shared deps. go.mod/go.sum unchanged.

**Deferred / out of scope (noted for a follow-up pass):**
- OpenAI config endpoints handleMgmtOpenAIQuery/handleMgmtOpenAIUpdate + SRS_SYS_OPENAI const — AI-config leftovers from Session 2 (store/read OpenAI settings in redis; harmless without the AI workers). Left untouched to keep Session 7 scoped; flagged for a small follow-up cleanup.
- UI references to camera / vLive / limits screens and the mgmt/limits + version-check API contract — ui/ is minimal-changes-only; a dedicated UI/docs pass should remove the corresponding screens/strings.
- containers/data/.well-known dir (ACME webroot from the LEGO era) — still created; harmless.

**Compile verification:** PASS — `GOOS=linux go build ./...` clean at every stage. Zero dangling references to cameraWorker/queryLatestVersion/refreshLatestVersion/handleMgmtLimits/envVLiveLimit/envCameraLimit/SrsSysLimits/dirDubbingPath. candidate.go and fastcache.go confirmed retained. No vendor changes.
**Test verification:** Not run — code is Linux-only (syscall.Kill); cross-compiled tests build but cannot execute on the Windows dev host.

---

## Strip plan complete (Sessions 1–7)
All seven strip sessions are done. The platform now builds clean for linux with a
minimal dependency set (go-redis, golang-jwt, google/uuid, godotenv, go-oryx-lib +
xxhash/go-rendezvous indirect). Remaining platform/*.go: callback, candidate, cert,
crontab, fastcache, forward, main, service, srs-errors, srs-hooks, trancode, utils,
utils_test, version.

### 2026-06-02 — Follow-up cleanup (post Session 7)

Addresses the non-blocking Go follow-ups flagged after Session 7.

**OpenAI-config endpoint leftover (Session 2 remnant) — removed:**
- platform/service.go — removed handleMgmtOpenAIQuery + handleMgmtOpenAIUpdate (the /terraform/v1/mgmt/openai/{query,update} endpoints that stored/read OpenAI API key/url/org in redis) and their registrations
- platform/utils.go — removed the SRS_SYS_OPENAI redis-key const

**srs-errors.go — verified clean, no change:**
- The file defines a single error code, SrsStackErrorCallbackRecord (=100), which is still referenced by callback.go (a KEEP file, line 422). It is live, not dead, so srs-errors.go was left intact. No dead error codes to prune.

**Still deferred (intentional):**
- UI references to all stripped-feature screens + the removed mgmt API endpoints (openai/limits/letsencrypt/version) — ui/ is minimal-changes-only; a dedicated UI/docs pass should remove the corresponding screens and locale strings and align the API client.
- containers/data/.well-known dir (ACME webroot from the LEGO era) — still created; harmless.

**Removed Go dependencies (go.mod):** None — go.mod/go.sum unchanged.
**Compile verification:** PASS — `GOOS=linux go build ./...` clean. Zero dangling references to handleMgmtOpenAI/SRS_SYS_OPENAI. No vendor changes.
**Test verification:** Not run — code is Linux-only (syscall.Kill); cross-compiled tests build but cannot execute on the Windows dev host.

### 2026-06-02 — Security: dependency vulnerability cleanup

Baseline: 147 open Dependabot alerts on the fork (4 critical / 70 high / 58 moderate / 15 low),
split as npm 130, pip 15, go 2.

**Cleared in this pass (17 alerts → go and pip now at zero):**
- Deleted scripts/tools/tencent-cloud/ (Tencent CVM provisioning python scripts; unreferenced, unrelated to the restreamer) → clears all 15 pip alerts (requirements.txt)
- Bumped github.com/golang-jwt/jwt/v4 v4.4.3 → v4.5.2 (go get + go mod tidy + go mod vendor) → clears both go alerts (1 high, 1 low). go build ./... clean.

**Remaining: 130 npm alerts, all in ui/package-lock.json (CRA / react-scripts 5.0.0 app).**
Breakdown: 46 are direct deps in package.json (axios 23, minimatch 10, http-proxy-middleware 3,
semver 3, moment 2, loader-utils 2, ejs/uuid/hermes-engine 1 each); 84 are transitive build-tooling
pulled by react-scripts. The bulk are build-time (webpack/dev-server/etc.) — not shipped in the
production browser bundle. Fully clearing them requires either npm overrides (fragile) or migrating
off the deprecated CRA toolchain (react-scripts) to Vite. This needs a node/npm environment (not
available on the current dev host) and is its own scoped effort in ui/ (minimal-changes zone),
overlapping the deferred UI feature-pruning. Tracked as a separate follow-up — see PR discussion.

### 2026-06-02 — UI/CI modernization + full vulnerability remediation (PRs #5–#12)

Completes the dependency/security work to **0 open Dependabot alerts (from 147) and `npm audit` = 0**.
Done as reviewed PRs, each gated on green CI (build + unit + EN/ZH docker integration tests).

**CI revival (PR #5).** The fork's CI was non-functional. Fixed a chain of retired dependencies:
- Runners: `ubuntu-20.04` (retired image, jobs queued forever) → `ubuntu-latest`.
- `actions/upload-artifact`/`download-artifact` v3 (GitHub auto-fails them) → v4.
- Dropped `python` from the repo CodeQL matrix (no Python remains after the strip).
- Added a jsdom `TextEncoder` polyfill (setupTests) and pruned the integration test suite of
  removed-feature tests (camera/liveroom/openai whole files; vLive/record/letsencrypt cases).

**npm Tier-1 remediation (PR #6): 130 → ~25 alerts.**
- `npm audit fix` (non-breaking) — clears axios (largest cluster) and many transitives.
- Bumped `react-qr-code` 2.0.3 → 2.0.21, which dropped its `react-native-svg → react-native@0.67`
  tree (~522 packages), eliminating both criticals (hermes-engine, react-native) and the metro/RN
  subtree. Removed unused cruft deps `hermes-engine` + `simple-plist`.

**UI feature-pruning (PR #7).** Removed 18 dead React files (screens/components) for stripped
features (AI talk/transcript/OCR/dubbing/live-room, DVR/record/VoD/COS, virtual-live, IP camera)
and the dead mgmt endpoints they called (openai/limits/letsencrypt). Kept the restreamer surface
(forward, transcode, live, SRT, manual SSL, callback, streams, auth, system). Inert i18n keys for
removed features left in ui/locale.json (0 refs, harmless).

**Toolchain + runtime modernization (PRs #8, #12): remaining alerts → 0.**
- Migrated ui/ from the deprecated/EOL Create-React-App (`react-scripts`) to **Vite 6 + Vitest 4**
  (removed ~1254 npm packages). New ui/vite.config.js (JSX-in-.js esbuild loader, PUBLIC_URL→base,
  BUILD_PATH→outDir, dev proxy ported from setupProxy, %PUBLIC_URL%/%REACT_APP_LOCALE% HTML tokens).
  Build/serve contract unchanged (build/{en,zh}; served by handleMgmtUI generically).
- **Node 18 (EOL 2025-04) → Node 22**: Dockerfile UI build stage `ossrs/node:18` → official
  `node:22` (`ossrs/node` has no :22 tag); CI `setup-node` v3→v4, node 18→22.
- Cleared the last advisories: `uuid` 8→11.1.1 (runtime), and `vite`/`vitest`/`esbuild` to patched
  versions (6.4.3 / 4.1.8 / 0.25.12) that resolve the Vite-toolchain dev-server advisories.

**Final state:** Dependabot **0** open alerts; `npm audit` **0**. No critical, no shipped-runtime,
no dev-tooling. go.mod minimal (go-redis, golang-jwt v4.5.2, google/uuid, godotenv, go-oryx-lib +
xxhash/go-rendezvous indirect). CI green end-to-end on `ubuntu-latest` + Node 22.

**Note (org-side, resolved):** the org-level "Code Quality" CodeQL workflow was reporting a
false-positive python failure on this repo (no Python after the strip); the org config was updated
to skip python.

**Verification:** All PRs merged on green CI (docker build + EN/ZH image + installer integration).
Native test execution remains Linux-only; the CI integration jobs are the authoritative run.
---

## 2026-06-03 — Container image publishing to GHCR (PR pending)

Added `.github/workflows/ghcr-publish.yml`: builds the image and pushes it to
**GitHub Container Registry** (`ghcr.io/ravnur-inc/oryx-restream`) on every `v*`
release tag (and on-demand via workflow_dispatch). Auth uses the built-in
`GITHUB_TOKEN` (`packages: write`) — no extra secrets. Tags: `{{version}}`,
`{{major}}.{{minor}}`, and `latest`. amd64-only (the image compiles SRS/Go/UI
from source; the deploy target is amd64 — arm64 can be added to `platforms`
later). Uses GitHub Actions layer cache (`type=gha`).

Neutralized the upstream ossrs release paths that fired on `v*` tags and would
fail/conflict for this fork:
- Deleted `.github/workflows/release.yml` (published to Docker Hub `ossrs/oryx`
  + Aliyun ACR, required `DOCKER_*`/`ACR_*` secrets, ossrs.io release notes).
- `.github/workflows/test-online.yml` → `workflow_dispatch` only (was `v*` tags);
  upstream online tests are not wired for this fork.

README Quick Start now leads with `docker run ghcr.io/ravnur-inc/oryx-restream:latest`.

NOTE: the first publish creates a **private** GHCR package; set it Public once in
the org Packages settings for anonymous `docker pull`.

---

## 2026-06-03 — Modern UI merge: Forward manager, Streams, Entra ID auth (PRs #24–#29)

Transplanted the modern management UI from the sibling fork (Ravnur Simulcast
Manager) onto this Vite-6 / zero-vuln base, plus the backend deltas it needs.
Six phases, each a branch + PR on green CI:

- **#24 forward API:** `delete` action on `/ffmpeg/forward/secret`; arbitrary
  custom platform keys via `isValidPlatformKey` (dropped the wx/bilibili/kuaishou
  allow-list + `forwarding-` rule); `ForwardTask.Stop()` disables the in-memory
  config to fix a restart-after-delete bug for enabled destinations.
- **#25 Forward UI:** `ForwardManager.js` (card UI, live stats, search/filter,
  add/edit/delete, custom keys + labels, unlimited destinations); Ravnur logo
  header; Public Sans; landing → Forward.
- **#26 Streams:** `Streams.js` live monitoring (UI-only; backend already had
  streams/query + kickoff + the `/api/` SRS proxy).
- **#27 Entra backend:** `entra_auth.go` (multi-tenant OIDC/JWKS validation,
  audience == `ENTRA_CLIENT_ID`) + `users.go` (owner/editor RBAC, `SIMULCAST_USERS`).
  No new Go deps (reuses golang-jwt/jwt/v4).
- **#28 Entra UI:** Microsoft sign-in (`Login.js`/`msalInstance.js`), `Users.js`
  admin, `RequireOwner` routing, `Forbidden`/`Logout`. New UI dep
  `@azure/msal-browser` (npm audit clean). Secure first-run bootstrap:
  `ENTRA_BOOTSTRAP_EMAIL` auto-provisions one owner on first sign-in.
- **#29 deploy/docs:** `setup.sh` passes `ENTRA_CLIENT_ID` + `ENTRA_BOOTSTRAP_EMAIL`;
  deploy guide + root README document the UI and Entra setup.

Note: `@azure/msal-browser` is a deliberate new dependency — the strip phase
(no-new-deps) is complete; the project is now in a feature-add phase.

---

## 2026-06-04 — Channels: saved, reusable ingests (PR pending)

Adds a Channel concept so operators can save a named ingest and reuse it across
repeat streams (keeping Forward source bindings stable and shared across the team,
not per-browser).

- platform/channels.go (new): ChannelManager + `/terraform/v1/mgmt/channels`
  (create/update/delete/list); Channel{id,name,label,description,createdAt};
  Redis hash `SRS_CHANNELS`; unique stream name, alnum/-/_ validation. Authed
  (any signed-in user); no SRS/forward changes.
- ui Channels screen (new, route /routers-channels, NavBar tab, all roles): CRUD
  cards showing each channel's ready-to-copy RTMP/SRT/HLS ingest URLs and the
  Forward destinations bound to it (matched by source stream name).
- ui/src/components/ingestUrls.js (new): shared URL builder; Ingest.js refactored
  to use it (one source of truth for the tuned SRT params + optional passphrase).

v1 scope: channels are saved ingest profiles + binding *visibility*. Deferred:
a channel directly owning/creating its Forward destinations (v2).

GOOS=linux go build ./... + vite build + 12 vitest pass.

---

## 2026-06-05 — Channels v2: route model (PR pending)

Makes a channel the operating unit, not just a saved ingest URL. UI-only (reuses
the existing forward + channels + streams APIs; no backend change).

- ui Channels screen rebuilt: each channel expands into a route — manage its
  Forward destinations inline (add/edit/delete/enable), with each destination
  auto-bound to the channel (source stream = channel name, custom platform key).
- Per-channel **Start all / Stop all**, live **source** status (from
  streams/query) and per-output live + FFmpeg stats (from forward/streams), 5s
  auto-refresh.
- Channel delete leaves its destinations intact (only removes the saved channel).
- Destinations created via a channel also appear in the Forward screen (same
  SRS_FORWARD_CONFIG); Forward stays the "all destinations" view, Channels the
  "by route" view.

vite build + 12 vitest pass.

---

## 2026-06-05 — Forward: unique destinations (Tier 1) (PR pending)

Prevents the same destination being configured twice and double-sent (e.g. a
standalone Forward YouTube + a channel YouTube on the same key both forwarding
the same stream → YouTube "more than one ingestion").

- platform/forward.go: the `update` action now rejects a destination whose
  (server + stream key) matches another existing config — normalized server
  (trailing slash/space trimmed). One destination target = one record.
- ui Channels "Add Destination": choose **Use existing** (reassign that
  destination's source to this channel — it moves; a destination is fed by one
  source at a time) or **Create new** (blocked if the target already exists).
  Reassign keeps the destination's platform key/server/secret/label.

Net: a given server+key can exist only once and be fed by one source, so two
concurrent streams to the same destination can't happen. Tier 2 (a first-class
reusable Destinations library) deferred.

GOOS=linux go build ./... + vite build + 12 vitest pass.

---

## 2026-06-05 — Destinations library (Tier 2) (PR pending)

A first-class, reusable library of forward targets that channels attach to.

- platform/destinations.go (new): DestinationManager + /terraform/v1/mgmt/destinations
  (create/update/delete/list); Destination{id,label,server,secret,createdAt};
  Redis hash SRS_DESTINATIONS; unique (server+key) within the library. Editing a
  destination **propagates** server/secret/label to the live forward config(s)
  that reference it and restarts their tasks. Delete is blocked while attached.
- platform/forward.go: ForwardConfigure gains `destinationId` linking a forward to
  a library entry (worker unchanged — server/secret stay embedded/live).
- ui Destinations screen (new, route /routers-destinations, NavBar tab, all roles):
  library CRUD + "attached to" status; delete blocked when attached.
- ui Channels "Add Destination" reworked: attach from the library (moves the
  destination here if attached elsewhere — one channel at a time) or create a new
  library entry and attach. Channel rows now Toggle + Detach (destination stays in
  the library); editing targets happens on the Destinations screen.

Single-active-feed is guaranteed by attach-as-move + the Tier-1 unique-target rule.
GOOS=linux go build ./... + vite build + 12 vitest pass.

---

## 2026-06-05 — Error UX: descriptive in-page messages (PR pending)

Replaces browser alert() popups and generic "status code 500" messages with
descriptive, in-page toasts across the modern UI.

Root cause: handlers raise plain Go errors, which go-oryx-lib serves via its
"unknown error" path as HTTP 500 with the message as a plain-text body. The UI
read e.response.data.message (undefined for a string body) and fell back to the
axios generic, shown via alert().

- ui/src/components/useToast.js (new): apiError(e) extracts the real message from
  any envelope (plain-text body, or {code,data} JSON); useToast() renders a
  dismissible, descriptive in-page toast (errors persist ~9s).
- Channels/Destinations/ForwardManager/Ingest/Streams/Users: every alert() and
  generic catch replaced with showError(e); load-error boxes use apiError(e).

Now e.g. attaching a destination that collides with an existing target shows
"a destination with this server and stream key already exists (…)" in-page,
instead of a browser popup saying "Request failed with status code 500".

vite build + 12 vitest pass.

---

## 2026-06-05 — Shared destinations with runtime exclusivity (PR pending)

A destination can now be attached to multiple channels (e.g. the city YouTube on
both "City Council Meetings" and "PAO"), with a runtime guarantee that only one
channel streams to it at a time — the second is blocked, not double-sent.

- forward.go: relaxed the config-time uniqueness rule — the same target
  (server+key) may be attached to different channels (different source stream);
  only an exact duplicate within the same channel is rejected. Added runtime
  target locking on the worker (activeTargets map + claimTarget/releaseTarget):
  doForward claims the target before starting FFmpeg; if another task owns it the
  task is marked blocked and retries until it frees up (auto-failover when the
  holder's source goes offline or is disabled). The /forward/streams response now
  returns a `blocked` flag.
- ui Channels: attach a destination to multiple channels (no longer "moves");
  destination rows show a BLOCKED badge when another channel holds the target.
  Destinations "attached to" lists all channels.

Scenario supported: shared YouTube across Council + PAO channels; whichever goes
live first owns YouTube, the other's YouTube output is blocked until it frees.
GOOS=linux go build ./... + vite build + 12 vitest pass.

---

## 2026-06-05 — User guide (PR pending)

Added docs/USER_GUIDE.md — an operator/user guide covering sign-in & roles,
concepts, a quick start, and every screen (Ingest, Destinations, Channels,
Streams, Forward, Users), plus common workflows (including shared destinations /
the BLOCKED rule), an encoder cheat-sheet, troubleshooting, and administration.
Linked from README; CLAUDE.md working rules now require updating the guide in the
same PR as any user-facing change.

---

## 2026-06-05 — Remove the Forward page (PR pending)

The Forward page overlapped with Channels + Destinations and let users create
forwards outside the library/channel model (orphans). Removed it; manage outputs
via Destinations (targets) + Channels (routes).

- ui: deleted pages/ForwardManager.js; removed the Forward nav tab from every
  screen and the /routers-forward route. Landing + RequireOwner + Login redirects
  + the Navigator logo now go to /routers-channels. Ingest cross-links point to
  Channels. Backend forward API is unchanged (still used by Channels/Destinations).
- docs: USER_GUIDE.md drops the Forward section and updates flow/roles/concepts;
  README updates the Management UI list and "configure a destination" steps to the
  Channels/Destinations flow.

vite build + 12 vitest pass.

---

## 2026-06-05 — Slim the Ingest page (PR pending)

The Ingest page's per-stream URL generation overlapped with Channels (each
channel already shows its ingest URLs). Slimmed Ingest to its unique value.

- ui/src/pages/Ingest.js: removed the stream-name input and the per-stream RTMP/
  SRT/HLS URL fields (and the buildIngestUrls/SrsEnvContext usage). Kept the
  shared **Publish key** (reveal / owner rotate), an **SRT encryption** section
  (passphrase when enabled), and the **encoder reference**. Title now "Publish
  settings"; points users to a Channel's Ingest URLs for the actual URL.
- buildIngestUrls/ingestUrls.js still used by Channels (unchanged).
- docs: USER_GUIDE.md Ingest section + quick start updated (URL comes from a
  Channel); README Management-UI bullet updated.

vite build + 12 vitest pass.

## 2026-06-05 — Streams: fitted player + list all defined streams (PR pending)

Two Streams-page fixes found during testing.

1. **Watch player was clipping.** The preview embedded SRS's bundled
   `player.html` in a fixed-height iframe, so the video rendered at native size
   and overflowed/cropped the box.
   - ui/src/components/FlvPlayer.js (new): a self-contained flv.js player in a
     responsive 16:9 container; video uses `object-fit: contain` so it fits the
     modal and letterboxes (never crops). Live tuning (no stash buffer, latency
     chasing); cleans up the player on close/unmount; in-player error message
     when the stream isn't publishing.
   - ui/src/pages/Streams.js PreviewModal now renders <FlvPlayer> (iframe +
     /tools/player.html removed); modal widened to 760px.
   - ui/package.json: add flv.js ^1.6.2 (npm audit: 0 vulnerabilities).

2. **Only active streams were listed.** Streams showed just current publishers
   (plus session history). Now it lists **every channel-defined stream**, idle
   until published, so operators see the full roster.
   - Streams.js StreamsImpl: fetch /terraform/v1/mgmt/channels alongside
     streams/query + /api/v1/streams; build one entry per channel (IDLE until a
     matching publisher appears → ACTIVE) plus any live publisher with no channel
     ("Unmanaged"). FPS delta moved to a ref so it survives the rebuilt list.
   - Status filter ACTIVE/IDLE (was ACTIVE/DISCONNECTED); Watch disabled while
     idle; card shows the channel's friendly label; stats bar STREAMS/ACTIVE/IDLE.
- docs: USER_GUIDE.md Streams section + README Management-UI bullet updated.

**CI trim (same PR):** .github/workflows/pullrequest.yml dropped the
`test-zh-image`, `test-zh-installer`, and `test-en-installer` jobs and removed
them from the `test-pr-final` gate. The ZH jobs only differed from EN by UI
locale (`REACT_APP_LOCALE=zh` / `--language zh`) and ran the identical backend
suite — pure duplication for this English-only fork. The installer jobs tested
the `scripts/setup-ubuntu` systemd host-install path, which this fork doesn't
ship (deployment is Docker via deploy/azure-vm). Kept **Test EN image** as the
end-to-end smoke test of the published container.

vite build + 12 vitest pass.

## 2026-06-05 — Health badges for streams and forward outputs (PR pending)

At-a-glance health for the contribution feed and each egress, derived purely
from signals already in the API (no backend change).

- ui/src/components/HealthBadge.js (new): pure derivation + a `<HealthBadge>`.
  - `parseFrameLog(log)` extracts fps / bitrate / **speed** from the FFmpeg
    progress line (speed was previously ignored).
  - `contributionHealth({active, fps})` → HEALTHY / STALLED (live but fps===0,
    a frozen feed) / IDLE.
  - `egressHealth({enabled, running, blocked, speed, sourceLive})` → BLOCKED /
    OFF / DOWN (source live but not forwarding) / WAITING (source not live yet) /
    DEGRADED (speed < 0.94× real time — falling behind) / HEALTHY.
  - Levels render with distinct colours (green/amber/red/orange/grey).
- ui/src/components/HealthBadge.test.js (new): 14 unit tests for the three
  pure functions (12 → 26 vitest total).
- Streams.js: each card's status pill is now a contribution HealthBadge.
- Channels.js: per-destination egress HealthBadge (replaces the LIVE/IDLE/BLOCKED
  span); the metrics pill now includes **speed**; the source shows a HealthBadge;
  the channel header flags "▲ N need attention" when outputs are degraded/down.
- docs: USER_GUIDE.md Channels + Streams sections; README Management-UI bullets.

vite build + 26 vitest pass.

## 2026-06-05 — Fix: stream health falsely STALLED + stray "0" badge (PR pending)

The Streams contribution badge flipped to STALLED after ~10s and a literal "0"
rendered next to the bitrate pill, even though the feed (and the player) was fine.

- Root causes: (1) `{fps && <badge>}` rendered the number 0 when the computed FPS
  was 0 (React renders falsy numbers); (2) `contributionHealth` keyed STALLED off
  that FPS, which is a frame-count delta that reads 0 whenever the SRS
  `/api/v1/streams` snapshot is momentarily stale — a false positive.
- Fix: `contributionHealth({active, bitrate})` now uses the 30s receive bitrate
  (robust data-flow signal); STALLED only when active and bitrate is exactly 0.
  FPS/bitrate badges guarded with `> 0` so a 0 never renders. Channels source
  badge call + HealthBadge.test.js updated accordingly.

vite build + 26 vitest pass.

## 2026-06-06 — Per-channel Monitor view (PR pending)

A dedicated single-channel monitoring page — "one pane of glass" for a broadcast.

- ui/src/pages/Monitor.js (new): route `routers-monitor/:name`. Live preview of
  the contribution feed (reuses FlvPlayer; idle placeholder when no publisher),
  contribution health (codec/res/audio/bitrate/uptime), and an Outputs list with
  each destination's egress HealthBadge + FPS/bitrate/speed. 5s refresh; reuses
  the HealthBadge derivations. Read-only (control stays on Channels).
- ui/src/App.js: import Monitor + register the route under :locale.
- ui/src/pages/Channels.js: each channel card gets a **Monitor** button that
  navigates to /<locale>/routers-monitor/<name> (useNavigate + Locale).
- Scope: single-channel only; a multiview wall is deferred.
- docs: USER_GUIDE.md new Monitor section + TOC + Channels mention (and the
  Streams health wording corrected to data-flow, matching the v2.10.1 fix);
  README Management-UI bullet.

vite build + 26 vitest pass.

## 2026-06-06 — Runtime SRT encryption toggle (Ingest page) (PR pending)

Customers reported that whoever deploys the restreamer often doesn't know the
users' encryption requirements, so SRT AES encryption needs to be switchable
post-deploy from the UI (previously it was deploy-time env only).

Mechanism (no SRS config-file surgery): the launcher `auto/start_srs` already
sources `containers/data/config/.srs.env` (in the persistent /data volume) and
exports it before starting SRS. The toggle writes that file and restarts SRS;
the container's `bootstrap` supervisor exits when SRS stops and Docker
(`--restart always`) brings the whole service back up with the new env.

- platform/srt.go (new): `SrtManager` + endpoint `/terraform/v1/mgmt/srt/encryption`
  (query/update). State in Redis (`SRS_SRT_ENCRYPT`), seeded from the deploy-time
  `SRS_SRT_SERVER_PASSPHRASE` env for back-compat. On enable: validate/auto-
  generate a 32-char alphanumeric passphrase (CSPRNG), normalize pbkeylen
  (16/24/32). Writes `.srs.env` (always both vars; empty when disabled so it
  overrides any inherited -e env), responds, then SIGTERMs SRS (pid file) to
  trigger the restart.
- platform/srs-hooks.go: `secretQueryHandler` now sources the SRT passphrase from
  SrtManager (so channels' SRT URLs reflect the toggle), falling back to env.
- platform/main.go + service.go: construct + register srtManager.
- ui/src/pages/Ingest.js: replaced the read-only SRT section with an owner toggle
  — auto-generated, editable passphrase (Regenerate), AES key-length choice, a
  restart warning + confirm, and an auto-reload once the server is back. Non-owners
  see status + passphrase read-only.
- docs: USER_GUIDE Ingest section, README bullets, deploy/azure-vm/README SRT
  section (UI toggle is now the easy path; env is a pre-seed).

GOOS=linux go build ./... + vite build + 26 vitest pass.

## 2026-06-06 — Remove non-restreaming pages (Scenario/System/Components/Contact) (PR pending)

These upstream-oryx owner-only screens aren't relevant to the restreamer, so they
were removed along with their nav tabs.

- ui/src/App.js: dropped the imports + routes for Scenario, Settings (System),
  Components, Contact (kept RequireOwner — Users is still owner-only).
- Removed the four owner-only entries from ALL_NAV_ITEMS in all six nav-bearing
  pages (Channels, Destinations, Ingest, Monitor, Streams, Users). Owner nav is
  now just **Users · Logout**; everyone sees Ingest · Channels · Destinations ·
  Streams.
- ui/src/pages/Setup.js: post-first-run redirect now goes to /routers-channels
  (was /routers-scenario).
- Deleted pages: Scenario.js (+ ScenarioForward/Live/Others/Srt/Transcode/
  Tutorials), Settings.js, Components.js, Contact.js. (Backend endpoints those
  screens called are left in place — harmless and out of scope.)
- docs: USER_GUIDE roles wording; README "publish secret" now points to
  Ingest → Publish key (was System → Auth).

vite build + 26 vitest pass (also drops the noisy ScenarioSrt esbuild warning).

## 2026-06-06 — Remove the Streams page; fold its unique bits into Channels/Monitor (PR pending)

With per-channel **Monitor** (live preview + contribution & egress health) and
Channels (overview + control + source health), the Streams page was almost
entirely redundant. Its only unique value was (1) **Reset** a stuck publisher and
(2) visibility of **unmanaged** (no-channel) live streams — both folded in.

- Deleted ui/src/pages/Streams.js + its route/import in App.js + the Streams nav
  entry from the remaining nav pages (Channels, Destinations, Ingest, Monitor,
  Users). Nav is now Ingest · Channels · Destinations (+ owner Users · Logout).
- Monitor.js: added a **Reset source** button (kickoff /terraform/v1/mgmt/streams/
  kickoff) shown when the source is live, with confirm — recovers a stuck feed.
- Channels.js: added an **unmanaged streams** notice — live publishers whose name
  matches no channel are listed with a "⚠ N unmanaged stream(s) publishing" banner.
- ui/src/pages/Ingest.js: "confirm live under Streams" hint now points to the
  channel's Monitor view.
- docs: USER_GUIDE removed the Streams section + TOC entry, folded Reset/unmanaged
  into Monitor/Channels, fixed flow/roles/quick-start wording; README dropped the
  Streams bullet and noted Reset + unmanaged on the Monitor/Channels bullets.

vite build + 26 vitest pass.

## 2026-06-06 — UI redesign: Mantine design system, responsive shell, dark/light (v3.0.0)

A full front-end redesign onto a real design system, replacing the per-page
hand-rolled chrome with a single responsive shell and theme tokens.

- **Stack:** React 17 → 18 (createRoot); added **Mantine v7** (@mantine/core,
  hooks, notifications) + @tabler/icons-react + postcss-preset-mantine. Brand
  color = Mantine **blue**; theme in `src/theme.js`.
- **Shell:** `components/AppLayout.js` — responsive Mantine AppShell with a
  sidebar (Ingest · Channels · Destinations · owner Users), a top bar (logo,
  page title, **light/dark toggle**, account menu + sign out), and an Outlet,
  wired as a react-router layout route. Color scheme follows the OS and persists;
  sidebar collapses to a drawer on small screens. App is wrapped in
  MantineProvider(defaultColorScheme="auto") + Notifications.
- **Tokens:** `components/tokens.js` + scheme-aware CSS variables in `index.css`
  (`--app-bg`/`--app-surface`/`--app-panel`) — one source of truth replacing the
  6 copy-pasted burnt-orange token sets; gives a tinted page + raised cards in
  both schemes (fixes the white-in-dark main panel + no-contrast-in-light bugs).
- **Pages:** removed the 5 duplicated per-page NavBars; migrated Ingest, Channels,
  Monitor, Destinations, Users and the auth pages (Login/Setup/Logout/Forbidden)
  to Mantine. Monitor's two-column layout stacks on phones. In-page toasts +
  SrsErrorBoundary fallback are theme-aware/provider-independent.
- **Bootstrap removed entirely** (bootstrap, react-bootstrap, react-bootstrap-icons)
  along with orphaned components (Footer, Navigator, LanguageSwitch, PopoverConfirm,
  SwitchConfirmButton, Tutorials*). react-error-boundary v3→v4
  (useErrorHandler → useErrorBoundary().showBoundary); @testing-library/* bumped
  to React-18 versions. **No legacy-peer-deps shim** — from-scratch install
  resolves clean; `npm audit` = 0.
- Dev: `DEV_PROXY_TARGET` env points the dev proxy at a live deployment; default
  dev locale is `en` (was `zh`). Standalone `design.html` styleguide retained.
- docs: USER_GUIDE "The interface" section + README updated.

GOOS=linux go build ./... (unchanged) · vite build + 26 vitest pass · npm audit 0.

## 2026-06-06 — Redesign fixes: Monitor crash, mobile layout, ESLint guard (v3.0.1)

- **Fix:** opening a channel **Monitor** threw `ReferenceError: CARD is not defined`
  — the migration imported a subset of tokens into Monitor.js but the page uses
  CARD. Added the missing import.
- **Guard:** added ESLint (flat config, `no-undef`) wired into the `test` script
  (`eslint src && vitest run`) so CI's "Run UTest" catches undefined identifiers
  — the exact class of bug the bundler doesn't flag. (`lint` stays an echo to
  preserve the Makefile's pre-install build ordering; `npm run eslint` for manual.)
- **Mobile breakpoint pass:** channel/destination/user **card headers** now stack
  (title over actions) below 600px via a shared `.card-header`/`.card-actions`
  class instead of squeezing the title to one word per line; per-destination rows
  group their metrics/badge/toggle/✕ controls so they wrap below the label;
  Monitor header + output rows wrap. (index.css + the page cards.)

vite build + eslint + 26 vitest pass.

## 2026-06-06 — User invites (email + status + resend/cancel)

Owners can invite users by email and track their status. Access is still gated by
the email allowlist + Entra; the invite adds the user and emails them a Microsoft
sign-in link.

Backend:
- platform/email.go (new): SMTP sender via Go stdlib net/smtp (STARTTLS on 587,
  implicit TLS on 465) — no new deps. Configured by SMTP_HOST/PORT/USER/PASS/FROM
  + MGMT_BASE_URL (link in the email). `smtpConfigured()` gates sending.
- users.go: SimulcastUser gains status (invited|active), invitedAt, invitedBy,
  lastLoginAt (missing status defaults to active for pre-existing users). `create`
  takes an `invite` flag and sets status=invited; new actions `invite-resend` and
  `invite-cancel` (cancel deletes a not-yet-active user). create/resend return
  {emailSent, smtpConfigured, emailError} so the UI can fall back to a link.
- entra_auth.go: first successful sign-in flips invited→active and records
  lastLoginAt (best-effort). bootstrapOwner is created active.
- utils.go: SMTP_* + MGMT_BASE_URL env helpers.

Frontend (Users):
- Add User has a "Send an invite email" checkbox; status badges (INVITED/ACTIVE);
  Resend / Cancel on invited users; last-sign-in date on active users; a PENDING
  stat. When email isn't sent (no SMTP or send failed), an **invite-link modal**
  shows a copyable sign-in link (origin + PUBLIC_URL).

Deploy/docs: setup.sh passes SMTP_*/MGMT_BASE_URL; deploy README "Invite emails"
section; USER_GUIDE Users section; README bullet.

GOOS=linux go build ./... + eslint + vite build + 26 vitest pass.

## 2026-06-06 — Update + make FFmpeg updatable

The base images (ossrs/srs:5 / ossrs/oryx:focal-1) bundle FFmpeg 5.0.2 (May 2022,
old). The platform invokes "ffmpeg" from PATH (forward.go / trancode.go), which
resolved to the base image's /usr/local/bin/ffmpeg.

- Dockerfile: install a current self-contained **static FFmpeg** in the build
  stage and copy ffmpeg + ffprobe into the runtime image at /usr/local/bin
  (overriding the base's 5.0.2); re-point SRS's objs/ffmpeg/bin/ffmpeg symlink at
  it. The static build has no runtime deps and is amd64 (matches the amd64-only
  image).
- **Updatable** via a new `FFMPEG_URL` build arg (default: latest stable static
  release), so each image build picks up the current FFmpeg; pin/override with
  `--build-arg FFMPEG_URL=...` (e.g. a versioned johnvansickle or BtbN build).
- README FFmpeg section updated (static build + how to update/pin/verify).

Verified by CI (Build platform image + Test EN image's publish->forward media
test, which exercises the new ffmpeg). Confirm the version with
`docker exec oryx ffmpeg -version`.

## 2026-06-06 — Deploy hardening for unattended long-running operation

Closes the two most likely "left alone for months" failure modes found while
reviewing maintenance:
- deploy/azure-vm/setup.sh: Docker **log rotation** on the container
  (`--log-opt max-size=10m --log-opt max-file=3`) — SRS logs to console → Docker
  json logs were unbounded and could fill the disk over time.
- setup.sh: install + enable **unattended-upgrades** on the host so OS/Docker CVEs
  are patched even if the app isn't touched (writes /etc/apt/apt.conf.d/20auto-upgrades).
- deploy README: "Ongoing maintenance" section (backups, cert-timer check,
  periodic security rebuild).

No app/code change; deploy-only.

## 2026-06-06 — In-app System health panel + Azure Monitor guidance

Owner-only health visibility, plus docs for proper VM monitoring.

- platform/system.go (new): `/terraform/v1/mgmt/system` returns host + app metrics
  read from /proc + syscalls (no deps): CPU load (vs cores), memory used/avail,
  disk usage for / and /data, goroutines, OS threads, platform RSS + Go heap, host
  + process uptime, SRS-reachable (pings :1985), and FFmpeg-forward count (scans
  /proc for `ffmpeg`). main.go/service.go register it.
- ui/src/pages/System.js (new): owner-only **System** tab (route routers-system,
  nav entry) — live gauges (amber/red thresholds) refreshing every 5s. Read-only.
- docs: deploy README "Monitoring" section (in-app panel + Azure Monitor enable +
  action group + CPU/memory/availability alert rules); USER_GUIDE System section.

GOOS=linux go build ./... + eslint + vite build + 26 vitest pass.

## 2026-06-07 — UI tweaks: sidebar order, header title, Microsoft logo on login

- AppLayout: sidebar order is now Channels · Destinations · Ingest (· Users ·
  System for owners); the header next to the logo shows the app name
  "Ravnur Simulcast Manager" instead of the current page label.
- Login: the Microsoft four-square logo (inline SVG) sits left of the
  "Sign in with Microsoft" label.

eslint + vite build + 26 vitest pass.

## 2026-06-07 — Operator guide → MkDocs Material site on GitHub Pages

The operator/user guide is now a published documentation site instead of a single
long Markdown file, and is linked from inside the app.

- docs-site/ (new): MkDocs Material source — 13 pages (Home, Getting started,
  Concepts, Channels, Destinations, Ingest, Monitor, Users & invites, System
  health, Encoder settings, Troubleshooting, Glossary, Administration) seeded from
  the former docs/USER_GUIDE.md, restructured per section. requirements.txt pins
  mkdocs-material.
- mkdocs.yml (new): site config (blue brand, light/dark palette, Public Sans,
  search, nav). site_url = https://ravnur-inc.github.io/oryx-restream/.
- .github/workflows/docs.yml (new): builds (`mkdocs build --strict`) and deploys
  to GitHub Pages on push to main (paths docs-site/mkdocs.yml/this workflow) or
  manual dispatch. One-time setup: repo Settings → Pages → Source = "GitHub
  Actions".
- ui/src/components/AppLayout.js: bottom-of-sidebar **Documentation** link
  (IconBook + external-link badge) opens the Pages site in a new tab.
- docs/USER_GUIDE.md: reduced to a pointer stub → the published site + how to edit
  docs-site/ locally. README + CLAUDE.md rule #7 updated to reference the site.

eslint + vite build + 26 vitest pass.

## 2026-06-07 — Login page redesign (two-column SSO, from design handoff)

Rebuilt the sign-in screen to the high-fidelity design handoff: a two-column split
with the SSO form on the left and an always-dark branded "simulcast routing" panel
on the right.

- ui/src/pages/Login.js: rewritten with Mantine components + theme tokens (was
  hand-rolled inline styles). Brand lockup, "Sign in to your workspace" heading,
  two full-width SSO buttons (icon · label · chevron, hover nudges the chevron +
  blues the border), "Single sign-on" divider, identity-provider note, and a legal
  line. Footer has a 3-way Light/Auto/Dark **SegmentedControl** bound to
  `useMantineColorScheme`. Right panel: gradient + chevron watermark, LIVE pill,
  headline, animated routing diagram (source card → SMIL signal sparks → YouTube/
  Facebook/Twitch/Custom-RTMP chips), and a 99.98% / <2s / 20+ stat strip.
- **Microsoft/Entra** keeps the existing MSAL popup flow unchanged. **Google** is
  shown but wired to a placeholder ("Google sign-in isn't available yet — continue
  with Microsoft") since there's no backend Google OAuth flow. Per-provider loading
  state via `loadingProvider`.
- ui/src/index.css: login styles — `.login-shell` responsive grid (panel hidden
  ≤880px, form re-centres), `.login-sso` hover, `.login-dot` pulse keyframe,
  `.login-spark`, and a `prefers-reduced-motion` block disabling the animations.
- Reuses ravnur-logo.svg; the old `pattern-onboard.png` right-panel image is no
  longer referenced.
- docs-site/getting-started.md: button label updated to "Continue with Microsoft"
  + note that the Google button isn't active yet.

eslint + vite build + 26 vitest pass.

## 2026-06-07 — Fix: FFmpeg download blocked in CI (switch to GitHub source)

The static-FFmpeg fetch in the Docker build started failing on every PR/release:
johnvansickle.com returns **HTTP 415 to GitHub Actions runner IPs** (it blocks
datacenter/CI ranges). The same URL returns 200 from normal IPs, so it isn't
transient — re-runs don't help, and the image build was hard-blocked.

- Dockerfile: default `FFMPEG_URL` now points at **BtbN/FFmpeg-Builds** on GitHub
  (`.../releases/download/latest/ffmpeg-master-latest-linux64-gpl.tar.xz`), whose
  release CDN is reachable from CI.
- Extraction is now **layout-agnostic** — it `find`s the `ffmpeg`/`ffprobe`
  binaries after untarring instead of assuming a fixed strip depth, so the BtbN
  (`…/bin/`) and johnvansickle (top-level) layouts both work and `FFMPEG_URL` can
  still be overridden to either.
- Added curl resilience: `--retry 5 --retry-delay 3 --retry-connrefused` and a
  browser `User-Agent` (kept to flags curl 7.68 in the build image supports).

Docker-build-only change; no app/Go/UI code touched.

## 2026-06-07 — Google sign-in (SSO) alongside Microsoft Entra

Adds **Continue with Google** to the login page, wired to a real backend flow.
The button appears only when the server is configured for Google.

**Backend**
- platform/auth_common.go (new): `authorizeAndIssueSession()` — the
  provider-agnostic tail of SSO (user-store lookup / first-owner bootstrap /
  session-JWT issue / response), factored out of entra_auth.go so Entra and Google
  behave identically.
- platform/google_auth.go (new): `/terraform/v1/mgmt/auth/google` exchanges the
  SPA's OAuth **authorization code** at Google's token endpoint (using
  `GOOGLE_CLIENT_SECRET`, `redirect_uri=postmessage`), then reads the **verified**
  email from the returned ID token (validates aud = client ID, issuer = Google,
  expiry, `email_verified`). Signature re-verification is skipped — the token comes
  server-to-server from Google over TLS.
- platform/entra_auth.go: trimmed to validate-token → `authorizeAndIssueSession`.
- platform/utils.go: `envGoogleClientID` / `envGoogleClientSecret`; bootstrap email
  generalized to `envBootstrapEmail()` = `BOOTSTRAP_EMAIL` ?? `ENTRA_BOOTSTRAP_EMAIL`
  (existing deployments unaffected).
- platform/service.go: `/envs` now returns `googleClientId` (empty hides the
  button); google handler registered. main.go: `googleAuth = NewGoogleAuth()`.

**Frontend**
- ui: add `@react-oauth/google` (0 vulns). Login.js reads `googleClientId` from
  `SrsEnvContext` (/envs); when set, renders a real Google button inside
  `GoogleOAuthProvider` using the **auth-code popup flow** and posts the code to
  the backend (same shape as the Entra handler). When unset, the button is hidden.

**Deploy / docs**
- setup.sh passes `BOOTSTRAP_EMAIL` / `GOOGLE_CLIENT_ID` / `GOOGLE_CLIENT_SECRET`.
- deploy README "Authentication — Google" section (Google Cloud Web-app client,
  authorized JS origin, postmessage flow); docs-site getting-started + administration.

Authorization stays **by email**, shared across providers (no provider binding).
GOOS=linux go build ./... + eslint + vite build + 26 vitest pass.

## 2026-06-07 — Login panel copy: highlight SRT ingest (design handoff update)

Marketing-copy refresh on the login right panel (design_handoff_login_1) to call
out SRT ingest as a first-class, non-premium capability:

- ui/src/pages/Login.js: headline paragraph now reads "Ingest a single live stream
  over **RTMP or SRT** …" with "RTMP or SRT" emphasized in brand green. The
  routing-diagram source card gains **RTMP / SRT** protocol badges (SRT
  green-highlighted) top-right of the thumbnail, and its meta label changes from
  "Main Encoder" to "RTMP or SRT ingest". New `ProtoBadge` helper.

Right-panel cosmetic only; no auth/flow change. eslint + vite build + 26 vitest pass.

## 2026-06-07 — Header account menu shows the user's name, not their role

The top-right account button previously displayed the user's **role** ("owner" /
"editor"). It now shows the user's **name** — the commonly expected label.

- ui/src/components/AppLayout.js: the account button shows the full name
  (`firstName lastName`), falling back to the email when no name is set (e.g. a
  bootstrapped owner or an SSO user added without a name), then a generic
  "Account". Avatar initials are derived from the name when available, else the
  email. The role is no longer shown; the dropdown keeps the email + Sign out.

UI-only. eslint + vite build + 26 vitest pass.

## 2026-06-07 — Fix: header name was a stale sign-in snapshot

The account menu read the user record cached at **sign-in**, so a later name edit
in **Users** didn't show up until re-login (e.g. the bootstrap admin shown as
"bhudson (bootstrap admin)" while the Users card already said "Bruce Hudson").

- platform/users.go: new authenticated endpoint `POST /terraform/v1/mgmt/user/self`
  returns the caller's current record (minimal projection: firstName, lastName,
  email, role), looked up by the email the client holds. New `getUserByEmail`
  helper. Registered via `userManager.HandleSelf` in service.go. (The session JWT
  carries no user identity, so the email is supplied by the client; any authed
  user may call it and it returns only a name/role projection.)
- ui: `Token.updateUser()` refreshes the cached user; AppLayout fetches
  `/user/self` on mount and updates both the cache and its state, so the header
  reflects the live name/role without a re-login.

GOOS=linux go build ./... + eslint + vite build + 26 vitest pass.

## 2026-06-07 — Deploy: pull published image by default + auto-prune disk

`setup.sh` rebuilt the image locally on every run, so repeated upgrades piled up
old/dangling images and build cache — enough to fill a small VM disk (observed
~21 GB on a 28 GB box, none of it actually in `/data`; `/` and `/data` are the
same filesystem via the bind mount).

- deploy/azure-vm/setup.sh: **pulls the published image** by default
  (`ghcr.io/ravnur-inc/oryx-restream:$TAG`, default `latest`) instead of building.
  `BUILD=1` forces a local build, which is also the automatic **fallback** if the
  pull fails (e.g. a private GHCR package). `TAG=vX.Y.Z` pins a version. Source is
  cloned only when building. Pull mode needs no checkout at all.
- setup.sh now **prunes after each run** (`docker image prune -a -f` +
  `docker builder prune -f`) to reclaim old images/cache; the running image is
  referenced so it's kept. Summary prints the image actually run.
- deploy README: install section documents pull-by-default, `TAG`/`BUILD`, and the
  GHCR private-package note (`docker login ghcr.io` or make the package public).

Deploy-only; no app/Go/UI change. bash -n clean.

## 2026-06-08 — Docs: refresh deploy guide + README to the current UI/flow

Audited the deploy guide and project README and fixed stale references to
removed/renamed features (the UI was rebuilt around Channels/Destinations/Ingest/
Monitor and the Settings/Scenario/Streams pages were removed):

- deploy/azure-vm/README.md:
  - "Use it" + "Multiple restream destinations" now describe **Destinations →
    Channels** (was the removed **Scenario → Forward** flow).
  - UI-features paragraph rewritten to the real sidebar (Channels, Destinations,
    Ingest, Monitor, Users, System) — dropped the old "Forward / Streams / legacy
    SRT-transcode-system tabs" description.
  - HTTPS "manual alternatives" no longer point to the removed **Settings → HTTPS →
    SSL file** upload screen; it now documents dropping cert files at
    `~/oryx-data/config/nginx.{key,crt}` + restart (or using `certbot-setup.sh`).
  - "Re-run setup.sh" / "Security updates" notes updated from rebuild→**pull** the
    published image (matches the new pull-by-default deploy).
- README.md: Quick Start one-shot script described as **pull**-and-run (not
  clone/build); build-locally noted as `BUILD=1`.

Also fixed a pull-mode regression: `setup.sh` now **always keeps a repo clone** at
`~/oryx-restream` (cloning was previously skipped when pulling), so the deploy
helper scripts (`nsg-rules.sh`, `certbot-setup.sh`) are present on the VM and
`cd ~/oryx-restream && ./deploy/azure-vm/setup.sh` works again. Only `BUILD=1`
compiles from the clone; pull mode just uses it for the helper scripts. bash -n clean.

## 2026-06-08 — Browser tab branding: Ravnur favicon + "Ravnur Restreamer" title

The tab still showed the upstream **Oryx** favicon and title.

- ui/index.html: `<title>` → **Ravnur Restreamer**; added an SVG favicon
  (`<link rel="icon" type="image/svg+xml" href="/favicon.svg">`) ahead of the .ico
  fallback; description meta rewritten to the restreamer; `theme-color` → brand blue
  `#228be6`.
- ui/public: regenerated **favicon.ico** (16/24/32/48/64) and **logo192/512.png**
  from `src/resources/ravnur-logo.svg` (the green/blue play mark), and added
  `favicon.svg`. Replaces the Oryx-branded icons.
- ui/public/manifest.json: name → "Ravnur Restreamer", short_name → "Ravnur",
  added the SVG icon, theme_color → `#228be6`.

UI/asset-only. eslint + vite build + 26 vitest pass.

## 2026-06-08 — Fix: drop `-re` from forward (YouTube buffering / starved egress)

YouTube Studio warned "not receiving enough video to maintain smooth streaming"
while the destination's health badge read healthy.

- platform/forward.go: removed the unconditional **`-re`** input flag from the
  FFmpeg forward command. The forward input is a **live** source (SRS RTMP / RTSP),
  which already arrives in real time; `-re` paces *reading* to the input's native
  rate by FFmpeg's own clock (a FILE-input feature) and under-delivers on any clock
  drift, starving the output (YouTube buffering) even though the `-c copy` task is
  otherwise running fine. Forwarding now runs at the live source's rate.

Touches the protected forward.go intentionally — explicit fix for a live egress
quality bug. GOOS=linux go build ./... clean.

## 2026-06-08 — Monitor player: auto-reconnect + manual reload

The Monitor preview (FlvPlayer) showed "Stream unavailable" permanently and hung on
the first flv.js error — typically a harmless startup race (the player attaches
before the stream's first keyframe is buffered), so the stream was healthy but the
preview had given up with no retry.

- ui/src/components/FlvPlayer.js: on a flv.js error it now **auto-reconnects** with
  a 2.5s backoff (up to ~1 min) and shows a **"Connecting to the stream…"** state
  instead of an instant failure, so it self-heals when the feed becomes ready; after
  the retry budget it falls back to an **idle** state with a **Reload player**
  button. A small **reload** button is always available (top-right) for when the
  player hangs but the stream is good. Also stopped forcing `hasAudio/hasVideo`
  (let flv.js auto-detect tracks) to avoid spurious demux errors.

Preview-only (independent of ingest/forward). eslint + vite build + 26 vitest pass.

## 2026-08-06 — Fix: SRT encoder "connected" but the channel reads IDLE

A Haivision Makito X4 (SRT caller → port 10080, H.264/AAC, no passphrase) reported
**Connected**, but the channel's Monitor showed *"Source is idle"* and no video.

Root of the class of failure: the live/idle badge is derived **only** from Redis
`SRS_STREAM_ACTIVE`, which is written **only** by the `on_publish` hook. An SRT
socket that connects but never publishes — the usual cause being a stream ID that
lost its `#!::` prefix or its `,m=publish` suffix, so SRS treats the session as a
*player* — leaves the encoder happily "connected" and the channel permanently idle,
with nothing in the UI to say so.

- **ui/src/components/ingestUrls.js**: `buildIngestUrls` now also returns
  `srtHost` / `srtPort` / `srtLatency` / `srtPassphrase` alongside the existing
  `srtStreamId`, which was computed but **never rendered anywhere in the UI** even
  though the operator guide told hardware-encoder users to copy "the channel's
  Stream ID". The advertised `latency=1000` is now a named constant with a comment
  explaining why it deliberately differs from the server's `latency 200`
  (SRT negotiates the max; the higher caller value is for lossy WAN contribution).
- **ui/src/pages/Channels.js**: the Ingest URLs panel gained a **Hardware encoder
  (SRT caller)** block — SRT address, port, stream ID, latency and (when enabled)
  passphrase as individual copy fields, so a Makito/Teradek operator never
  hand-extracts the stream ID from the middle of a URL. Pasting the whole `srt://`
  URL is the trap: `#` is a fragment marker, so any URL-parsing field silently drops
  `m=publish`.
- **ui/src/pages/Monitor.js**: the idle placeholder is now self-diagnosing. It
  cross-checks the SRS `/api/v1/streams` payload the page **already fetches** every
  poll and distinguishes three cases: nothing publishing, a publisher registered
  under a different `app/stream` (wrong/truncated stream ID), and a publisher SRS
  has but the platform never registered (rejected publish key). The health badge
  tooltip carries the same detail.
- **ui/src/pages/Ingest.js**: hardware-encoder bullet points at the new fields and
  warns about the `#!::` / `,m=publish` truncation.
- **platform/srs-hooks.go**: fixed a latent bug — with `pubNoAuth=true` the verify
  handler returned *before* recording the stream, so `SRS_STREAM_ACTIVE` stayed
  empty: every channel read IDLE forever **and** forward.go (which picks its FFmpeg
  input from the same hash) never started a task, even though ingest worked. Auth
  disabled now skips only the secret check, not the bookkeeping.
- **platform/crontab.go**: added a 10s reconciler that evicts `SRS_STREAM_ACTIVE`
  entries with no matching live publisher in SRS (30s grace window; no-ops when the
  SRS API is unreachable so a restart can't wipe the hash). Entries were previously
  removed only by `on_unpublish`, so an SRS crash — or the restart `srt.go` performs
  to apply an SRT encryption change — left phantom "live" channels. It is a garbage
  collector only: it never *adds* entries, which would let a publish that failed
  auth become visible and forwarded.

Docs updated in the same change: `docs-site/encoder-settings.md` (encoder-field →
ingest-field mapping table, Makito X4 section, exact-copy warning),
`docs-site/troubleshooting.md` (new "encoder says connected but the channel stays
IDLE" entry), `docs-site/monitor.md` (idle placeholder now explains why).

GOOS=linux go build ./... clean.

---

### 2026-08-17 — Fix: SRS time_jitter corrupted timestamps on the forward path

**Symptom.** Both YouTube forwards (`English_YouTube`, `Spanish_YouTube`, fed by a
Haivision Makito over SRT) restarted every ~20s. FFmpeg reported `speed≈1.8–2.0x`,
YouTube's framerate read above the encoder's, and the Monitor looked jittery.

**Root cause — SRS, not the encoder.** The vhost never set `time_jitter`, so it ran
at the SRS default of `full`, which rewrites playback timestamps and recalibrates
gaps it deems large to a fixed 40ms. Forward tasks pull `rtmp://localhost/...` as
RTMP *players*, so they received SRS's rewritten timestamps rather than the
encoder's. On a 60fps ingest this made media time advance ~2x wall clock. Fixed by
setting `time_jitter zero` in the `__defaultVhost__` `play {}` block: the stream
still starts at zero (RTMP/YouTube expect that) but timing is passed through
untouched — the only correct behaviour for a `-c copy` restreamer.

**Verified on the live host.** Same channel, same encoder, before and after:

    before:  frame=1942  time=00:01:00.00  speed=1.88x  elapsed=0:00:31.93
    after:   frame=3501  time=00:01:00.01  speed=1.01x  elapsed=0:00:59.64

and the ~20s `forward start` / `abnormal speed=` restart cycle stopped entirely.

**How it was isolated.** Measuring at `rtmp://localhost/<stream>` with `-c copy -f
null -` gives `frame=`, `time=` and `elapsed=` in one line. Dividing `frame=` by
`elapsed=` separates "frames arriving at the wrong rate" from "frames arriving
correctly with wrong timestamps" — it was always the latter (~30fps then ~60fps
arriving correctly, timestamps inflated ~1.8–2.0x throughout). The decisive test was
a **known-good synthetic 1080p60 SRT source generated on the host**, which
reproduced the inflation with the encoder removed from the path entirely.

**Hypotheses refuted by measurement** — recorded so they are not re-litigated:
- *Duplicate publisher.* Would have doubled the frame *arrival* rate; it was 31.6/s
  against a 30fps encoder, then 60.8/s against 60fps. Never doubled.
- *SRS GOP-cache burst at reader connect.* A burst is transient; this was steady
  state for the full 60s of every measurement.
- *Encoder frame-rate misconfiguration.* Changing the Makito from a forced 30 to
  follow-input moved actual delivery from ~31.6fps to ~60.8fps and left the
  timestamp error unchanged (1.80x → 1.88x). It did usefully reveal that the source
  is 59.94/60, not the 1080p30 assumed at the outset; leave the encoder on
  follow-input.

**The watchdog was correct throughout.** `FFmpeg: abnormal speed=1.86x, fast=31,
mv=30, restart it` — `platform/utils.go` firing after 31 consecutive ticks above
1.5x. It reported a real fault rather than causing one. Thresholds
(`FFmpegAbnormalFastSpeed = 1.5`, `RestartFFmpegCountAbnormalSpeed = 30`) left
**unchanged**; raising them would have masked the corruption and shipped 2x-timed
media to YouTube.

**Changed — platform/containers/conf/srs.release{,-local,-mac}.conf**: added
`play { time_jitter zero; }` to `__defaultVhost__`, with a comment recording why the
SRS default is wrong here. Dev variants kept in step so local testing matches prod.

**Changed — platform/forward.go** (`doForward`), incidental hardening, independent
of the fix above:
- `-analyzeduration 1000000 -probesize 2000000` — the defaults (5s/5MB) spent up to
  5s buffering before a byte reached the destination on every (re)start.
- `-max_muxing_queue_size 2048`, `-flvflags no_duration_filesize` on RTMP output.

**Deliberately NOT changed — no read pacing.** `-readrate 1.0
-readrate_initial_burst 2` was drafted while the fast `speed=` was still unexplained,
then removed. Pacing the read to 1x of *media* time cannot repair upstream
timestamps; it only makes FFmpeg consume frames more slowly than they arrive, moving
the backlog into SRS until the reader is dropped. The existing "do not add `-re`"
comment now covers `-readrate` too and records the reasoning, because a fast
`speed=` reading will tempt the next reader to add pacing at this layer again.

**Also considered and dropped:** `mw_latency 100`, `gop_cache_max_frames 60`,
`tcp_nodelay on` and `-fflags +discardcorrupt` were staged against the burst and
lossy-SRT hypotheses. Both were refuted before deploy, so they were removed rather
than shipped as unverified tuning. (`gop_cache_max_frames` was additionally unverified
against the SRS 5 base image.)

Docs updated in the same change: `docs-site/troubleshooting.md`.

GOOS=linux go build ./... clean.

**Deploy note:** the live host was patched in-container for verification
(`/usr/local/oryx/platform/containers/conf/srs.release.conf`, backup at
`.bak`). That survives `docker restart` but **not** a re-run of `setup.sh` or an
image pull, since the config is baked into the image — this repo change must be
built and deployed to make it durable.

---

### 2026-08-25 — Fix: Entra sign-in 500 (unconfigured `ENTRA_CLIENT_ID`) + deploy config durability

**Symptom.** Entra sign-in on the live host completed MFA, then the login page showed
only `Request failed with status code 500`. It had worked a week earlier with no code
change.

**Root cause.** The container was running with an empty `ENTRA_CLIENT_ID`, so
`validateToken` (`platform/entra_auth.go`) returned `ENTRA_CLIENT_ID must be
configured` before any signature check. `setup.sh` passed
`-e ENTRA_CLIENT_ID="${ENTRA_CLIENT_ID:-}"` unconditionally, so a run from a shell
without the `export` (e.g. the documented `curl … | bash` upgrade one-liner) recreated
the container with an empty value and no warning. Config was only ever held in an
interactive shell, so it could not survive a re-deploy.

**Changed — ui/src/pages/Login.js:** both SSO catch blocks read
`err?.response?.data?.message`, but `ohttp.WriteError` sends unknown errors as a
**plain-text** body via `http.Error`, so `.message` was always `undefined` and the
real server message was replaced by axios's generic `Request failed with status
code 500`. Switched to the existing `apiError()` helper (`components/useToast.js`),
which already handles both the plain-text body and the oryx `{code, data}` envelope.
This also repairs the `not authorized` → `/routers-forbidden` redirect, which never
fired for either provider because the string it matched was never populated.

**Changed — deploy/azure-vm/setup.sh:**
- Sources `~/.oryx-env` (override: `ENV_FILE=`) on every run, so deploy config lives
  on disk instead of in shell history. Calling-shell exports still win.
- `ENTRA_CLIENT_ID` / `ENTRA_BOOTSTRAP_EMAIL` moved into the same conditional loop as
  the other SSO vars — an unset var is now omitted rather than injected as an empty
  override of the image default.
- Refuses to deploy when neither `ENTRA_CLIENT_ID` nor `GOOGLE_CLIENT_ID` is set
  (escape hatch: `ALLOW_NO_SSO=1`). Login is SSO-only with no password fallback, so
  that combination produces a healthy container serving a UI nobody can enter.
- Echoes `Microsoft Entra sign-in: ENABLED`, matching the existing Google line.
- Corrected a stale comment claiming a "password-only login" default.

**Added — deploy/azure-vm/oryx-env.example:** annotated template for `~/.oryx-env`.

**Not changed (candidate follow-up):** the Entra client ID is baked into the SPA at
build time (`ui/src/msalInstance.js`) and is not served from `/envs` the way
`googleClientId` is, so UI and server copies can still drift apart; and the Microsoft
button renders unconditionally, advertising a provider the server may not have
configured. Serving it from `/envs` and hiding the button when unset would make this
class of misconfiguration impossible rather than merely loud.

Docs updated in the same change: `deploy/azure-vm/README.md` (new "Deploy
configuration — `~/.oryx-env`" section; Entra/Google sections no longer teach the
`export` pattern; notes that the client ID must match the SPA build),
`docs-site/administration.md`.

`bash -n deploy/azure-vm/setup.sh` clean. No Go changes.

### 2026-12-03 — Security: harden TLS on the mgmt HTTPS listener (Aikido finding) + Go 1.21 → 1.27

**Finding (Aikido).** `mecknc.restreamer.ravnur.com:443` (host 443 → container 2443)
accepted TLS 1.0 and TLS 1.1 (`ECDHE-ECDSA-AES128-SHA`). Required: reject SSL 3.0,
TLS 1.0 and TLS 1.1; allow TLS 1.2 with secure suites, and TLS 1.3. Affected image
`ghcr.io/ravnur-inc/oryx-restream:6.0.0` (commit `446bca33`, built 2026-08-17).

**Root cause.** The only TLS termination point is the `platform` HTTPS server
(`platform/service.go`, `HTTPS_LISTEN`=2443). SRS has no TLS listener and nginx
isn't run. That server's `tls.Config` set only `GetCertificate`: no `MinVersion` and
no `CipherSuites`, so the policy came entirely from Go's defaults, which depend on
the compiler version.
- The shipped binary was built with **Go 1.21.13**. Confirmed by unpacking the
  UPX-compressed `/usr/local/oryx/platform/platform` from the 6.0.0 image and running
  `go version -m`. UPX is why basic diagnostics couldn't read the Go version. The Go
  comes from the `ossrs/srs:ubuntu20` build base, not from anything pinned in this
  repo. Go 1.21 servers default to a TLS 1.0 minimum and enable ECDHE-CBC-SHA1,
  static-RSA and 3DES suites. Go 1.21 has been EOL since August 2024.
- A compiler upgrade **alone would not have fixed it**. Verified: the old config
  built with Go 1.27.4 rejects TLS 1.0/1.1, but it still accepts
  `TLS_ECDHE_*_WITH_AES_{128,256}_CBC_SHA` on TLS 1.2. An explicit suite list is
  required.

**Changed.**
- **platform/tls.go (new):** `newHTTPSTLSConfig` sets `MinVersion: tls.VersionTLS12`
  and an AEAD-only TLS 1.2 allow-list: ECDHE-{ECDSA,RSA} with AES-128-GCM,
  AES-256-GCM and ChaCha20-Poly1305. `MaxVersion` is unset, so TLS 1.3 is enabled
  with Go's fixed suites. `newHTTPSServer` builds the mgmt HTTPS `http.Server` from
  it.
- **platform/service.go:** the HTTPS listener uses `newHTTPSServer(...)` instead of
  an inline `tls.Config` (and the now-unused `crypto/tls` import was dropped). The
  HTTP listeners (2022, `PLATFORM_LISTEN`) are unchanged.
- **Dockerfile:** new `golang:1.27.4` stage that replaces the base image's
  `/usr/local/go` (1.21.13) in the build stage, with `GOTOOLCHAIN=local`. After
  `make`, the build runs `go test -run TestHTTPSTLS`, so an image can't be built
  if the TLS policy regresses.
- **.github/workflows/pullrequest.yml:** `setup-go` pinned to `1.27.4` (was
  `>=1.16.0`, i.e. whatever the runner had cached). Added a named step,
  "TLS security regression tests (HTTPS listener)". The tests also run via the
  existing `make test`.
- **deploy/azure-vm/README.md:** "TLS policy" subsection with the production
  OpenSSL/sslscan verification procedure, plus a maintenance bullet on bumping the
  pinned Go toolchain.

**Certificate handling: unaffected.** Self-signed generation, certbot renewal (files
dropped into `config/nginx.{key,crt}`) and manual placement all go through
`CertManager.reloadCertificateFile`. That method swaps only the `*tls.Certificate`
returned by `GetCertificate`. The config is built once and never replaced, and
nothing uses `GetConfigForClient`. RSA and ECDSA certificates are both covered by
the suite list.

**Out of scope (unchanged):** outbound TLS clients in `callback.go` (user-configured
callback URLs; `InsecureSkipVerify` previously dismissed as intentional) and
`email.go` (already `MinVersion` TLS 1.2). RTMP/SRT/SRS config, ports and the
`go 1.18` directive in `platform/go.mod` are also unchanged. Bumping the directive
would change other GODEBUG defaults and loop-variable semantics, so it should be a
separate change.

**Tests — platform/tls_test.go (new, 9 tests, RSA + ECDSA certs).** They drive the
real `newHTTPSServer` through `ServeTLS` with real TCP handshakes. Every negative
case is paired with a positive control: the same client config must succeed against
a permissive server, so a rejection can't pass just because the client didn't
offer the protocol or suite. Rejections must also be server-sent alerts.
- TLS 1.0 / 1.1 rejected (`protocol version not supported`). The control negotiated
  `ECDHE-ECDSA-AES128-SHA`, the exact production finding.
- Raw SSL 3.0 ClientHello gets a `protocol_version` alert. Go clients can't speak
  SSL 3.0, so the bytes are hand-written.
- TLS 1.2 and TLS 1.3 accepted. Each approved AES-GCM and ChaCha20-Poly1305 suite
  negotiates individually.
- ECDHE CBC-SHA1 / CBC-SHA256 and static-RSA (GCM and CBC) suites rejected.
- In-process sslscan: every TLS 1.2 suite Go implements (including RC4/3DES) is
  tried one at a time, and exactly the approved suites for the cert type succeed.
- HTTPS GET over TLS 1.2 and 1.3 returns 200.
- Certificate hot-reload: ECDSA → RSA via `reloadCertificateFile` on a running
  server. The new cert is served and the policy still holds.

**Verification (local, 2026-12-03):**
- `gofmt` clean on changed files. `go build` OK on Go 1.27.4 and 1.21.13.
- `go test ./...` (platform) PASS on Go 1.27.4 and on 1.21.13. TLS tests also pass
  with `-race`.
- Mutation check: with the old config, the new tests FAIL on Go 1.21.13 (TLS 1.0/1.1,
  CBC-SHA1 and static-RSA accepted). On Go 1.27.4 they still FAIL on CBC-SHA1.
- `go vet`: only the existing `lostcancel` warnings (`service.go` `Run`,
  `test/main_test.go`). No new findings. `releases`/`test` modules build.
- Docker image built locally. The in-build TLS gate passed on Go 1.27.4. An isolated
  container (own network and volume, no host ports) was tested next to the
  unmodified 6.0.0 image, using Ubuntu 24.04's OpenSSL 3.0.13 and sslscan:
  - 6.0.0: TLS 1.0/1.1 **enabled**. TLS 1.2 includes `ECDHE-ECDSA-AES{128,256}-SHA`.
    This reproduces the Aikido finding.
  - Fixed image: TLS 1.0/1.1 → `alert protocol version` (70). sslscan shows SSLv2,
    SSLv3, TLSv1.0 and TLSv1.1 disabled. TLS 1.2 = `ECDHE-ECDSA-AES128-GCM-SHA256`,
    `ECDHE-ECDSA-AES256-GCM-SHA384`, `ECDHE-ECDSA-CHACHA20-POLY1305` only. TLS 1.3 =
    the three AEAD suites.
  - Container starts normally (SRS up, self-signed ECDSA cert created and loaded,
    forward worker running). `/mgmt/` and `/terraform/v1/host/versions` return 200
    over HTTPS (HTTP/2 on TLS 1.3) and over HTTP :2022. An unauthenticated mgmt API
    call is still rejected. RTMP :1935 is listening.
  - Not verified locally: end-to-end SRT/RTMP ingest → FFmpeg → YouTube restream,
    Entra/Google sign-in, and certbot renewal on the real host. None of these code
    paths changed.

**Rollback.** Redeploy the previous image (`TAG=6.0.0 ./deploy/azure-vm/setup.sh`).
No data or config migration is involved, but this reopens the finding. Clients that
only support TLS 1.0/1.1 (IE ≤ 10, Android ≤ 4.3, very old embedded agents) can't
reach the mgmt UI/API after this change. Encoders aren't affected: SRT/RTMP don't
use TLS.

**Release.** Publish as a new immutable tag (e.g. `v6.0.1`). Deploy with
`TAG=6.0.1` rather than `latest`, run the verification in `deploy/azure-vm/README.md`
→ "TLS policy", then re-run the Aikido scan.

**Deployed 2026-12-03:** `ghcr.io/ravnur-inc/oryx-restream:6.0.1` on the mecknc VM.
Public sslscan confirmed TLS 1.0/1.1 disabled and TLS 1.2 limited to the three
ECDHE-ECDSA AEAD suites. Restreaming confirmed working.

### 2026-12-03 — Fix: `setup.sh` could silently deploy stale code instead of the requested image

**Incident.** Deploying v6.0.1 with `cd ~/oryx-restream && TAG=6.0.1
./deploy/azure-vm/setup.sh` left production on the old TLS behaviour. The container
was running `oryx-restream:local`, built on the VM from a checkout one commit behind
the fix. Three defects combined:
1. **No update when run from the clone.** `ensure_source` updated the clone only when
   run from *outside* it. The documented re-run (`cd ~/oryx-restream && ./setup.sh`)
   took the "Using current repo checkout" branch, which uses the tree as-is.
2. **Silent fallback on a pinned tag.** `docker pull` failed with `denied`, caused by
   a stale `ghcr.io` login on the VM; the package is public. The script then built
   locally from that stale tree and deployed it, even though a specific `TAG` had
   been requested. This probably affected earlier "pull latest" deploys too.
3. **Env file beat the command line.** `~/.oryx-env` was sourced *after* the
   defaults, so `TAG=`/`BUILD=` in the file overrode a one-off `TAG=6.0.1 ./setup.sh`.
   That contradicts the README and `oryx-env.example`. It didn't bite this time
   (the file sets neither).

**Changed — deploy/azure-vm/setup.sh:**
- When run from inside the clone, it fetches and fast-forwards to `origin/$BRANCH`,
  but only when the tree is clean (tracked files) and on `$BRANCH`. It never
  resets or discards anything. Otherwise it warns how many commits behind it is.
- If the update changed `setup.sh`, it re-execs the new version once (guarded by
  `ORYX_SETUP_REEXEC`).
- The script now runs from a private temp copy of itself, because bash reads
  scripts incrementally and a git update rewriting the running file could corrupt
  the run. This also protects the existing `reset --hard` branch. It's skipped for
  `curl | bash`.
- Local builds (`BUILD=1` or fallback) are refused when the checkout is known to be
  stale. `ALLOW_STALE_BUILD=1` overrides.
- A failed pull with a pinned `TAG` is now a hard error and leaves the running
  container untouched. Only `TAG=latest` still falls back to a local build, with
  a loud warning. A `denied` error prints the `docker logout ghcr.io` hint.
- Caller-exported variables are re-applied after sourcing `~/.oryx-env` (readonly
  ones excepted), so the command line wins as documented.
- A leading `v` in `TAG` is stripped (`v6.0.1` → `6.0.1`); GHCR tags have no `v`.
- The summary shows the image version label, or `local build of <commit>`.

**Docs — deploy/azure-vm/README.md:** `TAG=6.0.1` examples (were `v3.5.2`/`vX.Y.Z`,
which don't exist on GHCR). Documents the update-from-clone behaviour, pull-failure
behaviour, the `denied` → `docker logout ghcr.io` fix, and the
`docker inspect oryx --format '{{.Config.Image}}'` check. Replaced the stale
"private package" note.

**Verification:** `bash -n` clean; shellcheck 0.10.0 `-S style` clean (as before).
A behavioural harness ran the real script in a container against a local origin
repo, a VM clone and a stub `docker`. 32/32 checks pass across 8 scenarios:
fast-forward; shell `TAG` beats the file; `v` stripped; self-update re-exec runs
once; dirty+stale `BUILD=1` refused (local edit preserved), with the override
working; pinned-tag `denied` aborts without touching the container; `latest`
falls back loudly; another branch is left alone; no temp files left. The same
harness against the previous script fails 22/32, reproducing the incident.

### 2026-12-03 — Security: clear all open Dependabot alerts (UI npm + docs-site pip)

**Before:** 65 open Dependabot alerts on `main`: 64 in `ui/package-lock.json`, 1 in
`docs-site/requirements.txt`. 2 critical (`shell-quote`, `cross-spawn`) and 24+ high.
`npm audit` reported 22 advisories. None are in the Go module.

**Removed: 9 unused UI dependencies.** These were upstream leftovers with zero
imports anywhere in the repo (checked `ui/src`, configs, Makefile and HTML):
`minimatch`, `moment`, `shell-quote`, `semver`, `ejs`, `file-saver`,
`country-flag-icons`, `recharts`, `web-vitals`. Removing them dropped 44 packages
and cleared their alerts without needing major upgrades.

**Major upgrades (the old lines have no patched release):**
- `i18next` 21 → 27 and `react-i18next` 11 → 18. Usage is a plain `init` with
  bundled resources plus `t()` in 3 components. There are no plural keys, which
  are the main breaking area between 21 and 27.
- `react-router-dom` 6 → 7.18.7. 6.x has no fix for the open-redirect
  (`<Link>`/`useNavigate`) and `matchPath` ReDoS advisories. The app uses only
  declarative routing (`BrowserRouter`/`Routes`/`Route`/`Outlet`/`NavLink` + hooks),
  and every navigation target is absolute, so v7's relative-splat-path change
  doesn't apply.

**In-range fixes:** `npm audit fix` updated axios 1.21.1, vite 6.4.6, vitest 4.1.12,
postcss 8.5.34 and transitive cross-spawn, follow-redirects, form-data, js-yaml,
brace-expansion, ws, nanoid and others. The `package.json` floors for axios, vite,
postcss and vitest now point at the patched versions.

**docs-site:** `mkdocs-material` 9.5.39 → 9.8.2. `mkdocs build --strict` is clean.

**Verification:**
- `npm audit`: 0. `npm test` (eslint + vitest): 26/26. `vite build` OK.
- Headless Chromium compared the published `6.0.1` image with an image built from
  this change, both fresh containers. It covered the Setup page (en/zh), the root
  redirect, first-run setup through the form (token issued), and every signed-in
  route: ingest, channels, destinations, users, system, `monitor/:name`,
  forbidden, and the unknown-route fallback. URLs, visible text and navigation
  were identical apart from the live CPU-load reading. 0 page or console errors.

**Released:** v6.0.2 (`ghcr.io/ravnur-inc/oryx-restream:6.0.2`, with #88). Open
Dependabot alerts after merge: 0.

### 2026-12-03 — Dependabot PR backlog cleared + grouped Dependabot config

**Backlog.** 13 Dependabot PRs (#69–#86) had accumulated since 2026-06, one per
package. After #89 none was mergeable:
- **#70, #71, #75, #76, #78, #81, #83, #84, #85, #86** targeted versions at or below
  what `main` now has. Closed as superseded by #89.
- **#72** (`shell-quote`) was obsolete: #89 removed the package. Closed.
- **#82** (`mkdocs-material` 9.7.7) was superseded: `main` has 9.8.2. Closed.
- **#69** (vite 6 → 8, @vitejs/plugin-react 4 → 6) is a two-major toolchain
  upgrade, not a security fix: no open alert depends on it, and vite 6.x is still
  patched. It also conflicted with `main`. Closed as deferred and tracked in #90 as
  a planned upgrade.

**Added — .github/dependabot.yml** (the repo previously had none, so only per-package
security PRs were raised):
- `npm` (`/ui`) and `gomod` (`/platform`, `vendor: true` because dependencies are
  vendored): weekly. One grouped PR for minor/patch version updates and one
  grouped PR for security updates. Major bumps are ignored for version updates;
  they're done as planned upgrades.
- `docker` (`/`): weekly, grouped, majors ignored. Mainly for the pinned
  `golang:X.Y.Z` toolchain stage. When it bumps Go, update `go-version` in
  `.github/workflows/pullrequest.yml` to match (Dependabot doesn't edit that).
  Every `FROM` uses the `${ARCH}` build-arg prefix, so whether Dependabot can
  resolve these images is confirmed by its first run (see below).
- `pip` (`/docs-site`) and `github-actions` (`/`): monthly, grouped. Action majors
  are included because they're mostly runtime bumps.

**Verification:** the config validates against the SchemaStore `dependabot-2.0`
JSON schema.

### 2026-12-15 — Security: enable post-quantum TLS key exchange (X25519MLKEM768) (Aikido finding)

**Finding (Aikido).** The mgmt HTTPS listener (`mecknc.restreamer.ravnur.com:443`, host
443 → container 2443) on `ghcr.io/ravnur-inc/oryx-restream:6.0.2` doesn't support hybrid
post-quantum key exchange. A TLS 1.3 client that offers only `X25519MLKEM768` gets
alert 40 (`handshake_failure`); TLS 1.3 with classical X25519 succeeds.

**Root cause (confirmed).** Go 1.27.4 supports ML-KEM, and `platform/tls.go` sets no
`CurvePreferences`, so the key-exchange groups come from Go's defaults. For the main
module, Go derives the default GODEBUG settings from the `go` line in
`platform/go.mod`, which is `go 1.18`. That keeps pre-Go-1.24 behaviour:
`tlsmlkem=0` removes `X25519MLKEM768` from the default curve list. There is no
`GODEBUG` in the Dockerfile or deploy files, and no `//go:debug` in the source.
- Before: `cd platform && go list -mod=vendor -f '{{.DefaultGODEBUG}}' .` →
  `...,tls10server=1,tls3des=1,tlsmlkem=0,tlsrsakex=1,tlssecpmlkem=0,tlssha1=1,...`
- After: same command → `...,tlsmlkem=1,tlssecpmlkem=0,...`. Every other setting is
  unchanged.

**Changed.**
- **platform/go.mod:** added `godebug tlsmlkem=1` below `go 1.18`, with a comment. This is
  a targeted override (supported since Go 1.23 regardless of the `go` line). It changes only
  this one default. `vendor/modules.txt` is unaffected: `-mod=vendor` builds stay consistent.
- **platform/tls.go:** comment only. `CurvePreferences` stays unset on purpose: Go's
  defaults are now `X25519MLKEM768` (TLS 1.3 only), then X25519, P-256 and P-384. Pinning a list
  would freeze it and lose groups that later Go releases add.
- **deploy/azure-vm/README.md:** key-exchange row in the TLS policy table, and a
  post-quantum check using OpenSSL 3.5 in a throwaway container (the VM's OpenSSL 3.0
  can't offer ML-KEM).
- **Not changed:** `tlssecpmlkem` (SecP256r1MLKEM768 / SecP384r1MLKEM1024). It isn't part of the
  finding and can be enabled later the same way.

**Preserved hardening.** `MinVersion` TLS 1.2, the AEAD-only TLS 1.2 suite allow-list,
TLS 1.3 enabled, certificate handling via `GetCertificate`. No changes to certificates,
Ubuntu, OpenSSL or the reverse proxy.

**Tests — platform/tls_test.go (+3 tests, 1 extended).**
- `TestHTTPSTLS_PostQuantumKeyExchange` (RSA + ECDSA): a TLS 1.3 client offering only
  `X25519MLKEM768` must negotiate it, which is the exact Aikido case. A positive control
  (a permissive server with an explicit `X25519MLKEM768` list) must accept the same
  client first. A client offering PQ plus classical groups must get PQ.
- `TestHTTPSTLS_ClassicalKeyExchange` (RSA + ECDSA): X25519, P-256 and P-384 each negotiate
  on TLS 1.3 and TLS 1.2, under the approved AEAD suites. A TLS 1.2 client listing
  `X25519MLKEM768` first falls back to X25519 (ML-KEM is TLS 1.3-only).
- `TestHTTPSTLS_DefaultCurvePreferences`: `newHTTPSTLSConfig` must leave `CurvePreferences` nil.
- `TestHTTPSTLS_CertificateReloadKeepsPolicy`: after the ECDSA → RSA hot reload (the
  certbot renewal / manual upload path), an ML-KEM-only TLS 1.3 handshake succeeds.
- These run in the existing CI step `-run 'TestHTTPSTLS'` and in the Dockerfile's in-build TLS gate.

**Verification (local, 2026-12-15, `golang:1.27.4` linux/amd64):**
- `go test -mod=vendor -count=1 -v -run TestHTTPSTLS .`: all 12 tests PASS. `go test ./...`
  (platform) PASS. gofmt clean on changed files. `go vet` shows only the existing
  `lostcancel` warning in `service.go`.
- **Negative check:** with `GODEBUG=tlsmlkem=0` (= the 6.0.2 default), the PQ tests and the
  reload test FAIL with `remote error: tls: handshake failure`, while the control passes.
  This reproduces alert 40, so the tests detect the regression.
- **Docker image** built from a clean LF `git archive` (the in-build TLS gate passed) and
  run on an isolated network with a fresh volume. The self-signed ECDSA certificate
  was created at first boot. Probed with OpenSSL 3.5.10 (alpine 3.22):
  - TLS 1.3 `-groups X25519MLKEM768` → `Negotiated TLS1.3 group: X25519MLKEM768`,
    TLS_AES_128_GCM_SHA256.
  - TLS 1.3 with OpenSSL's default groups → X25519MLKEM768 (PQ preferred).
  - TLS 1.3 X25519 / P-256 / P-384 → each negotiated.
  - TLS 1.2 X25519 or P-256 → `ECDHE-ECDSA-AES128-GCM-SHA256`. TLS 1.2 offering
    X25519MLKEM768:X25519:P-256 → X25519.
  - TLS 1.0 / 1.1 (client at `@SECLEVEL=0`) → alert 70 (protocol version).
    `ECDHE-ECDSA-AES128-SHA` and static-RSA `AES128-GCM-SHA256` on TLS 1.2 → alert 40.
  - Shipped binary (after `upx -d`): `go version -m` → `go1.27.4`, `DefaultGODEBUG` contains
    `tlsmlkem=1`.
- Not verified locally: the real host's Let's Encrypt certificate and certbot renewal
  (the code path is covered by the reload test and is unchanged), and the Aikido rescan.

**Evaluation: raising the `go` line in platform/go.mod (deferred, separate change).**
The vendor tree stays consistent at every candidate line, but the change is not trivial:
- `go 1.21`–`go 1.24`: `go test` fails at vet's stdversion check
  (`tls.X25519MLKEM768 requires go1.24`, `ConnectionState.CurveID requires go1.25`).
  `go 1.25`+ is the minimum that keeps the current tests building.
- `go 1.27` passes `go test` but flips about 27 other defaults. The ones relevant here:
  - `httpmuxgo121`: Go 1.22 ServeMux pattern semantics for every mgmt API route.
  - `httplaxcontentlength`, `httpservecontentkeepheaders` and `httpservecontentmaxranges`.
  - `tlssha1=0`: SHA-1 signatures in TLS 1.2.
  - `tlssecpmlkem=1`.
  - The x509 group (`x509usepolicies`, `x509negativeserial`, `x509rsacrt`, `x509sha256skid`), which
    affects certificate parsing of uploaded and certbot certs.
  - `urlstrictcolons` and `urlmaxqueryparams`, `rsa1024min`, `panicnil`, `randseednop`,
    `asynctimerchan` and the container-aware GOMAXPROCS settings.
  - Go 1.22 per-iteration loop variables.
- Recommendation: do it as its own PR to `go 1.27` (and drop the `godebug` line then),
  gated on the full `make test` plus a smoke test of the mgmt UI/API, sign-in and cert upload.

**Rollback.** Redeploy `TAG=6.0.2`. No data or config migration is involved. This only
removes the PQ group again.

**Release.** `v6.0.3` → `ghcr.io/ravnur-inc/oryx-restream:6.0.3`. Deploy with
`BUILD=0 TAG=6.0.3 ./deploy/azure-vm/setup.sh`, then check
`openssl s_client -connect mecknc.restreamer.ravnur.com:443 -tls1_3 -groups X25519MLKEM768`
(OpenSSL 3.5+) and re-run the Aikido scan.
