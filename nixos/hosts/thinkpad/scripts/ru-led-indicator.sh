LED="/proc/acpi/ibm/led"
last_state=""

while [ -z "$SWAYSOCK" ]; do
  for s in /run/user/$(id -u)/sway-ipc.*.sock; do
    [ -S "$s" ] && export SWAYSOCK="$s" && break
  done
  [ -z "$SWAYSOCK" ] && sleep 1
done

set_led() {
  [ "$1" = "$last_state" ] && return
  printf "%s\n" "$1" > "$LED" 2>/dev/null && last_state="$1"
}

update_layout_led() {
  if swaymsg -t get_inputs 2>/dev/null | jq -e '[.[] | select(.type=="keyboard" and (.name | test("HDA Intel"; "i") | not)) | .xkb_active_layout_name] | any(test("Russian"; "i"))' >/dev/null 2>&1; then
    set_led "0 on"
  else
    set_led "0 off"
  fi
}

battery_loop() {
  while sleep 15; do
    low_bat=0
    for bat in /sys/class/power_supply/BAT*; do
      [ -d "$bat" ] || continue
      cap=100
      stat="Full"
      [ -r "$bat/capacity" ] && read -r cap < "$bat/capacity"
      [ -r "$bat/status" ] && read -r stat < "$bat/status"
      if [ "$stat" = "Discharging" ] && [ "$cap" -lt 15 ]; then
        low_bat=1
      fi
    done

    if [ "$low_bat" -eq 1 ]; then
      printf "0 blink\n" > "$LED" 2>/dev/null
      last_state="0 blink"
      sleep 1.5
      update_layout_led
    fi
  done
}

update_layout_led
battery_loop &

stdbuf -oL swaymsg -m -t subscribe '["input"]' | while IFS= read -r line; do
  case "$line" in
    *"xkb_layout"*) update_layout_led ;;
  esac
done
