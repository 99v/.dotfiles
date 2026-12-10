import glob
import os
import signal
import threading
import time
import i3ipc

LED_PATH = "/proc/acpi/ibm/led"
last_state = None
lock = threading.Lock()

def find_sway_socket() -> str:
    uid = os.getuid()
    while True:
        socks = sorted(glob.glob(f"/run/user/{uid}/sway-ipc.*.sock"), key=os.path.getmtime, reverse=True)
        for s in socks:
            if os.path.exists(s):
                return s
        time.sleep(1)

def set_led(state: str, force: bool = False) -> None:
    global last_state
    with lock:
        if not force and state == last_state:
            return
        try:
            with open(LED_PATH, "w") as f:
                f.write(state + "\n")
            last_state = state
        except OSError:
            pass

def sync_layout(i3: i3ipc.Connection, force: bool = False) -> None:
    try:
        inputs = i3.get_inputs()
    except Exception:
        return
    is_ru = any(
        inp.ipc_data.get("type") == "keyboard"
        and "hda intel" not in inp.ipc_data.get("name", "").lower()
        and "russian" in inp.ipc_data.get("xkb_active_layout_name", "").lower()
        for inp in inputs
    )
    set_led("0 on" if is_ru else "0 off", force=force)

def battery_loop(i3: i3ipc.Connection) -> None:
    while True:
        time.sleep(15)
        low_bat = False
        for bat in glob.glob("/sys/class/power_supply/BAT*"):
            try:
                with open(os.path.join(bat, "capacity")) as f:
                    cap = int(f.read().strip())
                with open(os.path.join(bat, "status")) as f:
                    stat = f.read().strip()
                if stat == "Discharging" and cap < 15:
                    low_bat = True
            except OSError:
                continue

        if low_bat:
            set_led("0 blink", force=True)
            time.sleep(1.5)
            sync_layout(i3, force=True)

def main() -> None:
    while True:
        try:
            sock = find_sway_socket()
            i3 = i3ipc.Connection(socket_path=sock)
            break
        except Exception:
            time.sleep(1)

    signal.signal(signal.SIGUSR1, lambda *_: sync_layout(i3, force=True))
    sync_layout(i3, force=True)

    threading.Thread(target=battery_loop, args=(i3,), daemon=True).start()

    def on_input(conn: i3ipc.Connection, event: i3ipc.InputEvent) -> None:
        if event.change == "xkb_layout":
            sync_layout(conn, force=False)

    i3.on(i3ipc.Event.INPUT, on_input)
    i3.main()

if __name__ == "__main__":
    main()
