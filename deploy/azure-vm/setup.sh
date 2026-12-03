#!/usr/bin/env bash
#
# Copyright (c) 2022-2024 Winlin
#
# SPDX-License-Identifier: MIT
#
# One-shot deploy of the Ravnur Oryx SRT->RTMP restreamer onto a Linux VM
# (tested on Ubuntu 22.04 / 24.04 with Docker installed). Idempotent: re-run it
# to pull the latest published image and recreate the container.
#
# By default it PULLS the published image from GHCR (fast, no local build churn)
# and prunes old images/cache afterwards. Set BUILD=1 to build locally from the
# checkout instead. If pulling `latest` fails it falls back to a local build (with a
# loud warning); a pinned TAG never falls back, because a local build would not be
# that version. The checkout is fast-forwarded to origin/$BRANCH first, so a local
# build never silently compiles stale code.
#
# Usage:
#   # fresh box, pull the published image (no clone needed):
#   curl -fsSL https://raw.githubusercontent.com/Ravnur-Inc/oryx-restream/main/deploy/azure-vm/setup.sh | bash
#   # pin a version:        TAG=6.0.1 ./deploy/azure-vm/setup.sh   (a leading "v" is accepted)
#   # build locally:        BUILD=1 ./deploy/azure-vm/setup.sh
#
# Env overrides: REPO_URL, BRANCH, SRC_DIR, IMAGE, TAG, BUILD, NAME, DATA_DIR,
# ALLOW_STALE_BUILD (1 = build even if the checkout could not be brought up to date)
set -euo pipefail

# Run from a private copy of this script. The source update below can rewrite this
# very file (git fast-forward / reset), and bash reads scripts incrementally, so an
# in-place edit could corrupt the rest of the run. (Skipped for `curl | bash`.)
if [ -z "${ORYX_SETUP_COPY:-}" ] && [ -f "${BASH_SOURCE[0]:-}" ]; then
  ORYX_SETUP_COPY="$(mktemp)"
  cp "${BASH_SOURCE[0]}" "$ORYX_SETUP_COPY"
  export ORYX_SETUP_COPY
  exec bash "$ORYX_SETUP_COPY" "$@"
fi
if [ -n "${ORYX_SETUP_COPY:-}" ]; then trap 'rm -f "$ORYX_SETUP_COPY"' EXIT; fi
SCRIPT_ARGS=("$@")

REPO_URL="${REPO_URL:-https://github.com/Ravnur-Inc/oryx-restream.git}"
BRANCH="${BRANCH:-main}"
SRC_DIR="${SRC_DIR:-$HOME/oryx-restream}"
IMAGE="${IMAGE:-ghcr.io/ravnur-inc/oryx-restream}"  # published image repo to pull
TAG="${TAG:-latest}"                                # tag to pull (e.g. 6.0.1 to pin)
BUILD="${BUILD:-0}"                                 # set to 1 to build locally instead
LOCAL_IMAGE="oryx-restream:local"                   # tag used for local builds
NAME="${NAME:-oryx}"
DATA_DIR="${DATA_DIR:-$HOME/oryx-data}"

# Persistent deploy config. Env vars set only in an interactive shell are lost on
# the next run - and because the mgmt UI is SSO-only, silently recreating the
# container without ENTRA_CLIENT_ID locks everyone out of it. Keep the settings in
# this file instead so every run (including an unattended one) picks them up.
# Anything exported in the calling shell still wins over the file.
ENV_FILE="${ENV_FILE:-$HOME/.oryx-env}"
if [ -f "$ENV_FILE" ]; then
  echo "==> Loading deploy config: $ENV_FILE"
  # Snapshot the caller's exported variables and re-apply them after sourcing, so a
  # one-off `TAG=6.0.1 ./setup.sh` really does win over TAG= in the file (sourcing
  # alone would let the file override the command line). Readonly vars are skipped.
  caller_env="$(export -p | grep -v '^declare -[a-zA-Z]*r')"
  set -a
  # shellcheck disable=SC1090
  . "$ENV_FILE"
  set +a
  eval "$caller_env"
  unset caller_env
fi

# GHCR image tags have no leading "v" (git tag v6.0.1 -> image 6.0.1).
TAG="${TAG#v}"

# Use sudo for docker only if the daemon isn't reachable as the current user.
DOCKER="docker"
if ! docker info >/dev/null 2>&1; then
  if sudo -n docker info >/dev/null 2>&1 || sudo docker info >/dev/null 2>&1; then
    DOCKER="sudo docker"
    echo "NOTE: using sudo for docker. To avoid this: sudo usermod -aG docker \$USER && newgrp docker"
  else
    echo "ERROR: Docker is not installed or not running." >&2
    exit 1
  fi
fi

# Ensure the Docker daemon starts on boot, so the container's --restart always
# brings Oryx back after a VM reboot.
sudo systemctl enable docker >/dev/null 2>&1 || true

# Enable unattended security updates on the host so OS/Docker CVEs are patched
# even if the app is left untouched. Best-effort (Debian/Ubuntu only).
if command -v apt-get >/dev/null 2>&1; then
  echo "==> Enabling unattended security upgrades"
  sudo DEBIAN_FRONTEND=noninteractive apt-get install -y unattended-upgrades >/dev/null 2>&1 || true
  printf 'APT::Periodic::Update-Package-Lists "1";\nAPT::Periodic::Unattended-Upgrade "1";\n' \
    | sudo tee /etc/apt/apt.conf.d/20auto-upgrades >/dev/null || true
fi

# Get the source (clone/update). Always kept on disk — even in pull mode — so the
# deploy bundle's helper scripts (nsg-rules.sh, certbot-setup.sh) are available and
# re-running `./deploy/azure-vm/setup.sh` from the clone works. It's a small
# checkout; only `BUILD=1` actually compiles from it.
ensure_source() {
  if [ -f "./Dockerfile" ] && [ -d "./platform" ]; then
    SRC_DIR="$(pwd)"
    echo "==> Using current repo checkout: $SRC_DIR"
    update_checkout "$SRC_DIR"
  elif [ -d "$SRC_DIR/.git" ]; then
    echo "==> Updating existing clone: $SRC_DIR"
    git -C "$SRC_DIR" fetch origin "$BRANCH"
    git -C "$SRC_DIR" checkout "$BRANCH"
    git -C "$SRC_DIR" reset --hard "origin/$BRANCH"
    cd "$SRC_DIR"
  else
    command -v git >/dev/null 2>&1 || { sudo apt-get update -y && sudo apt-get install -y git; }
    echo "==> Cloning $REPO_URL ($BRANCH) -> $SRC_DIR"
    git clone --branch "$BRANCH" "$REPO_URL" "$SRC_DIR"
    cd "$SRC_DIR"
  fi
}

# Bring a checkout we were run from up to date without discarding anything: only a
# fast-forward, and only when it's clean (tracked files) and on $BRANCH. Otherwise
# say how stale it is and mark it, because a local build compiles whatever is
# checked out. If the update changed this script, restart with the new version.
SOURCE_STALE=0
update_checkout() {
  local dir="$1" cur before after behind
  if ! git -C "$dir" rev-parse --git-dir >/dev/null 2>&1; then
    echo "    not a git checkout - using it as-is"
    return 0
  fi
  if ! git -C "$dir" fetch -q origin "$BRANCH"; then
    echo "WARNING: could not fetch origin/$BRANCH - using the checkout as-is." >&2
    SOURCE_STALE=1
    return 0
  fi
  cur="$(git -C "$dir" rev-parse --abbrev-ref HEAD)"
  before="$(git -C "$dir" rev-parse HEAD)"
  if [ "$cur" = "$BRANCH" ] && [ -z "$(git -C "$dir" status --porcelain --untracked-files=no)" ] \
     && git -C "$dir" merge -q --ff-only "origin/$BRANCH" >/dev/null 2>&1; then
    after="$(git -C "$dir" rev-parse HEAD)"
    if [ "$before" = "$after" ]; then
      echo "    up to date with origin/$BRANCH ($(git -C "$dir" rev-parse --short HEAD))"
      return 0
    fi
    echo "    updated $(git -C "$dir" rev-parse --short "$before") -> $(git -C "$dir" rev-parse --short "$after") (origin/$BRANCH)"
    if [ -z "${ORYX_SETUP_REEXEC:-}" ] && \
       ! git -C "$dir" diff --quiet "$before" "$after" -- deploy/azure-vm/setup.sh; then
      echo "==> setup.sh itself changed - restarting with the updated version"
      rm -f "${ORYX_SETUP_COPY:-}"
      cd "$dir"
      ORYX_SETUP_REEXEC=1 ORYX_SETUP_COPY="" exec bash "$dir/deploy/azure-vm/setup.sh" "${SCRIPT_ARGS[@]}"
    fi
    return 0
  fi
  behind="$(git -C "$dir" rev-list --count "HEAD..origin/$BRANCH")"
  if [ "$behind" != "0" ]; then
    SOURCE_STALE=1
    echo "WARNING: this checkout is on '$cur', $behind commit(s) behind origin/$BRANCH, and was" >&2
    echo "         not updated (local changes, another branch, or not a fast-forward)." >&2
  fi
}

# Refuse to build a checkout that's known to be behind origin, unless asked to.
require_fresh_source() {
  if [ "$SOURCE_STALE" = "1" ] && [ "${ALLOW_STALE_BUILD:-0}" != "1" ]; then
    echo "ERROR: refusing to build from a stale checkout ($(git rev-parse --short HEAD 2>/dev/null || echo '?'))." >&2
    echo "       Update it (git pull --ff-only origin $BRANCH), or set ALLOW_STALE_BUILD=1." >&2
    exit 1
  fi
}

# Build the image locally, retrying transient Docker Hub pull timeouts.
build_image() {
  require_fresh_source
  echo "==> Building image: $LOCAL_IMAGE (source $(git rev-parse --short HEAD 2>/dev/null || echo 'unknown'))"
  local attempt
  for attempt in 1 2 3; do
    if $DOCKER build -t "$LOCAL_IMAGE" -f Dockerfile .; then return 0; fi
    echo "    build attempt $attempt failed (often a transient Docker Hub pull timeout); retrying in 10s..."
    sleep 10
  done
  echo "ERROR: build failed after 3 attempts." >&2
  exit 1
}

# 1. Always fetch the source so the helper scripts + setup.sh live on the VM.
ensure_source

# 2. Decide the image to run: pull the published image by default (fast, no local
# build churn), or build locally when BUILD=1 or the pull fails.
if [ "$BUILD" = "1" ]; then
  build_image
  RUN_IMAGE="$LOCAL_IMAGE"
else
  PULL_IMAGE="${IMAGE}:${TAG}"
  echo "==> Pulling published image: $PULL_IMAGE"
  pull_log="$(mktemp)"
  if $DOCKER pull "$PULL_IMAGE" 2>&1 | tee "$pull_log"; then
    RUN_IMAGE="$PULL_IMAGE"
  else
    echo "ERROR: could not pull $PULL_IMAGE" >&2
    if grep -qi 'denied' "$pull_log"; then
      echo "       'denied' usually means a stale ghcr.io login on this host (the package is" >&2
      echo "       public): run 'docker logout ghcr.io' and re-run. It can also mean the tag" >&2
      echo "       doesn't exist - check https://github.com/Ravnur-Inc/oryx-restream/pkgs/container/oryx-restream" >&2
    fi
    if [ "$TAG" != "latest" ]; then
      echo "       Not falling back to a local build: it would not be version $TAG." >&2
      echo "       Fix the pull, or deploy from source on purpose with BUILD=1." >&2
      rm -f "$pull_log"
      exit 1
    fi
    echo "WARNING: falling back to a LOCAL BUILD from source - this is not a published image." >&2
    build_image
    RUN_IMAGE="$LOCAL_IMAGE"
  fi
  rm -f "$pull_log"
fi

# 3. (Re)create the container.
mkdir -p "$DATA_DIR"
$DOCKER rm -f "$NAME" >/dev/null 2>&1 || true
echo "==> Starting container: $NAME"
# Microsoft Entra ID sign-in (optional). Set both env vars before running to
# enable it. There is no password login, so at least one SSO provider (Entra or
# Google) must be configured or the mgmt UI cannot be signed into. ENTRA_CLIENT_ID
# is the Azure app registration (client) ID; BOOTSTRAP_EMAIL is the email
# auto-provisioned as owner on its first SSO sign-in, any provider (so the first
# login works). The legacy ENTRA_BOOTSTRAP_EMAIL still works as a fallback.
# Google sign-in (optional). Set GOOGLE_CLIENT_ID + GOOGLE_CLIENT_SECRET (a
# Google Cloud "Web application" OAuth client) to show the Google button; unset
# hides it. The button appears only when GOOGLE_CLIENT_ID is configured.
sso_args=()
for v in ENTRA_CLIENT_ID ENTRA_BOOTSTRAP_EMAIL BOOTSTRAP_EMAIL GOOGLE_CLIENT_ID GOOGLE_CLIENT_SECRET; do
  if [ -n "${!v:-}" ]; then sso_args+=( -e "${v}=${!v}" ); fi
done
if [ -n "${ENTRA_CLIENT_ID:-}" ]; then echo "    Microsoft Entra sign-in: ENABLED"; fi
if [ -n "${GOOGLE_CLIENT_ID:-}" ]; then echo "    Google sign-in: ENABLED"; fi

# The mgmt UI has no password login - Entra and Google are the only ways in. A
# container started with neither configured comes up healthy and serves a sign-in
# page whose buttons cannot succeed, so refuse rather than deploy a locked-out UI.
if [ -z "${ENTRA_CLIENT_ID:-}" ] && [ -z "${GOOGLE_CLIENT_ID:-}" ]; then
  echo "ERROR: no SSO provider configured - the mgmt UI would be unreachable." >&2
  echo "       Set ENTRA_CLIENT_ID (and BOOTSTRAP_EMAIL for the first owner) in" >&2
  echo "       $ENV_FILE, then re-run. For example:" >&2
  echo "         ENTRA_CLIENT_ID=179489ef-ded5-451e-9a4d-a6a8e47d8217" >&2
  echo "         BOOTSTRAP_EMAIL=you@example.com" >&2
  echo "       Ingest-only deploy with no mgmt UI: ALLOW_NO_SSO=1" >&2
  [ "${ALLOW_NO_SSO:-0}" = "1" ] || exit 1
  echo "       ALLOW_NO_SSO=1 set - continuing without a usable mgmt login." >&2
fi

# Optional SRT encryption (AES). Set SRT_PASSPHRASE (10-79 chars) to enable it;
# every SRT publisher must then use this passphrase. SRT_PBKEYLEN selects the AES
# strength (16=AES-128 default, 24, 32). Mapped to the env names SRS reads. Unset
# leaves SRT unencrypted (stream-key auth only).
srt_enc_args=()
if [ -n "${SRT_PASSPHRASE:-}" ]; then
  srt_enc_args+=( -e "SRS_SRT_SERVER_PASSPHRASE=${SRT_PASSPHRASE}" -e "SRS_SRT_SERVER_PBKEYLEN=${SRT_PBKEYLEN:-16}" )
  echo "    SRT encryption: ENABLED (AES, pbkeylen=${SRT_PBKEYLEN:-16})"
fi

# Optional email for user invites. Set SMTP_HOST + SMTP_FROM (and usually
# SMTP_PORT/USER/PASS) to email invites; MGMT_BASE_URL is the public mgmt URL put
# in the email's sign-in link. Unset = invites still work, but the UI shows a
# copyable link to send manually instead of emailing it.
smtp_args=()
for v in SMTP_HOST SMTP_PORT SMTP_USER SMTP_PASS SMTP_FROM MGMT_BASE_URL; do
  if [ -n "${!v:-}" ]; then smtp_args+=( -e "${v}=${!v}" ); fi
done
if [ -n "${SMTP_HOST:-}" ]; then echo "    Invite email (SMTP): ENABLED via ${SMTP_HOST}"; fi

# Mgmt UI HTTPS is published on host port 443 (-> container 2443) so it is
# reachable at https://<host>/mgmt with no port in the URL. This also makes the
# MSAL redirect origin match an app-registration redirect of https://<host>
# (no port). Port 80 is intentionally left unmapped for certbot HTTP-01 renewals.
$DOCKER run -d --name "$NAME" --restart always \
  --log-opt max-size=10m --log-opt max-file=3 \
  -p 2022:2022 -p 443:2443 -p 1935:1935 \
  -p 8000:8000/udp -p 10080:10080/udp \
  "${sso_args[@]}" \
  "${srt_enc_args[@]}" \
  "${smtp_args[@]}" \
  -v "$DATA_DIR:/data" \
  "$RUN_IMAGE"

# 4. Reclaim disk: drop images and build cache no longer used by any container.
# Repeated upgrades otherwise pile up old/dangling images + build cache (easily
# many GB). The running container's image is referenced, so it's kept.
echo "==> Pruning unused Docker images and build cache"
$DOCKER image prune -a -f >/dev/null 2>&1 || true
$DOCKER builder prune -f >/dev/null 2>&1 || true

# 5. Summary + next steps.
ip="$(curl -fsS --max-time 4 ifconfig.me 2>/dev/null || echo '<vm-public-ip>')"
if [ "$RUN_IMAGE" = "$LOCAL_IMAGE" ]; then
  image_desc="local build of $(git rev-parse --short HEAD 2>/dev/null || echo 'unknown source')"
else
  image_desc="version $($DOCKER image inspect "$RUN_IMAGE" \
    --format '{{index .Config.Labels "org.opencontainers.image.version"}}' 2>/dev/null || echo '?')"
fi
echo
echo "================================================================"
$DOCKER ps --filter "name=$NAME"
echo "----------------------------------------------------------------"
echo "Mgmt UI:  https://${ip}/mgmt   (accept the self-signed cert)"
echo "Image:    ${RUN_IMAGE}  (${image_desc})"
echo "Logs:     ${DOCKER} logs -f ${NAME}"
echo "Data:     ${DATA_DIR}  (config/redis/password persist here)"
echo
echo "Open these INBOUND ports on the Azure NSG (see deploy/azure-vm/nsg-rules.sh):"
echo "  10080/udp  SRT ingest"
echo "  1935/tcp   RTMP ingest"
echo "  443/tcp    mgmt UI HTTPS (restrict to your IP)"
echo "  8000/udp   WebRTC preview (optional)"
echo "================================================================"
