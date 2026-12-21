#!/usr/bin/env bash
set -euo pipefail

LINES="${1:-15}"
OUT="docs/runtime-$(hostname)-dump.md"
mkdir -p "$(dirname "$OUT")"

sanitize() {
  sed -E \
    -e 's/(SSID:|Connected network[[:space:]]+|station[[:space:]]+wlan[0-9]+[[:space:]]+show).*/\1 <REDACTED>/g' \
    -e 's/([0-9a-fA-F]{2}:){5}[0-9a-fA-F]{2}/<MAC>/g'
}

section() {
  echo "## $1"
  echo "\`\`\`text"
  "${@:2}" 2>/dev/null | sanitize || echo "N/A"
  echo "\`\`\`"
  echo ""
}

{
  echo "# Runtime System Snapshot (\`$(hostname)\`)"
  echo ""
  echo "> Generated on demand via \`sys-snap\` (log depth: $LINES lines). Contains live hardware, compositor, network, and service telemetry."
  echo ""

  echo "## 1. Host, Kernel & NixOS Generation"
  echo "\`\`\`text"
  echo "Host:       $(hostname)"
  echo "Timestamp:  $(date -Iseconds)"
  echo "Kernel:     $(uname -r)"
  echo "Uptime:     $(uptime | sed -E "s/^.*up[[:space:]]+//; s/,[[:space:]]+[0-9]+ user.*//")"
  echo "Cmdline:    $(cat /proc/cmdline)"
  echo "Current:    $(readlink -f /run/current-system)"
  echo "Repo HEAD:  $(git rev-parse --short HEAD 2>/dev/null || echo N/A) ($(git branch --show-current 2>/dev/null || echo N/A))"
  echo "Repo dirty: $(git status -s 2>/dev/null | wc -l) uncommitted file(s)"
  echo "--- Recent Generations ---"
  ls -ld --time-style=long-iso /nix/var/nix/profiles/system-*-link 2>/dev/null | tail -n 3 | awk '{print $6, $7, $8, "->", $10}' || true
  echo "\`\`\`"
  echo ""

  echo "## 2. Power, Thermals, CPU & Fan"
  echo "\`\`\`text"
  echo "ACPI Profile: $(cat /sys/firmware/acpi/platform_profile 2>/dev/null || echo N/A)"
  echo "TLP Last Pwr: $(cat /run/tlp/last_pwr 2>/dev/null || echo N/A) (0=AC, 1=BAT)"
  for bat in /sys/class/power_supply/BAT*; do
    [ -d "$bat" ] || continue
    bname=$(basename "$bat")
    bst=$(cat "$bat/status" 2>/dev/null || echo "?")
    bcap=$(cat "$bat/capacity" 2>/dev/null || echo "?")
    bcyc=$(cat "$bat/cycle_count" 2>/dev/null || echo "?")
    bstart=$(cat "$bat/charge_control_start_threshold" 2>/dev/null || echo "?")
    bstop=$(cat "$bat/charge_control_end_threshold" 2>/dev/null || echo "?")
    bpwr=$(awk '{printf "%.2f W", $1/1e6}' "$bat/power_now" 2>/dev/null || echo "0.00 W")
    echo "$bname: $bst | $bcap% | $bpwr | cycles: $bcyc | thresholds: $bstart-$bstop%"
  done
  echo "--- ThinkPad Thermal & Fan ---"
  cat /proc/acpi/ibm/thermal /proc/acpi/ibm/fan 2>/dev/null || echo "N/A"
  echo "--- CPU Frequency & Governor ---"
  gov=$(cat /sys/devices/system/cpu/cpu0/cpufreq/scaling_governor 2>/dev/null || echo "N/A")
  epp=$(cat /sys/devices/system/cpu/cpu0/cpufreq/energy_performance_preference 2>/dev/null || echo "N/A")
  freqs=$(awk '{sum+=$1; n++; if(min==""||$1<min)min=$1; if($1>max)max=$1} END{if(n>0) printf "min=%.2fG avg=%.2fG max=%.2fG (%d threads)", min/1e6, (sum/n)/1e6, max/1e6, n}' /sys/devices/system/cpu/cpu[0-9]*/cpufreq/scaling_cur_freq 2>/dev/null || echo "N/A")
  echo "Governor: $gov | EPP: $epp | Freq: $freqs"
  echo "\`\`\`"
  echo ""

  echo "## 3. Memory, ZRAM, Disk & Top Processes"
  echo "\`\`\`text"
  free -h
  echo "--- ZRAM ---"
  zramctl 2>/dev/null || echo "N/A"
  echo "--- Disk ---"
  df -h / /boot 2>/dev/null
  echo "--- Top 8 RSS ---"
  ps -eo pid,pcpu,rss,comm --sort=-rss | head -n 9 | awk 'NR==1{printf "%-7s %6s %10s  %s\n", "PID", "%CPU", "RSS", "COMMAND"; next} {pid=$1; cpu=$2; rss=$3/1024; $1=$2=$3=""; sub(/^[[:space:]]+/, ""); printf "%-7s %5.1f%% %7.1f MiB  %s\n", pid, cpu, rss, $0}'
  echo "--- Top 8 CPU ---"
  ps -eo pid,pcpu,rss,comm --sort=-%cpu | head -n 9 | awk 'NR==1{printf "%-7s %6s %10s  %s\n", "PID", "%CPU", "RSS", "COMMAND"; next} {pid=$1; cpu=$2; rss=$3/1024; $1=$2=$3=""; sub(/^[[:space:]]+/, ""); printf "%-7s %5.1f%% %7.1f MiB  %s\n", pid, cpu, rss, $0}'
  echo "\`\`\`"
  echo ""

  echo "## 4. Wayland, Outputs, Input Devices & GPU"
  echo "\`\`\`text"
  echo "Desktop: ${XDG_CURRENT_DESKTOP:-unknown} | Wayland: ${WAYLAND_DISPLAY:-none}"
  echo "--- Outputs ---"
  if [ -n "${SWAYSOCK:-}" ]; then
    swaymsg -t get_outputs -r 2>/dev/null | jq -r '.[] | "\(.name): active=\(.active) \(.current_mode.width // 0)x\(.current_mode.height // 0)@\(((.current_mode.refresh // 0)/1000))Hz scale=\(.scale // 1)"' || true
  elif [ -n "${NIRI_SOCKET:-}" ]; then
    niri msg outputs 2>/dev/null || true
  fi
  echo "--- Keyboards & Input Paths ---"
  if [ -n "${SWAYSOCK:-}" ]; then
    swaymsg -t get_inputs -r 2>/dev/null | jq -r '.[] | select(.type=="keyboard") | "\(.identifier) | layout=\(.xkb_active_layout_name)"' || true
  fi
  ls -la /dev/input/by-path/*kbd* 2>/dev/null || true
  echo "--- Loaded Key Modules ---"
  lsmod | grep -E '^(thinkpad_acpi|amdgpu|i915|kvm_amd|kvm_intel|zram|snd_usb_audio) ' || true
  echo "\`\`\`"
  echo ""

  echo "## 5. Audio (PipeWire & LEDs)"
  echo "\`\`\`text"
  wpctl get-volume @DEFAULT_AUDIO_SINK@ 2>/dev/null | sed 's/^/Sink:   /' || true
  wpctl get-volume @DEFAULT_AUDIO_SOURCE@ 2>/dev/null | sed 's/^/Source: /' || true
  echo "LEDs: mute=$(cat /sys/class/leds/platform::mute/brightness 2>/dev/null || echo ?) micmute=$(cat /sys/class/leds/platform::micmute/brightness 2>/dev/null || echo ?) power=$(cat /proc/acpi/ibm/led 2>/dev/null | awk '/status:/{print $2}' || echo ?)"
  echo "MPD socket: $(systemctl --user is-active mpd.socket 2>/dev/null || true) | service: $(systemctl --user is-active mpd.service 2>/dev/null || true)"
  echo "\`\`\`"
  echo ""

  echo "## 6. Network, DNS & Listening Ports"
  echo "\`\`\`text"
  ip -br a | sanitize
  echo "--- Default Route ---"
  ip -4 route show default | sanitize
  echo "--- Resolved DNS ---"
  resolvectl status 2>/dev/null | grep -E '(Global|Link [0-9]+|Current Scopes|DNSOverTLS|DNSSEC|Current DNS Server|DNS Servers)' | sanitize || true
  echo "--- Listening Sockets ---"
  ss -tulnp 2>/dev/null | head -n 25
  echo "\`\`\`"
  echo ""

  echo "## 7. Systemd Units & Recent Errors"
  echo "\`\`\`text"
  echo "Failed system units: $(systemctl --failed --no-legend --plain | wc -l)"
  systemctl --failed --no-pager --no-legend || true
  echo "Failed user units:   $(systemctl --user --failed --no-legend --plain | wc -l)"
  systemctl --user --failed --no-pager --no-legend || true
  echo "--- Key Services ---"
  for u in kanata-keys thinkfan tlp systemd-resolved nftables; do
    printf "sys  %-20s %s\n" "$u" "$(systemctl is-active "$u" 2>/dev/null || true)"
  done
  for u in thinkpad-daemon llama-server swaync udiskie; do
    printf "user %-20s %s\n" "$u" "$(systemctl --user is-active "$u" 2>/dev/null || true)"
  done
  echo "--- Kernel Errors (last $LINES) ---"
  journalctl -k -b -p err..emerg -n "$LINES" --no-pager --output=short-iso 2>/dev/null | sanitize || true
  echo "--- System Errors (last $LINES) ---"
  journalctl -b -p err..emerg -n 100 --no-pager --output=short-iso 2>/dev/null | grep -v "Ignoring duplicate name" | tail -n "$LINES" | sanitize || true
  echo "--- User Session Errors (last $LINES) ---"
  journalctl --user -b -p err..emerg -n 100 --no-pager --output=short-iso 2>/dev/null | grep -v "Ignoring duplicate name" | tail -n "$LINES" | sanitize || true
  echo "\`\`\`"
  echo ""

  echo "## 8. Local AI Stack & Tool Versions"
  echo "\`\`\`text"
  echo "Active env: $(cat ~/.config/llama-models.env 2>/dev/null || echo "default (host config)")"
  echo "Models dir:"
  ls -lh ~/.local/share/llama-models/*.gguf 2>/dev/null | awk '{print "  ", $5, $9}' || echo "   none"
  echo "llama-server health: $(curl -sf http://127.0.0.1:8080/health 2>/dev/null || echo offline)"
  echo "Versions: $(nix --version 2>/dev/null | head -n 1) | $(sway --version 2>/dev/null) | $(nvim --version 2>/dev/null | head -n 1)"
  echo "\`\`\`"
} > "$OUT"

if command -v gitleaks >/dev/null 2>&1; then
  gitleaks detect --source "$OUT" --no-git --no-banner --redact
fi

echo "Saved $OUT ($(du -h "$OUT" | cut -f1))"
