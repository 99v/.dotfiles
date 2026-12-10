f="/sys/class/powercap/intel-rapl:1/energy_uj"
t="/tmp/psys_last_$USER"
cur=$(sudo /run/current-system/sw/bin/cat "$f" 2>/dev/null)
now=$(date +%s%N)
if [ -f "$t" ] && [ -n "$cur" ]; then
  read prev ptime < "$t"
  echo "$cur $now" > "$t"
  awk -v c="$cur" -v p="$prev" -v n="$now" -v pt="$ptime" 'BEGIN {
    dt = (n - pt) / 1e6
    if (dt > 0 && c >= p) printf "Потребление: %.2f W\n", ((c - p) / 1e6) / dt
    else print "Калибровка..."
  }'
else
  echo "$cur $now" > "$t"
  echo "Калибровка..."
fi
