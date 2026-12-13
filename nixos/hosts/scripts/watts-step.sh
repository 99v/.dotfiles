if [ -r /sys/class/powercap/intel-rapl:1/energy_uj ] || [ -e /sys/class/powercap/intel-rapl:1/energy_uj ]; then
  f="/sys/class/powercap/intel-rapl:1/energy_uj"
  lbl="Psys"
else
  f="/sys/class/powercap/intel-rapl:0/energy_uj"
  lbl="Pkg"
fi

t="/tmp/psys_last_$USER"
cur=$(sudo /run/current-system/sw/bin/cat "$f" 2>/dev/null)
now=$(date +%s%N)

bat_str=""
if [ -r /sys/class/power_supply/BAT0/power_now ]; then
  pnow=$(cat /sys/class/power_supply/BAT0/power_now 2>/dev/null)
  bst=$(cat /sys/class/power_supply/BAT0/status 2>/dev/null)
  if [ -n "$pnow" ] && [ "$pnow" -gt 0 ] 2>/dev/null; then
    bat_str=$(awk -v p="$pnow" -v s="$bst" 'BEGIN { printf " | BAT0 (%s): %.2f W", s, p / 1e6 }')
  fi
fi

if [ -f "$t" ] && [ -n "$cur" ]; then
  read prev ptime < "$t"
  echo "$cur $now" > "$t"
  awk -v c="$cur" -v p="$prev" -v n="$now" -v pt="$ptime" -v l="$lbl" -v b="$bat_str" 'BEGIN {
    dt = (n - pt) / 1e9
    if (dt > 0 && c >= p) printf "Потребление (%s): %.2f W%s\n", l, ((c - p) / 1e6) / dt, b
    else print "Калибровка..."
  }'
else
  echo "$cur $now" > "$t"
  echo "Калибровка..."
fi
