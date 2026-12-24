# User Configs Dump (`config/`)

> Auto-generated on commit. Contains tracked dotfiles from `config/`.

## Config Tree
```text
config/aichat/config.yaml
config/autostart/blueman.desktop
config/autostart/remmina-applet.desktop
config/btop/btop.conf
config/clipse/config.json
config/clipse/custom_theme.json
config/flameshot/flameshot.ini
config/foot/foot.ini
config/gtk-3.0/gtk.css
config/gtk-3.0/settings.ini
config/gtk-4.0/settings.ini
config/hosts/fat/sway/outputs
config/hosts/thin/sway/outputs
config/imv/config
config/kitty/kitty.conf
config/lazygit/config.yml
config/mimeapps.list
config/mpv/input.conf
config/mpv/mpv.conf
config/mpv/script-opts/torque-progressbar/main.conf
config/mpv/scripts/osd_clock.lua
config/niri/config.kdl
config/rofi/config.rasi
config/rofi/tokyo-night.rasi
config/sway/config
config/swaync/config.json
config/swaync/style.css
config/waybar/config
config/waybar/nix-snowflake.svg
config/waybar/style.css
config/yazi/keymap.toml
config/yazi/theme.toml
config/yazi/yazi.toml
```

## `config/aichat/config.yaml`
```yaml
model: local:default
temperature: 0.4
save: true
save_session: true
highlight: true
wrap: no
keybindings: emacs
prelude: /no_think Отвечай кратко, по делу и на русском языке, если не указано иное.

clients:
  - type: openai-compatible
    name: local
    api_base: http://127.0.0.1:8080/v1
    api_key: sk-local
    models:
      - name: default
        max_input_tokens: 8192

```

## `config/autostart/blueman.desktop`
```desktop
[Desktop Entry]
Hidden=true

```

## `config/autostart/remmina-applet.desktop`
```desktop
[Desktop Entry]
Hidden=true

```

## `config/btop/btop.conf`
```conf
#? Config file for btop v.1.4.6

#* Name of a btop++/bpytop/bashtop formatted ".theme" file, "Default" and "TTY" for builtin themes.
#* Themes should be placed in "../share/btop/themes" relative to binary or "$HOME/.config/btop/themes"
color_theme = "Default"

#* If the theme set background should be shown, set to False if you want terminal background transparency.
theme_background = false

#* Sets if 24-bit truecolor should be used, will convert 24-bit colors to 256 color (6x6x6 color cube) if false.
truecolor = true

#* Set to true to force tty mode regardless if a real tty has been detected or not.
#* Will force 16-color mode and TTY theme, set all graph symbols to "tty" and swap out other non tty friendly symbols.
force_tty = false

#* Define presets for the layout of the boxes. Preset 0 is always all boxes shown with default settings. Max 9 presets.
#* Format: "box_name:P:G,box_name:P:G" P=(0 or 1) for alternate positions, G=graph symbol to use for box.
#* Use whitespace " " as separator between different presets.
#* Example: "cpu:0:default,mem:0:tty,proc:1:default cpu:0:braille,proc:0:tty"
presets = "cpu:1:default,proc:0:default cpu:0:default,mem:0:default,net:0:default cpu:0:block,net:0:tty"

#* Set to True to enable "h,j,k,l,g,G" keys for directional control in lists.
#* Conflicting keys for h:"help" and k:"kill" is accessible while holding shift.
vim_keys = false

#* Rounded corners on boxes, is ignored if TTY mode is ON.
rounded_corners = false

#* Use terminal synchronized output sequences to reduce flickering on supported terminals.
terminal_sync = true

#* Default symbols to use for graph creation, "braille", "block" or "tty".
#* "braille" offers the highest resolution but might not be included in all fonts.
#* "block" has half the resolution of braille but uses more common characters.
#* "tty" uses only 3 different symbols but will work with most fonts and should work in a real TTY.
#* Note that "tty" only has half the horizontal resolution of the other two, so will show a shorter historical view.
graph_symbol = "braille"

# Graph symbol to use for graphs in cpu box, "default", "braille", "block" or "tty".
graph_symbol_cpu = "default"

# Graph symbol to use for graphs in gpu box, "default", "braille", "block" or "tty".
graph_symbol_gpu = "default"

# Graph symbol to use for graphs in cpu box, "default", "braille", "block" or "tty".
graph_symbol_mem = "default"

# Graph symbol to use for graphs in cpu box, "default", "braille", "block" or "tty".
graph_symbol_net = "default"

# Graph symbol to use for graphs in cpu box, "default", "braille", "block" or "tty".
graph_symbol_proc = "default"

#* Manually set which boxes to show. Available values are "cpu mem net proc" and "gpu0" through "gpu5", separate values with whitespace.
shown_boxes = "cpu proc"

#* Update time in milliseconds, recommended 2000 ms or above for better sample times for graphs.
update_ms = 500

#* Processes sorting, "pid" "program" "arguments" "threads" "user" "memory" "cpu lazy" "cpu direct",
#* "cpu lazy" sorts top process over time (easier to follow), "cpu direct" updates top process directly.
proc_sorting = "cpu direct"

#* Reverse sorting order, True or False.
proc_reversed = false

#* Show processes as a tree.
proc_tree = true

#* Use the cpu graph colors in the process list.
proc_colors = true

#* Use a darkening gradient in the process list.
proc_gradient = false

#* If process cpu usage should be of the core it's running on or usage of the total available cpu power.
proc_per_core = true

#* Show process memory as bytes instead of percent.
proc_mem_bytes = true

#* Show cpu graph for each process.
proc_cpu_graphs = true

#* Use /proc/[pid]/smaps for memory information in the process info box (very slow but more accurate)
proc_info_smaps = false

#* Show proc box on left side of screen instead of right.
proc_left = true

#* (Linux) Filter processes tied to the Linux kernel(similar behavior to htop).
proc_filter_kernel = false

#* In tree-view, always accumulate child process resources in the parent process.
proc_aggregate = false

#* Should cpu and memory usage display be preserved for dead processes when paused.
keep_dead_proc_usage = true

#* Sets the CPU stat shown in upper half of the CPU graph, "total" is always available.
#* Select from a list of detected attributes from the options menu.
cpu_graph_upper = "Auto"

#* Sets the CPU stat shown in lower half of the CPU graph, "total" is always available.
#* Select from a list of detected attributes from the options menu.
cpu_graph_lower = "Auto"

#* If gpu info should be shown in the cpu box. Available values = "Auto", "On" and "Off".
show_gpu_info = "Auto"

#* Toggles if the lower CPU graph should be inverted.
cpu_invert_lower = true

#* Set to True to completely disable the lower CPU graph.
cpu_single_graph = false

#* Show cpu box at bottom of screen instead of top.
cpu_bottom = false

#* Shows the system uptime in the CPU box.
show_uptime = true

#* Shows the CPU package current power consumption in watts. Requires running `make setcap` or `make setuid` or running with sudo.
show_cpu_watts = true

#* Show cpu temperature.
check_temp = true

#* Which sensor to use for cpu temperature, use options menu to select from list of available sensors.
cpu_sensor = "Auto"

#* Show temperatures for cpu cores also if check_temp is True and sensors has been found.
show_coretemp = true

#* Set a custom mapping between core and coretemp, can be needed on certain cpus to get correct temperature for correct core.
#* Use lm-sensors or similar to see which cores are reporting temperatures on your machine.
#* Format "x:y" x=core with wrong temp, y=core with correct temp, use space as separator between multiple entries.
#* Example: "4:0 5:1 6:3"
cpu_core_map = ""

#* Which temperature scale to use, available values: "celsius", "fahrenheit", "kelvin" and "rankine".
temp_scale = "celsius"

#* Use base 10 for bits/bytes sizes, KB = 1000 instead of KiB = 1024.
base_10_sizes = false

#* Show CPU frequency.
show_cpu_freq = true

#* How to calculate CPU frequency, available values: "first", "range", "lowest", "highest" and "average".
freq_mode = "first"

#* Draw a clock at top of screen, formatting according to strftime, empty string to disable.
#* Special formatting: /host = hostname | /user = username | /uptime = system uptime
clock_format = "%X"

#* Update main ui in background when menus are showing, set this to false if the menus is flickering too much for comfort.
background_update = true

#* Custom cpu model name, empty string to disable.
custom_cpu_name = ""

#* Optional filter for shown disks, should be full path of a mountpoint, separate multiple values with whitespace " ".
#* Only disks matching the filter will be shown. Prepend exclude= to only show disks not matching the filter. Examples: disk_filter="/boot /home/user", disks_filter="exclude=/boot /home/user"
disks_filter = ""

#* Show graphs instead of meters for memory values.
mem_graphs = true

#* Show mem box below net box instead of above.
mem_below_net = false

#* Count ZFS ARC in cached and available memory.
zfs_arc_cached = true

#* If swap memory should be shown in memory box.
show_swap = true

#* Show swap as a disk, ignores show_swap value above, inserts itself after first disk.
swap_disk = true

#* If mem box should be split to also show disks info.
show_disks = true

#* Filter out non physical disks. Set this to False to include network disks, RAM disks and similar.
only_physical = true

#* Read disks list from /etc/fstab. This also disables only_physical.
use_fstab = true

#* Setting this to True will hide all datasets, and only show ZFS pools. (IO stats will be calculated per-pool)
zfs_hide_datasets = false

#* Set to true to show available disk space for privileged users.
disk_free_priv = false

#* Toggles if io activity % (disk busy time) should be shown in regular disk usage view.
show_io_stat = true

#* Toggles io mode for disks, showing big graphs for disk read/write speeds.
io_mode = false

#* Set to True to show combined read/write io graphs in io mode.
io_graph_combined = false

#* Set the top speed for the io graphs in MiB/s (100 by default), use format "mountpoint:speed" separate disks with whitespace " ".
#* Example: "/mnt/media:100 /:20 /boot:1".
io_graph_speeds = ""

#* Set fixed values for network graphs in Mebibits. Is only used if net_auto is also set to False.
net_download = 100

net_upload = 100

#* Use network graphs auto rescaling mode, ignores any values set above and rescales down to 10 Kibibytes at the lowest.
net_auto = true

#* Sync the auto scaling for download and upload to whichever currently has the highest scale.
net_sync = true

#* Starts with the Network Interface specified here.
net_iface = ""

#* "True" shows bitrates in base 10 (Kbps, Mbps). "False" shows bitrates in binary sizes (Kibps, Mibps, etc.). "Auto" uses base_10_sizes.
base_10_bitrate = "Auto"

#* Show battery stats in top right if battery is present.
show_battery = true

#* Which battery to use if multiple are present. "Auto" for auto detection.
selected_battery = "Auto"

#* Show power stats of battery next to charge indicator.
show_battery_watts = true

#* Set loglevel for "~/.local/state/btop.log" levels are: "ERROR" "WARNING" "INFO" "DEBUG".
#* The level set includes all lower levels, i.e. "DEBUG" will show all logging info.
log_level = "WARNING"

#* Automatically save current settings to config file on exit.
save_config_on_exit = false

#* Measure PCIe throughput on NVIDIA cards, may impact performance on certain cards.
nvml_measure_pcie_speeds = true

#* Measure PCIe throughput on AMD cards, may impact performance on certain cards.
rsmi_measure_pcie_speeds = true

#* Horizontally mirror the GPU graph.
gpu_mirror_graph = true

#* Set which GPU vendors to show. Available values are "nvidia amd intel"
shown_gpus = "nvidia amd intel"

#* Custom gpu0 model name, empty string to disable.
custom_gpu_name0 = ""

#* Custom gpu1 model name, empty string to disable.
custom_gpu_name1 = ""

#* Custom gpu2 model name, empty string to disable.
custom_gpu_name2 = ""

#* Custom gpu3 model name, empty string to disable.
custom_gpu_name3 = ""

#* Custom gpu4 model name, empty string to disable.
custom_gpu_name4 = ""

#* Custom gpu5 model name, empty string to disable.
custom_gpu_name5 = ""

```

## `config/clipse/config.json`
```json
{
    "allowDuplicates": false,
    "historyFile": "clipboard_history.json",
    "maxHistory": 999,
    "logFile": "clipse.log",
    "themeFile": "custom_theme.json",
    "tempDir": "tmp_files",
    "keyBindings": {
        "choose": "enter",
        "selectSingle": "s",
        "clearSelected": "S",
        "up": "up,k",
        "down": "down,j",
        "home": "home",
        "end": "end",
        "filter": "/,.",
        "more": "?",
        "nextPage": "right",
        "prevPage": "left",
        "preview": "space",
        "quit": "esc",
        "remove": "x,backspace",
        "selectDown": "shift+down",
        "selectUp": "shift+up",
        "togglePin": "p",
        "togglePinned": "tab",
        "yankFilter": "ctrl+s"
    },
        "imageDisplay": {
        "type": "kitty",
        "scaleX": 14,
        "scaleY": 14,
        "heightCut": 9
    }
}

```

## `config/clipse/custom_theme.json`
```json
{
    "useCustomTheme": false,
    "TitleFore": "#ffffff",
    "TitleBack": "#6F4CBC",
    "TitleInfo": "#3498db",
    "NormalTitle": "#ffffff",
    "DimmedTitle": "#808080",
    "SelectedTitle": "#FF69B4",
    "NormalDesc": "#808080",
    "DimmedDesc": "#808080",
    "SelectedDesc": "#FF69B4",
    "StatusMsg": "#2ecc71",
    "PinIndicatorColor": "#FFD700",
    "SelectedBorder": "#3498db",
    "SelectedDescBorder": "#3498db",
    "FilteredMatch": "#ffffff",
    "FilterPrompt": "#2ecc71",
    "FilterInfo": "#3498db",
    "FilterText": "#ffffff",
    "FilterCursor": "#FFD700",
    "HelpKey": "#999999",
    "HelpDesc": "#808080",
    "PageActiveDot": "#3498db",
    "PageInactiveDot": "#808080",
    "DividerDot": "#3498db",
    "PreviewedText": "#ffffff",
    "PreviewBorder": "#3498db"
}
```

## `config/flameshot/flameshot.ini`
```ini
[General]
contrastOpacity=188
disabledTrayIcon=true
drawColor=#ff0000
drawFontSize=5
drawMarkerSize=8
drawRectangleSize=5
drawThickness=33
jpegQuality=100
reverseArrow=true
saveAsFileExtension=png
savePath=/home/user/Pictures/Screenshots
savePathFixed=false
showAbortNotification=false
showDesktopNotification=false
showMagnifier=true
showStartupLaunchMessage=false
squareMagnifier=true

```

## `config/foot/foot.ini`
```ini
[main]
pad=0x0 center
font=Intel One Mono Light:size=14
font-size-adjustment=1px
line-height=18
letter-spacing=0.36
resize-by-cells=yes

[cursor]
style=block
blink=yes

[colors-dark]
alpha=1
foreground=f2f4f8
background=121212
selection-foreground=111111
selection-background=dcdccc
urls=8fb28f

regular0=393939
regular1=ff7e66
regular2=42be65
regular3=ffe162
regular4=78a9ff
regular5=be95ff
regular6=33b1ff
regular7=dde1e6

bright0=393939
bright1=ff7e66
bright2=42be65
bright3=ffe162
bright4=78a9ff
bright5=be95ff
bright6=33b1ff
bright7=dde1e6

[key-bindings]
font-increase=Shift+Right
font-decrease=Shift+Left
font-reset=Shift+Return
search-start=Control+Shift+r
scrollback-up-page=Shift+Page_Up
scrollback-down-page=Shift+Page_Down
scrollback-up-line=Shift+Up
scrollback-down-line=Shift+Down
show-urls-launch=Alt+o

[search-bindings]
find-prev=Shift+Tab
find-next=Tab

[scrollback]
lines=9999

[bell]
urgent=yes
notify=no
command=pw-play /home/user/Audio/bell.wav

```

## `config/gtk-3.0/gtk.css`
```css
@define-color theme_selected_bg_color #3b4261;
@define-color theme_selected_fg_color #ffffff;

treeview.view:selected,
treeview.view:selected:focus,
iconview.view:selected,
iconview.view:selected:focus,
list row:selected,
list row:selected:focus,
window.thunar scrolledwindow widget.view:selected,
window.thunar scrolledwindow widget.view:selected:focus {
    background-image: none;
    background-color: #3b4261;
    color: #ffffff;
    font-weight: bold;
    border-radius: 0px;
    box-shadow: inset 0 0 0 1.5px #7aa2f7;
}

```

## `config/gtk-3.0/settings.ini`
```ini
[Settings]
gtk-theme-name=Tokyonight-Dark
gtk-icon-theme-name=Papirus-Dark
gtk-font-name=Adwaita Sans 11
gtk-cursor-theme-name=Bibata-Modern-Classic
gtk-cursor-theme-size=24
gtk-toolbar-style=GTK_TOOLBAR_ICONS
gtk-toolbar-icon-size=GTK_ICON_SIZE_LARGE_TOOLBAR
gtk-button-images=0
gtk-menu-images=0
gtk-enable-event-sounds=1
gtk-enable-input-feedback-sounds=0
gtk-xft-antialias=1
gtk-xft-hinting=1
gtk-xft-hintstyle=hintslight
gtk-xft-rgba=rgb
gtk-application-prefer-dark-theme=1

```

## `config/gtk-4.0/settings.ini`
```ini
[Settings]
gtk-theme-name=Tokyonight-Dark
gtk-icon-theme-name=Papirus-Dark
gtk-font-name=Adwaita Sans 11
gtk-cursor-theme-name=Bibata-Modern-Classic
gtk-cursor-theme-size=24
gtk-application-prefer-dark-theme=1

```

## `config/hosts/fat/sway/outputs`
```text
output "eDP-1" {
    pos 0 0
    transform normal
    scale 1.0
    scale_filter nearest
    adaptive_sync on
    dpms on
}

```

## `config/hosts/thin/sway/outputs`
```text
output "eDP-1" {
    pos 0 0
    transform normal
    scale 1.0
    scale_filter nearest
    adaptive_sync on
    dpms on
}

```

## `config/imv/config`
```text
[options]
# Черный фон
background = 000000
# Запуск во весь экран (как f в nsxiv)
fullscreen = false
# Показывать ли имя файла в статусбаре
overlay = true
# Шрифт как в терминале
overlay_font = "monospace:12"

[binds]
# Привычные клавиши из sxiv/nsxiv
q = quit
f = fullscreen
h = prev
l = next
k = zoom actual
j = zoom fit

```

## `config/kitty/kitty.conf`
```conf
### Wayland & Latency
linux_display_server wayland
wayland_fractional_scaling yes
wayland_enable_ime no
sync_to_monitor yes
input_delay 1
repaint_delay 8
resize_debounce_time 0.0

### Window & Layout
placement_strategy center
window_padding_width 0
hide_window_decorations yes
confirm_os_window_close 0
focus_follows_mouse no
inactive_text_alpha 0.6
background_opacity 1.0
dynamic_background_opacity no

### Fonts
font_family      Intel One Mono Light
bold_font        auto
italic_font      auto
bold_italic_font auto
font_size        15.0
modify_font cell_height 0px
modify_font baseline 0px
modify_font cell_width 100%
disable_ligatures always
narrow_symbols U+E0A0-U+E0A3,U+E0C0-U+E0C8,U+FA52 1
box_drawing_scale 0.001, 1, 1.5, 2

### Cursor & Trail
cursor none
cursor_shape block
cursor_blink_interval 0.35
cursor_trail 10
cursor_trail_start_threshold 0
cursor_trail_decay 0.1 0.4
cursor_trail_color none

### Colors (Oxocarbon Dark)
foreground           #f2f4f8
background           #000001
selection_foreground #111111
selection_background #dcdccc
url_color            #8fb28f

color0  #393939
color1  #ff7e66
color2  #42be65
color3  #ffe162
color4  #78a9ff
color5  #be95ff
color6  #33b1ff
color7  #dde1e6

color8  #393939
color9  #ff7e66
color10 #42be65
color11 #ffe162
color12 #78a9ff
color13 #be95ff
color14 #33b1ff
color15 #dde1e6

### Scrollback, Clipboard & Bell
scrollback_lines 9999
scrollback_pager_history_size 32
scroll_on_output no
touch_scroll_multiplier 2.0
strip_trailing_spaces smart
copy_on_select no
clipboard_control write-clipboard write-primary no-append
paste_actions quote-urls-at-prompt,replace-dangerous-control-codes
mouse_hide_wait -1.0
enable_audio_bell no
command_on_bell none

### URLs & Media
url_style straight
open_url_with default
url_prefixes file ftp ftps gemini git gopher http https irc ircs kitty mailto news sftp ssh
image_data_cache_max_size 64
max_text_with_markers_to_render 1000

### Keybindings
map shift+right     change_font_size all +1.0
map shift+left      change_font_size all -1.0
map shift+enter     change_font_size all 15.0
map ctrl+shift+r    show_scrollback
map shift+page_up   scroll_page_up
map shift+page_down scroll_page_down
map shift+up        scroll_line_up
map shift+down      scroll_line_down
map alt+o           kitten hints --type url --program default
map XF86Tools       discard_event

mouse_map shift+left press ungrabbed mouse_selection rectangle

```

## `config/lazygit/config.yml`
```yml
gui:
  nerdFontsVersion: "3"
  border: rounded
  theme:
    activeBorderColor:
      - "#a9b665"
      - bold
    inactiveBorderColor:
      - "#928374"
    optionsTextColor:
      - "#83a598"
    selectedLineBgColor:
      - "#32302f"
    cherryPickedCommitBgColor:
      - "#458588"
    cherryPickedCommitFgColor:
      - "#ebdbb2"
    unstagedChangesColor:
      - "#ea6962"
    defaultFgColor:
      - "#d4be98"
    searchingActiveBorderColor:
      - "#d8a657"

```

## `config/mimeapps.list`
```list
[Default Applications]
inode/directory=thunar.desktop
x-scheme-handler/tg=org.telegram.desktop.desktop
x-scheme-handler/tonsite=org.telegram.desktop.desktop
x-scheme-handler/discord=vesktop.desktop
text/html=firefox.desktop
x-scheme-handler/http=firefox.desktop
x-scheme-handler/https=firefox.desktop
x-scheme-handler/about=google-chrome.desktop
x-scheme-handler/unknown=google-chrome.desktop
x-scheme-handler/chrome=firefox.desktop
application/x-extension-htm=firefox.desktop
application/x-extension-html=firefox.desktop
application/x-extension-shtml=firefox.desktop
application/xhtml+xml=firefox.desktop
application/x-extension-xhtml=firefox.desktop
application/x-extension-xht=firefox.desktop
x-scheme-handler/mailto=google-chrome.desktop
x-scheme-handler/ton=org.telegram.desktop.desktop

[Added Associations]
inode/directory=thunar.desktop;
x-scheme-handler/tg=org.telegram.desktop.desktop;
x-scheme-handler/tonsite=org.telegram.desktop.desktop;
x-scheme-handler/http=firefox.desktop;
x-scheme-handler/https=firefox.desktop;
x-scheme-handler/chrome=firefox.desktop;
text/html=firefox.desktop;
application/x-extension-htm=firefox.desktop;
application/x-extension-html=firefox.desktop;
application/x-extension-shtml=firefox.desktop;
application/xhtml+xml=firefox.desktop;
application/x-extension-xhtml=firefox.desktop;
application/x-extension-xht=firefox.desktop;
x-scheme-handler/ton=org.telegram.desktop.desktop;

```

## `config/mpv/input.conf`
```conf

F cycle-values osd-level 0 1
X cycle_values video-rotate 90 180 270 0
x cycle_values video-rotate 0 270 180 90
| vf toggle hflip
R cycle-values play-dir - +
# mpv keybindings
#
# Location of user-defined bindings: ~/.config/mpv/input.conf
#
# Lines starting with # are comments. Use SHARP to assign the # key.
# Copy this file and uncomment and edit the bindings you want to change.
#
# List of commands and further details: DOCS/man/input.rst
# List of special keys: --input-keylist
# Keybindings testing mode: mpv --input-test --force-window --idle
#
# Use 'ignore' to unbind a key fully (e.g. 'ctrl+a ignore').
#
# Strings need to be quoted and escaped:
#   KEY show-text "This is a single backslash: \\ and a quote: \" !"
#
# You can use modifier-key combinations like Shift+Left or Ctrl+Alt+x with
# the modifiers Shift, Ctrl, Alt and Meta (may not work on the terminal).
#
# The default keybindings are hardcoded into the mpv binary.
# You can disable them completely with: --no-input-default-bindings

# Developer note:
# On compilation, this file is baked into the mpv binary, and all lines are
# uncommented (unless '#' is followed by a space) - thus this file defines the
# default key bindings.

# If this is enabled, treat all the following bindings as default.
#default-bindings start

#MBTN_LEFT     ignore              # don't do anything
#MBTN_LEFT_DBL cycle fullscreen    # toggle fullscreen on/off
#MBTN_RIGHT    cycle pause         # toggle pause on/off
#MBTN_BACK     playlist-prev
#MBTN_FORWARD  playlist-next

# Mouse wheels, touchpad or other input devices that have axes
# if the input devices supports precise scrolling it will also scale the
# numeric value accordingly
#WHEEL_UP      seek 10
#WHEEL_DOWN    seek -10
#WHEEL_LEFT    add volume -2
#WHEEL_RIGHT   add volume 2

## Seek units are in seconds, but note that these are limited by keyframes
k no-osd seek  1 exact
j  no-osd seek -4 exact
l    no-osd seek  10 exact
h  no-osd seek -10 exact
# Do smaller, always exact (non-keyframe-limited), seeks with shift.
# Don't show them on the OSD (no-osd).
RIGHT no-osd seek  1 exact
LEFT  no-osd seek -1 exact
UP    add volume 5
DOWN  add volume -5
Shift+RIGHT no-osd seek  60 exact
Shift+LEFT  no-osd seek -60 exact
Shift+UP    no-osd seek  30 exact
Shift+DOWN  no-osd seek -30 exact
# Skip to previous/next subtitle (subject to some restrictions; see manpage)
#Ctrl+LEFT   no-osd sub-seek -1
#Ctrl+RIGHT  no-osd sub-seek  1
# Adjust timing to previous/next subtitle
#Ctrl+Shift+LEFT sub-step -1
#Ctrl+Shift+RIGHT sub-step 1
# Move video rectangle
Alt+h  add video-pan-x  -0.01
Alt+l add video-pan-x 0.01
Alt+k    add video-pan-y  -0.01
Alt+j  add video-pan-y 0.01
Alt+LEFT  add video-pan-x  -0.01
Alt+RIGHT add video-pan-x 0.01
Alt+UP    add video-pan-y  -0.01
Alt+DOWN  add video-pan-y 0.01
# Zoom/unzoom video
Alt+=     add video-zoom   0.05
Alt+-     add video-zoom  -0.05
# Reset video zoom/pan settings
Alt+BS set video-zoom 0 ; set video-pan-x 0 ; set video-pan-y 0
PGUP add chapter 1                     # skip to next chapter
PGDWN add chapter -1                   # skip to previous chapter
Shift+PGUP seek 600
Shift+PGDWN seek -600
] add speed 0.05
[ add speed -0.05
#[ multiply speed 1/1.1                 # scale playback speed
#] multiply speed 1.1
{ multiply speed 0.5
} multiply speed 2.0
BS set speed 1.0                       # reset speed to normal
#Shift+BS revert-seek                   # undo previous (or marked) seek
#Shift+Ctrl+BS revert-seek mark         # mark position for revert-seek
q quit
Q quit-watch-later
#q {encode} quit 4
ESC set fullscreen no
#ESC {encode} quit 4
#p cycle pause                          # toggle pause/playback mode
. frame-step                           # advance one frame and pause
, frame-back-step                      # go back by one frame and pause
SPACE cycle pause
#> playlist-next                        # skip to next file
#ENTER playlist-next                    # skip to next file
#< playlist-prev                        # skip to previous file
O no-osd cycle-values osd-level 1 1   # cycle through OSD mode
o show-progress
#i script-binding stats/display-stats
i script-binding stats/display-stats-toggle
` script-binding console/enable
#z add sub-delay -0.1                   # subtract 100 ms delay from subs
#Z add sub-delay +0.1                   # add
#x add sub-delay +0.1                   # same as previous binding (discouraged)
#ctrl++ add audio-delay 0.100           # this changes audio/video sync
#ctrl+- add audio-delay -0.100
9 add volume -5
#/ add volume -2
0 add volume 5
#* add volume 2
#m cycle mute
#1 add contrast -1
#2 add contrast 1
#3 add brightness -1
#4 add brightness 1
#5 add gamma -1
#6 add gamma 1
#7 add saturation -1
#8 add saturation 1
Alt+0 set window-scale 1.0
Alt+1 add window-scale -0.01
Alt+2 add window-scale 0.01
# toggle deinterlacer (automatically inserts or removes required filter)
#d cycle deinterlace
#r add sub-pos -1                       # move subtitles up
#R add sub-pos +1                       #                down
T add sub-pos +1                       # same as previous binding (discouraged)
t add sub-pos -1                       # same as previous binding (discouraged)
v cycle sub-visibility
# stretch SSA/ASS subtitles with anamorphic videos to match historical
#V cycle sub-ass-vsfilter-aspect-compat
# switch between applying no style overrides to SSA/ASS subtitles, and
# overriding them almost completely with the normal subtitle style
#u cycle-values sub-ass-override "force" "no"
; cycle sub                            # cycle through subtitles
: cycle sub down                       # ...backwards
SHARP cycle audio                      # switch audio streams
#_ cycle video
#T cycle ontop                          # toggle video window ontop of other windows
#f cycle fullscreen                     # toggle fullscreen
#s screenshot                           # take a screenshot
#S screenshot video                     # ...without subtitles
#Ctrl+s screenshot window               # ...with subtitles and OSD, and scaled
#Alt+s screenshot each-frame            # automatically screenshot every frame
#w add panscan -0.1                     # zoom out with -panscan 0 -fs
#W add panscan +0.1                     #      in
#e add panscan +0.1                     # same as previous binding (discouraged)
# cycle video aspect ratios; "-1" is the container aspect
#A cycle-values video-aspect-override "16:9" "4:3" "2.35:1" "-1"
#POWER quit
#PLAY cycle pause
#PAUSE cycle pause
#PLAYPAUSE cycle pause
#PLAYONLY set pause no
#PAUSEONLY set pause yes
#STOP quit
#FORWARD seek 60
#REWIND seek -60
#NEXT playlist-next
#PREV playlist-prev
#VOLUME_UP add volume 2
#VOLUME_DOWN add volume -2
#MUTE cycle mute
#CLOSE_WIN quit
#CLOSE_WIN {encode} quit 4
#E cycle edition                        # next edition
' ab-loop                              # Set/clear A-B loop points
L cycle-values loop-file "inf" "no"    # toggle infinite looping
ctrl+c quit 4
#DEL script-binding osc/visibility      # cycle OSC display
#ctrl+h cycle-values hwdec "auto" "no"  # cycle hardware decoding
#F8 show_text ${playlist}               # show playlist
#F9 show_text ${track-list}             # show list of audio/sub streams

#
# Legacy bindings (may or may not be removed in the future)
#
#! add chapter -1                       # skip to previous chapter
#@ add chapter 1                        #         next

#
# Not assigned by default
# (not an exhaustive list of unbound commands)
#

g add sub-scale +0.1                  # increase subtitle font size
G add sub-scale -0.1                  # decrease subtitle font size
# ? cycle angle                         # switch DVD/Bluray angle
# ? cycle sub-forced-only               # toggle DVD forced subs
# ? cycle program                       # cycle transport stream programs
# ? stop                                # stop playback (quit or enter idle mode)

```

## `config/mpv/mpv.conf`
```conf
### Playback & Loop
save-position-on-quit=yes
loop-playlist=inf
loop-file=inf
ytdl-format="bestvideo[height<=1080]+bestaudio/best"

### Video & Hardware Acceleration (Wayland / VAAPI)
vo=gpu
gpu-context=wayland
hwdec=vaapi
video-sync=display-resample
interpolation=yes
tscale=oversample
ontop=yes
border=yes

### Audio
volume-max=200
af=scaletempo=stride=28:overlap=.9:search=25

### Subtitles
sub-auto=all

### OSD & Custom Progressbar (torque-progressbar / osd_clock.lua)
osc=no
osd-bar=no
osd-level=1
osd-font='Hack'
osd-font-size=40
osd-bold=no
osd-color='#CCFFFFFF'
osd-border-color='#DD322640'
osd-border-size=1
osd-shadow-offset=1

### Screenshots & Logging
screenshot-template="~/Pictures/mpv-shot-%F-T%wH.%wM.%wS-F%{estimated-frame-number}"
screenshot-format=png
screenshot-png-compression=0
screenshot-tag-colorspace=yes
screenshot-high-bit-depth=yes
msg-color=yes
msg-module=yes

```

## `config/mpv/script-opts/torque-progressbar/main.conf`
```conf
# Sets the height of the rectangular area at the bottom of the screen that expands
# the progress bar and shows playback time information when the mouse is hovered
# over it.
hover-zone-height=40

# Sets the height of the rectangular area at the top of the screen that shows the
# file name and system time when the mouse is hovered over it.
top-hover-zone-height=40

# Acts as a multiplier to increase the size of every UI element. Useful for high-
# DPI displays that cause the UI to be rendered too small (happens at least on
# macOS).
display-scale-factor=1

# Default style that is applied to all UI elements. A string of ASS override tags.
# Individual elements have their own style settings which override the tags here.
# Changing the font will likely require changing the hover-time margin settings
# and the offscreen-pos settings.
# 
# Here are some useful ASS override tags (omit square brackets):
# \fn[Font Name]: sets the font to the named font.
# \fs[number]: sets the font size to the given number.
# \b[1/0]: sets the text bold or not (\b1 is bold, \b0 is regular weight).
# \i[1/0]: sets the text italic or not (same semantics as bold).
# \bord[number]: sets the outline width to the given number (in pixels).
# \shad[number]: sets the shadow size to the given number (pixels).
# \c&H[BBGGRR]&: sets the fill color for the text to the given color (hex pairs in
# 	             the order, blue, green, red).
# \3c&H[BBGGRR]&: sets the outline color of the text to the given color.
# \4c&H[BBGGRR]&: sets the shadow color of the text to the given color.
# \alpha&H[AA]&: sets the line's transparency as a hex pair. 00 is fully opaque
#                and FF is fully transparent. Some UI elements are composed of
#                multiple layered lines, so adding transparency may not look good.
#                For further granularity, \1a&H[AA]& controls the fill opacity,
#                \3a&H[AA]& controls the outline opacity, and \4a&H[AA]& controls
#                the shadow opacity.
default-style=\fnSource Sans Pro\b1\bord2\shad0\fs30\c&HFC799E&\3c&H2D2D2D&

# Controls whether or not the progress bar is drawn at all. If this is disabled,
# it also (naturally) disables the click-to-seek functionality.
enable-bar=yes

# Causes the bar to not be drawn unless the mouse is hovering over it or a
# request-display call is active. This is somewhat redundant with setting bar-
# height-inactive=0, except that it can allow for very rudimentary context-
# sensitive behavior because it can be toggled at runtime. For example, by using
# the binding `f cycle pause; script-binding progressbar/toggle-inactive-bar`, it
# is possible to have the bar be persistently present only in windowed or
# fullscreen contexts, depending on the default setting.
bar-hide-inactive=yes

# Sets the height of the bar display when the mouse is not in the active zone and
# there is no request-display active. A value of 0 or less will cause bar-hide-
# inactive to be set to true and the bar height to be set to 1. This should result
# in the desired behavior while avoiding annoying debug logging in mpv (libass
# does not like zero-height objects).
bar-height-inactive=5

# Sets the height of the bar display when the mouse is in the active zone or
# request-display is active. There is no logic attached to this, so 0 or negative
# values may have unexpected results.
bar-height-active=20

# If greater than zero, changes the progress bar style to be a small segment
# rather than a continuous bar and sets its width.
progress-bar-width=0

# Affects precision of seeks due to clicks on the progress bar. Should be 'exact' or
# 'keyframes'. Exact is slightly slower, but won't jump around between two
# different times when clicking in the same place.
# 
# Actually, this gets passed directly into the `seek` command, so the value can be
# any of the arguments supported by mpv, though the ones above are the only ones
# that really make sense.
seek-precision=exact

# Causes the progress bar background layer to automatically size itself to the
# tallest of the cache or progress bars. Useful for improving contrast but can
# make the bar take up more screen space. Has no effect if the cache bar height is
# less than the bar height.
bar-background-adaptive=yes

# Placement of the cache bar. Valid values are 'overlay' and 'underlay'.
# 
# 'overlay' causes the cache bar to be drawn on top of the foreground layer of the
# bar, allowing the display of seek ranges that have already been encountered.
# 
# 'underlay' draws the cache bar between the foreground and background layers. Any
# demuxer cache ranges that are prior to the current playback point will not be
# shown. This matches the previous behavior.
bar-cache-position=overlay

# Sets the height of the cache bar display when the mouse is not in the active
# zone and there is no request-display active. Useful in combination with bar-
# cache-position to control whether or not the cache bar is occluded by (or
# occludes) the progress bar.
bar-cache-height-inactive=2

# Sets the height of the cache bar display when the mouse is in the active zone or
# request-display is active. Useful in combination with bar-cache- position to
# control whether or not the cache bar is occluded by (or occludes) the progress
# bar.
bar-cache-height-active=10

# A string of ASS override tags that get applied to all three layers of the bar:
# progress, cache, and background. You probably don't want to remove \bord0 unless
# your default-style includes it.
bar-default-style=\bord0\shad0

# A string of ASS override tags that get applied only to the progress layer of the
# bar.
bar-foreground-style=

# A string of ASS override tags that get applied only to the cache layer of the
# bar, particularly the part of the cache bar that is behind the current playback
# position. The default sets only the color.
bar-cache-style=\c&H515151&

# A string of ASS override tags that get applied only to the cache layer of the
# bar, particularly the part of the cache bar that is after the current playback
# position. The tags specified here are applied after bar-cache-style and override
# them. Leaving this blank will leave the style the same as specified by bar-
# cache-style. The split does not account for a nonzero progress-bar-width and may
# look odd when used in tandem with that setting.
bar-cache-background-style=

# A string of ASS override tags that get applied only to the background layer of
# the bar. The default sets only the color.
bar-background-style=\c&H2D2D2D&

# Sets whether or not the elapsed time is displayed at all.
enable-elapsed-time=yes

# A string of ASS override tags that get applied only to the elapsed time display.
elapsed-style=

# Controls how far from the left edge of the window the elapsed time display is
# positioned.
elapsed-left-margin=4

# Controls how far above the expanded progress bar the elapsed time display is
# positioned.
elapsed-bottom-margin=0

# Sets whether or not the remaining time is displayed at all.
enable-remaining-time=yes

# A string of ASS override tags that get applied only to the remaining time
# display.
remaining-style=

# Controls how far from the right edge of the window the remaining time display is
# positioned.
remaining-right-margin=4

# Controls how far above the expanded progress bar the remaining time display is
# positioned.
remaining-bottom-margin=0

# Sets whether or not the calculated time corresponding to the mouse position
# is displayed when the mouse hovers over the progress bar.
enable-hover-time=yes

# A string of ASS override tags that get applied only to the hover time display.
# Unfortunately, due to the way the hover time display is animated, alpha values
# set here will be overridden. This is subject to change in future versions.
hover-time-style=\fs26

# Controls how close to the left edge of the window the hover time display can
# get. If this value is too small, it will end up overlapping the elapsed time
# display.
hover-time-left-margin=120

# Controls how close to the right edge of the window the hover time display can
# get. If this value is too small, it will end up overlapping the remaining time
# display.
hover-time-right-margin=130

# Controls how far above the expanded progress bar the remaining time display is
# positioned.
hover-time-bottom-margin=0

# Sets whether or not the video title is displayed at all.
enable-title=yes

# A string of ASS override tags that get applied only to the video title display.
title-style=

# Controls how far from the left edge of the window the video title display is
# positioned.
title-left-margin=4

# Controls how far from the top edge of the window the video title display is
# positioned.
title-top-margin=0

# Controls whether or not the script logs the video title and playlist position
# to the console every time a new video starts.
title-print-to-cli=yes

# Sets whether or not the system time is displayed at all.
enable-system-time=yes

# A string of ASS override tags that get applied only to the system time display.
system-time-style=

# Sets the format used for the system time display. This must be a strftime-
# compatible format string.
system-time-format=%H:%M

# Controls how far from the right edge of the window the system time display is
# positioned.
system-time-right-margin=4

# Controls how far from the top edge of the window the system time display is
# positioned.
system-time-top-margin=0

# Sets whether or not the pause indicator is displayed. The pause indicator is a
# momentary icon that flashes in the middle of the screen, similar to youtube.
pause-indicator=no

# A string of ASS override tags that get applied only to the foreground of the
# pause indicator.
pause-indicator-foreground-style=\c&HFC799E&

# A string of ASS override tags that get applied only to the background of the
# pause indicator.
pause-indicator-background-style=\c&H2D2D2D&

# Sets whether or not the progress bar is decorated with chapter markers. Due to
# the way the chapter markers are currently implemented, videos with a large
# number of chapters may slow down the script somewhat, but I have yet to run
# into this being a problem.
enable-chapter-markers=yes

# Controls the width of each chapter marker when the progress bar is inactive.
chapter-marker-width=2

# Controls the width of each chapter marker when the progress bar is active.
chapter-marker-width-active=4

# Modifies the height of the chapter markers when the progress bar is active. Acts
# as a multiplier on the height of the active progress bar. A value greater than 1
# will cause the markers to be taller than the expanded progress bar, whereas a
# value less than 1 will cause them to be shorter.
chapter-marker-active-height-fraction=1

# A string of ASS override tags that get applied only to chapter markers that have
# not yet been passed.
chapter-marker-before-style=\c&HFC799E&

# A string of ASS override tags that get applied only to chapter markers that have
# already been passed.
chapter-marker-after-style=\c&H2D2D2D&

# Sets the amount of time in seconds that the UI stays on the screen after it
# receives a request-display signal. A value of 0 will keep the display on screen
# only as long as the key bound to it is held down.
#request-display-duration=1
request-display-duration=2

# Controls how often the display is redrawn, in seconds. This does not seem to
# significantly affect the smoothness of animations, and it is subject to the
# accuracy limits imposed by the scheduler mpv uses. Probably not worth changing
# unless you have major performance problems.
redraw-period=0.03

# Controls how long the UI animations take. A value of 0 disables all animations
# (which breaks the pause indicator).
#animation-duration=0.25
animation-duration=0

# Controls how far off the left side of the window the elapsed time display tries
# to move when it is inactive. If you use a non-default font, this value may need
# to be tweaked. If this value is not far enough off-screen, the elapsed display
# will disappear without animating all the way off-screen. Positive values will
# cause the display to animate the wrong direction.
elapsed-offscreen-pos=-100

# Controls how far off the left side of the window the remaining time display
# tries to move when it is inactive. If you use a non-default font, this value may
# need to be tweaked. If this value is not far enough off-screen, the elapsed
# display will disappear without animating all the way off-screen. Positive values
# will cause the display to animate the wrong direction.
remaining-offscreen-pos=-100

# Controls how far off the bottom of the window the mouse hover time display tries
# to move when it is inactive. If you use a non-default font, this value may need
# to be tweaked. If this value is not far enough off-screen, the elapsed
# display will disappear without animating all the way off-screen. Positive values
# will cause the display to animate the wrong direction.
hover-time-offscreen-pos=-50

# Controls how far off the left side of the window the system time display tries
# to move when it is inactive. If you use a non-default font, this value may need
# to be tweaked. If this value is not far enough off-screen, the elapsed display
# will disappear without animating all the way off-screen. Positive values will
# cause the display to animate the wrong direction.
system-time-offscreen-pos=-100

# Controls how far off the left side of the window the video title display tries
# to move when it is inactive. If you use a non-default font, this value may need
# to be tweaked. If this value is not far enough off-screen, the elapsed display
# will disappear without animating all the way off-screen. Positive values will
# cause the display to animate the wrong direction.
title-offscreen-pos=-40


```

## `config/niri/config.kdl`
```kdl
input {
    mod-key "Super"
    mod-key-nested "Super"

    keyboard {
        repeat-delay 200
        repeat-rate 50
        xkb {
            layout "us,ru"
            options "grp:alt_shift_toggle"
        }
    }

    touchpad { off; }
    mouse { accel-speed 0.22; accel-profile "flat"; }
    trackpoint { accel-speed 0.22; accel-profile "flat"; scroll-method "on-button-down"; }
}

output "eDP-1" {
    scale 1
}

layout {
    gaps 0
    center-focused-column "on-overflow"

    preset-column-widths {
        proportion 0.33333
        proportion 0.5
        proportion 0.66667
    }

    default-column-width { proportion 0.5; }

    focus-ring {
        off
    }

    border {
        width 2
        active-color "#7aa2f7"
        inactive-color "#414868"
    }
    shadow { off; }
}

spawn-at-startup "sh" "-c" "if [ \"$WAYLAND_DISPLAY\" = \"wayland-1\" ] || [ -z \"$DISPLAY\" ]; then dbus-update-activation-environment --systemd DISPLAY WAYLAND_DISPLAY XDG_CURRENT_DESKTOP=niri QT_QPA_PLATFORM=wayland && systemctl --user restart polkit-gnome-authentication-agent-1 xdg-desktop-portal-wlr xdg-desktop-portal; fi"
spawn-at-startup "sh" "-c" "python3 -c 'import json,os; raw=open(os.path.expanduser(\"~/.config/waybar/config\")).read().replace(\"pkill -RTMIN+10 -x .waybar-wrapped\",\"kill -RTMIN+10 $(cat /tmp/waybar-niri.pid 2>/dev/null)\"); d=json.loads(raw); d[\"modules-left\"]=[m for m in d[\"modules-left\"] if not m.startswith(\"sway/\")]+[\"niri/workspaces\"]; d[\"modules-center\"]=[\"niri/window\"]; json.dump(d,open(\"/tmp/waybar-niri.json\",\"w\"))' && [ -f /tmp/waybar-niri.pid ] && kill $(cat /tmp/waybar-niri.pid) 2>/dev/null || true; waybar -c /tmp/waybar-niri.json & echo $! > /tmp/waybar-niri.pid"
spawn-at-startup "clipse" "-listen"
spawn-at-startup "sh" "-c" "pgrep -x swaync >/dev/null || exec swaync"

hotkey-overlay { skip-at-startup; }
prefer-no-csd
screenshot-path "~/Pictures/Screenshots/Screenshot from %Y-%m-%d %H-%M-%S.png"
animations { slowdown 0.75; }

cursor {
    xcursor-theme "Bibata-Modern-Classic"
    xcursor-size 22
    hide-when-typing
}

window-rule {
    match app-id=r#"^org\.wezfurlong\.wezterm$"#
    default-column-width {}
}
window-rule {
    match app-id=r#"firefox$"# title="^Picture-in-Picture$"
    open-floating true
}
window-rule {
    match app-id=r#"^floating_clip$"#
    open-floating true
    default-column-width { fixed 920; }
    default-window-height { fixed 640; }
}
window-rule {
    match app-id=r#"^btop_full$"#
    open-fullscreen true
}
window-rule {
    match app-id=r#"(?i)swayimg|feh|pinentry"#
    open-floating true
}
window-rule {
    match title=r#"^mpv-floating$"#
    open-floating true
}

switch-events {
    lid-close { spawn "niri" "msg" "output" "eDP-1" "off"; }
    lid-open  { spawn "niri" "msg" "output" "eDP-1" "on"; }
}

binds {
    Mod+Shift+Slash { show-hotkey-overlay; }

    // Приложения и утилиты (унифицировано со Sway)
    Mod+Return       { spawn "kitty"; }
    Mod+Shift+Return { spawn "foot"; }
    Mod+D            { spawn "rofi" "-show" "drun"; }
    Mod+Tab          { focus-workspace-previous; }
    Mod+Shift+Tab    { spawn "rofi" "-show" "window"; }
    Mod+Shift+D      { spawn "kitty" "--app-id=floating_clip" "-e" "clipse"; }
    Mod+Y            { spawn "kitty" "-e" "yazi"; }
    Mod+T            { spawn "kitty" "--app-id=btop_full" "-e" "sudo" "-E" "btop"; }
    Mod+N            { spawn "swaync-client" "-t" "-sw"; }
    Mod+Shift+N      { spawn "swaync-client" "-d" "-sw"; }
    Mod+Z            { spawn-sh "kill -SIGUSR1 $(cat /tmp/waybar-niri.pid 2>/dev/null) 2>/dev/null || true"; }
    Mod+Alt+C        { spawn-sh "if wl-paste --list-types | grep -q 'image/'; then wl-paste | swayimg -; else kitty --app-id=floating_clip -e sh -c 'wl-paste | bat --paging=always --style=plain'; fi"; }

    // Аппаратные клавиши
    XF86AudioRaiseVolume allow-when-locked=true { spawn-sh "wpctl set-volume -l 1.5 @DEFAULT_AUDIO_SINK@ 5%+ && kill -RTMIN+10 $(cat /tmp/waybar-niri.pid 2>/dev/null) 2>/dev/null || true"; }
    XF86AudioLowerVolume allow-when-locked=true { spawn-sh "wpctl set-volume @DEFAULT_AUDIO_SINK@ 5%- && kill -RTMIN+10 $(cat /tmp/waybar-niri.pid 2>/dev/null) 2>/dev/null || true"; }
    XF86AudioMute        allow-when-locked=true { spawn-sh "wpctl set-mute @DEFAULT_AUDIO_SINK@ toggle && (wpctl get-volume @DEFAULT_AUDIO_SINK@ | grep -q MUTED && echo 1 || echo 0) > /sys/class/leds/platform::mute/brightness 2>/dev/null; kill -RTMIN+10 $(cat /tmp/waybar-niri.pid 2>/dev/null) 2>/dev/null || true"; }
    XF86AudioMicMute     allow-when-locked=true { spawn-sh "wpctl set-mute @DEFAULT_AUDIO_SOURCE@ toggle && (wpctl get-volume @DEFAULT_AUDIO_SOURCE@ | grep -q MUTED && echo 1 || echo 0) > /sys/class/leds/platform::micmute/brightness 2>/dev/null; kill -RTMIN+10 $(cat /tmp/waybar-niri.pid 2>/dev/null) 2>/dev/null || true"; }
    XF86MonBrightnessUp   allow-when-locked=true { spawn "brightnessctl" "set" "5%+"; }
    XF86MonBrightnessDown allow-when-locked=true { spawn "brightnessctl" "set" "5%-"; }
    XF86Display           allow-when-locked=true { spawn "niri" "msg" "output" "eDP-1" "off"; }

    // Навигация Niri (лента колонок + сквозной переход по столам)
    Mod+O repeat=false       { toggle-overview; }
    Mod+Shift+Q repeat=false { close-window; }

    Mod+H     { focus-column-left; }
    Mod+L     { focus-column-right; }
    Mod+J     { focus-window-or-workspace-down; }
    Mod+K     { focus-window-or-workspace-up; }
    Mod+Left  { focus-column-left; }
    Mod+Right { focus-column-right; }
    Mod+Down  { focus-window-or-workspace-down; }
    Mod+Up    { focus-window-or-workspace-up; }

    Mod+Shift+H     { move-column-left; }
    Mod+Shift+L     { move-column-right; }
    Mod+Shift+J     { move-window-down-or-to-workspace-down; }
    Mod+Shift+K     { move-window-up-or-to-workspace-up; }
    Mod+Shift+Left  { move-column-left; }
    Mod+Shift+Right { move-column-right; }
    Mod+Shift+Down  { move-window-down-or-to-workspace-down; }
    Mod+Shift+Up    { move-window-up-or-to-workspace-up; }

    Mod+Home      { focus-column-first; }
    Mod+End       { focus-column-last; }
    Mod+Ctrl+Home { move-column-to-first; }
    Mod+Ctrl+End  { move-column-to-last; }

    Mod+U       { focus-workspace-down; }
    Mod+I       { focus-workspace-up; }
    Mod+Shift+U { move-column-to-workspace-down; }
    Mod+Shift+I { move-column-to-workspace-up; }

    Mod+1 { focus-workspace 1; }
    Mod+2 { focus-workspace 2; }
    Mod+3 { focus-workspace 3; }
    Mod+4 { focus-workspace 4; }
    Mod+5 { focus-workspace 5; }
    Mod+6 { focus-workspace 6; }
    Mod+7 { focus-workspace 7; }
    Mod+8 { focus-workspace 8; }
    Mod+9 { focus-workspace 9; }
    Mod+Shift+1 { move-column-to-workspace 1; }
    Mod+Shift+2 { move-column-to-workspace 2; }
    Mod+Shift+3 { move-column-to-workspace 3; }
    Mod+Shift+4 { move-column-to-workspace 4; }
    Mod+Shift+5 { move-column-to-workspace 5; }
    Mod+Shift+6 { move-column-to-workspace 6; }
    Mod+Shift+7 { move-column-to-workspace 7; }
    Mod+Shift+8 { move-column-to-workspace 8; }
    Mod+Shift+9 { move-column-to-workspace 9; }

    // Управление колонками и размерами (нативные фичи Niri)
    Mod+C            { center-column; }
    Mod+Ctrl+C       { center-visible-columns; }
    Mod+R            { switch-preset-column-width; }
    Mod+Shift+R      { switch-preset-window-height; }
    Mod+Ctrl+R       { reset-window-height; }
    Mod+F            { maximize-column; }
    Mod+Shift+F      { fullscreen-window; }
    Mod+Ctrl+F       { expand-column-to-available-width; }
    Mod+BracketLeft  { consume-or-expel-window-left; }
    Mod+BracketRight { consume-or-expel-window-right; }
    Mod+Comma        { consume-window-into-column; }
    Mod+Period       { expel-window-from-column; }
    Mod+W            { toggle-column-tabbed-display; }
    Mod+V            { toggle-window-floating; }
    Mod+Shift+V      { switch-focus-between-floating-and-tiling; }

    Mod+Minus       { set-column-width "-10%"; }
    Mod+Equal       { set-column-width "+10%"; }
    Mod+Shift+Minus { set-window-height "-10%"; }
    Mod+Shift+Equal { set-window-height "+10%"; }

    // Скриншоты и система
    Print      { screenshot; }
    Ctrl+Print { screenshot-screen; }
    Alt+Print  { screenshot-window; }
    Mod+Escape allow-inhibiting=false { toggle-keyboard-shortcuts-inhibit; }
    Mod+Shift+E { quit; }
    Mod+Shift+P { power-off-monitors; }
}

```

## `config/rofi/config.rasi`
```rasi
configuration {
    modi: "drun,run,window";
    show-icons: true;
    icon-theme: "Papirus-Dark";
    display-drun: "   Apps";
    display-run: " Run";
    display-window: " Win";
    drun-display-format: "{name}";
}

@theme "~/.config/rofi/tokyo-night.rasi"

```

## `config/rofi/tokyo-night.rasi`
```rasi
* {
    bg:          #1a1b26;
    bg-alt:      #292e42;
    bg-sel:      #3b4261;
    fg:          #e0e6ff;
    fg-alt:      #828bb8;
    accent:      #7aa2f7;
    purple:      #c099ff;

    background-color: transparent;
    text-color:       @fg;
    font:             "JetBrainsMono Nerd Font 11";
    border-radius:    0px;
}

window {
    width:            560px;
    background-color: @bg;
    border:           2px solid;
    border-color:     @accent;
    border-radius:    0px;
    padding:          12px;
}

mainbox {
    spacing:  10px;
    children: [ inputbar, listview ];
}

inputbar {
    background-color: @bg-alt;
    border:           1px solid;
    border-color:     #565f89;
    border-radius:    0px;
    padding:          8px 12px;
    spacing:          8px;
    children:         [ prompt, entry ];
}

prompt {
    text-color: @purple;
    font:       "JetBrainsMono Nerd Font Bold 11";
}

entry {
    placeholder:       "Search...";
    placeholder-color: @fg-alt;
    text-color:        #ffffff;
}

listview {
    lines:        10;
    columns:      1;
    fixed-height: true;
    scrollbar:    false;
    spacing:      4px;
}

element {
    padding:       6px 10px;
    border-radius: 0px;
    spacing:       10px;
}

element normal.normal,
element alternate.normal {
    background-color: transparent;
    text-color:       @fg;
}

element selected.normal {
    background-color: @bg-sel;
    text-color:       #ffffff;
    border:           1px solid;
    border-color:     @accent;
}

element-icon {
    size: 20px;
}

element-text {
    vertical-align: 0.5;
    text-color:     inherit;
}

```

## `config/sway/config`
```text
# Autostart
exec dbus-update-activation-environment --systemd DISPLAY WAYLAND_DISPLAY XDG_CURRENT_DESKTOP=sway QT_QPA_PLATFORM=wayland
exec clipse -listen
exec flameshot

# Variables
set $mod Mod4
set $left h
set $down j
set $up k
set $right l
set $term kitty
set $menu rofi -show drun

# Appearance & Borders
seat seat0 xcursor_theme Bibata-Modern-Classic 22
focus_follows_mouse no

set $bg       #1a1b26
set $active   #7aa2f7
set $inactive #414868
set $urgent   #ff3333
set $text     #cfc9c2

# class                 border    backgr    text    indicator child_border
client.focused          $active   $active   $bg     $urgent   $active
client.focused_inactive $inactive $inactive $text   $inactive $inactive
client.unfocused        $bg       $bg       $text   $bg       $bg
client.urgent           $urgent   $urgent   $bg     $urgent   $urgent

default_border pixel 2
default_floating_border pixel 2
smart_borders on

# Input
input "type:keyboard" {
    repeat_rate 50
    repeat_delay 200
    xkb_layout "us,ru"
    xkb_options "grp:alt_shift_toggle"
}

input "type:pointer" {
    pointer_accel 0.22
    accel_profile flat
}

input "6127:24585:Elan_TrackPoint_Smooth" {
    scroll_method none
    pointer_accel 0
    accel_profile flat
}

# Window Rules
for_window [app_id="flameshot"] border pixel 0, floating enable, fullscreen disable, move absolute position 0 0
for_window [app_id="floating_clip"] floating enable, border pixel 10, resize set 920 640, move position center
for_window [app_id="tp-tui"] floating enable, border pixel 2, resize set 1020 560, move position center
for_window [app_id="btop_full"] fullscreen enable
for_window [class="(?i)feh"] floating enable, move position center
for_window [app_id="(?i)swayimg"] floating enable, move position center
for_window [title="mpv-floating"] floating enable
for_window [window_role="pop-up"] floating enable
for_window [window_role="task_dialog"] floating enable
for_window [window_type="dialog"] floating enable
for_window [window_role="GtkFileChooserDialog"] floating enable, resize set 900 600, move position center
for_window [app_id="dropdown_term"] floating enable, border pixel 2, resize set 1100 650, move position center, move scratchpad
for_window [app_id="(?i)pinentry"] floating enable

# Modes
mode "passthrough" {
    bindsym $mod+Escape mode "default"
}
bindsym $mod+p mode "passthrough"

mode "yt: [n]ormal / [i]ncognito" {
    bindsym --to-code i exec google-chrome --incognito --app=https://youtube.com, mode "default"
    bindsym --to-code n exec google-chrome --user-data-dir="$HOME/.chrome-yt-profile" --app=https://youtube.com, mode "default"
    bindsym Return mode "default"
    bindsym Escape mode "default"
}
bindsym --to-code $mod+o mode "yt: [n]ormal / [i]ncognito"

mode "resize" {
    bindsym --to-code $left resize shrink width 10px
    bindsym --to-code $down resize grow height 10px
    bindsym --to-code $up resize shrink height 10px
    bindsym --to-code $right resize grow width 10px

    bindsym Left resize shrink width 10px
    bindsym Down resize grow height 10px
    bindsym Up resize shrink height 10px
    bindsym Right resize grow width 10px

    bindsym Return mode "default"
    bindsym Escape mode "default"
}
bindsym --to-code $mod+r mode "resize"

# Applications & Utilities
bindsym $mod+Return exec $term
bindsym $mod+Shift+Return exec foot
bindsym --to-code $mod+d exec $menu
bindsym Mod1+Tab workspace back_and_forth
bindsym $mod+Tab exec rofi -show window
bindsym --to-code $mod+n exec swaync-client -t -sw
bindsym --to-code $mod+Shift+n exec swaync-client -d -sw
bindsym --to-code $mod+Shift+d exec kitty --app-id="floating_clip" -e clipse
bindsym --to-code $mod+y exec kitty -e yazi
bindsym --to-code $mod+t exec kitty --app-id="btop_full" -e sudo -E btop
bindsym Print exec XDG_CURRENT_DESKTOP=sway flameshot gui
bindsym --to-code $mod+c exec sh -c 'if wl-paste --list-types | grep -q "image/"; then wl-paste | feh -. -; else kitty --app-id="floating_clip" -e sh -c "wl-paste | bat --paging=always --style=plain"; fi'

# Window & Bar Management
floating_modifier $mod normal
bindsym --to-code $mod+Shift+q kill
bindsym --to-code $mod+Shift+c reload
bindsym --to-code $mod+Shift+e exec swaynag -t warning -m 'You pressed the exit shortcut. Do you really want to exit sway? This will end your Wayland session.' -B 'Yes, exit sway' 'swaymsg exit'

bindsym --to-code $mod+Shift+b exec sh -c '[ "$(swaymsg -t get_tree | jq -r ".. | select(.focused? == true) | .border")" = "none" ] && swaymsg border pixel 2 || swaymsg border none'
bindsym --to-code $mod+x sticky toggle
exec_always sh -c 'pkill -x .waybar-wrapped; while pgrep -x .waybar-wrapped >/dev/null; do sleep 0.05; done; exec waybar'
bindsym --to-code $mod+z exec pkill -SIGUSR1 -x .waybar-wrapped

# Focus & Movement
bindsym --to-code $mod+$left focus left
bindsym --to-code $mod+$down focus down
bindsym --to-code $mod+$up focus up
bindsym --to-code $mod+$right focus right
bindsym --to-code $mod+Left focus left
bindsym --to-code $mod+Down focus down
bindsym --to-code $mod+Up focus up
bindsym --to-code $mod+Right focus right

bindsym --to-code $mod+Shift+$left move left
bindsym --to-code $mod+Shift+$down move down
bindsym --to-code $mod+Shift+$up move up
bindsym --to-code $mod+Shift+$right move right
bindsym --to-code $mod+Shift+Left move left
bindsym --to-code $mod+Shift+Down move down
bindsym --to-code $mod+Shift+Up move up
bindsym --to-code $mod+Shift+Right move right

# Layout
bindsym --to-code $mod+v splitt
bindsym --to-code $mod+s layout stacking
bindsym --to-code $mod+w layout tabbed
bindsym --to-code $mod+e layout toggle split
bindsym --to-code $mod+f fullscreen
bindsym --to-code $mod+Shift+f floating toggle; [tiling con_id=__focused__] border pixel 2; [floating con_id=__focused__] border pixel 2, resize set 1000 600, move position center
bindsym --to-code $mod+b focus mode_toggle
bindsym --to-code $mod+a focus parent
bindsym --to-code $mod+Shift+a focus child

# Scratchpad
bindsym $mod+Shift+minus move scratchpad
bindsym $mod+minus scratchpad show
bindsym --to-code $mod+grave exec swaymsg "[app_id=dropdown_term] scratchpad show" || kitty --app-id="dropdown_term"

# Workspaces
bindsym $mod+1 workspace number 1
bindsym $mod+2 workspace number 2
bindsym $mod+3 workspace number 3
bindsym $mod+4 workspace number 4
bindsym $mod+5 workspace number 5
bindsym $mod+6 workspace number 6
bindsym $mod+7 workspace number 7
bindsym $mod+8 workspace number 8
bindsym $mod+9 workspace number 9
bindsym $mod+0 workspace number 10

bindsym --to-code $mod+Shift+1 move container to workspace number 1
bindsym --to-code $mod+Shift+2 move container to workspace number 2
bindsym --to-code $mod+Shift+3 move container to workspace number 3
bindsym --to-code $mod+Shift+4 move container to workspace number 4
bindsym --to-code $mod+Shift+5 move container to workspace number 5
bindsym --to-code $mod+Shift+6 move container to workspace number 6
bindsym --to-code $mod+Shift+7 move container to workspace number 7
bindsym --to-code $mod+Shift+8 move container to workspace number 8
bindsym --to-code $mod+Shift+9 move container to workspace number 9
bindsym --to-code $mod+Shift+0 move container to workspace number 10

# Hardware Keys (Audio, Brightness, Display)
bindsym --locked --no-repeat XF86AudioMute exec sh -c 'wpctl set-mute @DEFAULT_AUDIO_SINK@ toggle && (wpctl get-volume @DEFAULT_AUDIO_SINK@ | grep -q MUTED && echo 1 || echo 0) > /sys/class/leds/platform::mute/brightness 2>/dev/null; pkill -RTMIN+10 -x .waybar-wrapped'
bindsym --locked XF86AudioLowerVolume exec sh -c 'wpctl set-volume @DEFAULT_AUDIO_SINK@ 5%-; [ -f /tmp/wb_vol_lock ] || ( touch /tmp/wb_vol_lock; sleep 0.15; pkill -RTMIN+10 -x .waybar-wrapped; rm -f /tmp/wb_vol_lock ) &'
bindsym --locked XF86AudioRaiseVolume exec sh -c 'wpctl set-volume -l 1.5 @DEFAULT_AUDIO_SINK@ 5%+; [ -f /tmp/wb_vol_lock ] || ( touch /tmp/wb_vol_lock; sleep 0.15; pkill -RTMIN+10 -x .waybar-wrapped; rm -f /tmp/wb_vol_lock ) &'
bindsym --locked --no-repeat XF86AudioMicMute exec sh -c 'wpctl set-mute @DEFAULT_AUDIO_SOURCE@ toggle && (wpctl get-volume @DEFAULT_AUDIO_SOURCE@ | grep -q MUTED && echo 1 || echo 0) > /sys/class/leds/platform::micmute/brightness 2>/dev/null; pkill -RTMIN+10 -x .waybar-wrapped'

bindsym --locked --to-code XF86MonBrightnessDown exec brightnessctl set 5%-
bindsym --locked --to-code XF86MonBrightnessUp exec brightnessctl set 5%+
bindsym --locked --to-code XF86Display exec swaymsg output eDP-1 toggle && pkill -RTMIN+10 -f waybar

include outputs
include /etc/sway/config.d/*

# Lid switch: turn off internal display & lock on close, keep system running
bindswitch --reload --locked lid:on output eDP-1 power off
bindswitch --reload --locked lid:off output eDP-1 power on

# Idle management: lock at 5m, screen off at 6m, suspend-then-hibernate (30m) at 15m
# exec swayidle -w \
#     timeout 300 'swaylock -f' \
#     timeout 360 'swaymsg "output * power off"' resume 'swaymsg "output * power on"' \
#     timeout 900 'systemctl suspend-then-hibernate' \
#     before-sleep 'swaylock -f'

```

## `config/swaync/config.json`
```json
{
  "$schema": "/etc/xdg/swaync/configSchema.json",
  "positionX": "right",
  "positionY": "top",
  "layer": "overlay",
  "control-center-layer": "top",
  "layer-shell": true,
  "cssPriority": "user",
  "control-center-margin-top": 6,
  "control-center-margin-bottom": 6,
  "control-center-margin-right": 6,
  "control-center-margin-left": 0,
  "control-center-width": 440,
  "control-center-height": 680,
  "notification-window-width": 420,
  "notification-icon-size": 44,
  "notification-body-image-height": 140,
  "notification-body-image-width": 200,
  "timeout": 6,
  "timeout-low": 4,
  "timeout-critical": 0,
  "fit-to-screen": false,
  "keyboard-shortcuts": true,
  "image-visibility": "when-available",
  "transition-time": 120,
  "hide-on-clear": false,
  "hide-on-action": true,
  "script-fail-notify": true,
  "widgets": [
    "title",
    "dnd",
    "notifications"
  ],
  "widget-config": {
    "title": {
      "text": "Notifications",
      "clear-all-button": true,
      "button-text": "Clear All"
    },
    "dnd": {
      "text": "Do Not Disturb"
    }
  }
}

```

## `config/swaync/style.css`
```css
@define-color bg #1a1b26;
@define-color bg-card #2f354d;
@define-color bg-alt #262b40;
@define-color bg-sel #414868;
@define-color fg #ffffff;
@define-color fg-body #d8e2ff;
@define-color muted #828bb8;
@define-color border #6b76a8;
@define-color blue #7aa2f7;
@define-color cyan #7dcfff;
@define-color purple #c099ff;
@define-color red #f7768e;

* {
  font-family: "JetBrainsMono Nerd Font", "Intel One Mono Light", sans-serif;
  font-size: 13px;
  border-radius: 0px;
}

button,
switch,
switch slider {
  border-radius: 0px;
  background-image: none;
  box-shadow: none;
}

.control-center {
  background: @bg;
  border: 2px solid @blue;
  padding: 10px;
  color: @fg;
}

.control-center-list {
  background: transparent;
}

.control-center-list-placeholder {
  color: @muted;
}

.floating-notifications {
  background: transparent;
}

.notification-row {
  outline: none;
  margin: 0;
  padding: 0;
}

.notification-row:focus,
.notification-row:hover {
  background: transparent;
}

.notification-background {
  background: transparent;
  padding: 4px 0;
}

.floating-notifications .notification-background {
  padding: 6px 8px;
}

.notification {
  background: @bg-card;
  border: 1.5px solid @blue;
  padding: 8px;
  color: @fg;
}

.floating-notifications .notification {
  border: 2px solid @cyan;
  box-shadow: none;
}

.notification.critical {
  border-color: @red;
  background: #382534;
}

.notification-content {
  padding: 4px 6px;
}

.notification-default-action {
  background: transparent;
}

.notification-default-action:hover {
  background: rgba(122, 162, 247, 0.16);
}

.summary {
  color: @fg;
  font-weight: bold;
  font-size: 14px;
}

.time {
  color: @cyan;
  font-weight: bold;
  font-size: 11.5px;
  margin-right: 6px;
}

.body {
  color: @fg-body;
  font-size: 13px;
  margin-top: 4px;
}

.image {
  margin-right: 10px;
}

.close-button {
  background: @bg-sel;
  color: @fg;
  border: 1px solid @border;
  padding: 2px;
  margin: 4px;
  min-width: 20px;
  min-height: 20px;
}

.close-button:hover {
  background: @red;
  color: @bg;
  border-color: @red;
}

.notification-action {
  background: @bg-sel;
  color: @fg;
  border: 1px solid @blue;
  margin: 6px 4px 2px 4px;
  padding: 5px 10px;
  font-weight: bold;
}

.notification-action:hover {
  background: @blue;
  color: @bg;
}

/* Header: Title + Clear All */
.widget-title {
  margin: 2px 2px 8px 2px;
  padding-bottom: 8px;
  border-bottom: 1px solid @border;
}

.widget-title > label {
  color: @purple;
  font-size: 15px;
  font-weight: bold;
}

.widget-title > button {
  background: @bg-card;
  color: @fg;
  border: 1px solid @border;
  padding: 4px 12px;
  font-weight: bold;
}

.widget-title > button:hover {
  background: @red;
  color: @bg;
  border-color: @red;
}

/* Do Not Disturb toggle */
.widget-dnd {
  background: @bg-alt;
  border: 1px solid @border;
  padding: 6px 10px;
  margin: 0 2px 8px 2px;
  color: @fg;
}

.widget-dnd > label {
  color: @fg-body;
  font-weight: bold;
}

.widget-dnd > switch {
  background: @bg;
  border: 1px solid @border;
}

.widget-dnd > switch:checked {
  background: @purple;
  border-color: @purple;
}

.widget-dnd > switch slider {
  background: @fg;
}

.widget-dnd > switch:checked slider {
  background: @bg;
}

```

## `config/waybar/config`
```text
{
    "layer": "top",
    "mode": "dock",
    "position": "top",
    "height": 22,
    "spacing": 4,
    "modules-left": [
        "custom/sys",
        "custom/build",
        "custom/rec",
        "clock",
        "custom/language",
        "sway/scratchpad",
        "sway/workspaces",
        "sway/mode"
    ],
    "modules-center": [
        "sway/window",
        "niri/window"
    ],
    "modules-right": [
        "custom/audio",
        "custom/cpu",
        "custom/memory",
        "custom/disk",
        "tray",
        "custom/network",
        "custom/notification",
        "custom/battery"
    ],
    "sway/window": {
        "max-length": 80,
        "separate-outputs": true,
        "tooltip": true,
        "tooltip-format": "<tt>{title}\n<span color=\"#565f89\">app_id: {app_id}</span></tt>",
        "rewrite": {
            "(.*) \u2014 Mozilla Firefox": "\uf269  $1",
            "(.*) - Google Chrome": "\uf268  $1",
            "nvim (.*)": "\uf36f  $1"
        },
        "on-click": "sh -c 't=$([ -n \"$NIRI_SOCKET\" ] && niri msg -j focused-window | jq -r \".title // empty\" || swaymsg -t get_tree | jq -r \".. | select(.focused? == true) | .name // empty\"); [ -n \"$t\" ] && printf \"%s\" \"$t\" | wl-copy && notify-send -t 1500 \"Title copied\" \"$t\"'"
    },
    "niri/window": {
        "max-length": 120,
        "separate-outputs": true
    },
    "sway/mode": {
        "format": "{}",
        "tooltip": false,
        "on-click": "swaymsg mode \"default\""
    },
    "tray": {
        "icon-size": 16,
        "spacing": 4
    },
    "clock": {
        "interval": 1,
        "format": "{:%H:%M:%S}",
        "format-alt": "{:%a %d %b  %H:%M:%S}",
        "tooltip-format": "<tt>{calendar}</tt>",
        "calendar": {
            "mode": "month",
            "mode-mon-col": 3,
            "weeks-pos": "left",
            "on-scroll": 1,
            "format": {
                "months": "<span color='#bb9af7'><b>{}</b></span>",
                "days": "<span color='#c0caf5'>{}</span>",
                "weeks": "<span color='#565f89'>W{}</span>",
                "weekdays": "<span color='#7aa2f7'><b>{}</b></span>",
                "today": "<span color='#f7768e'><b>{}</b></span>"
            }
        },
        "actions": {
            "on-click-right": "mode",
            "on-scroll-up": "shift_up",
            "on-scroll-down": "shift_down"
        }
    },
    "custom/memory": {
        "exec": "waybar-widgets mem",
        "return-type": "json",
        "interval": 3,
        "on-click": "kitty --app-id=\"btop_full\" -e sudo -E btop"
    },
    "custom/cpu": {
        "exec": "waybar-widgets cpu",
        "return-type": "json",
        "interval": 3,
        "on-click": "kitty --app-id=\"btop_full\" -e sudo -E btop"
    },
    "custom/battery": {
        "exec": "waybar-widgets bat-watch",
        "return-type": "json",
        "on-click": "kitty --app-id=floating_clip -e watts"
    },
    "custom/audio": {
        "exec": "waybar-widgets audio",
        "return-type": "json",
        "interval": 30,
        "on-click": "sh -c 'wpctl set-mute @DEFAULT_AUDIO_SINK@ toggle && (wpctl get-volume @DEFAULT_AUDIO_SINK@ | grep -q MUTED && echo 1 || echo 0) > /sys/class/leds/platform::mute/brightness 2>/dev/null; pkill -RTMIN+10 -x .waybar-wrapped'",
        "on-click-middle": "sh -c 'wpctl set-mute @DEFAULT_AUDIO_SOURCE@ toggle && (wpctl get-volume @DEFAULT_AUDIO_SOURCE@ | grep -q MUTED && echo 1 || echo 0) > /sys/class/leds/platform::micmute/brightness 2>/dev/null; pkill -RTMIN+10 -x .waybar-wrapped'",
        "on-click-right": "kitty --app-id=floating_clip -e pulsemixer",
        "on-scroll-up": "wpctl set-volume -l 1.5 @DEFAULT_AUDIO_SINK@ 5%+ && pkill -RTMIN+10 -x .waybar-wrapped",
        "on-scroll-down": "wpctl set-volume @DEFAULT_AUDIO_SINK@ 5%- && pkill -RTMIN+10 -x .waybar-wrapped",
        "signal": 10
    },
    "custom/network": {
        "exec": "waybar-widgets net-watch",
        "return-type": "json"
    },
    "custom/disk": {
        "exec": "waybar-widgets disk",
        "return-type": "json",
        "interval": 15,
        "on-click": "kitty --app-id=floating_clip -e ncdu /"
    },
    "custom/sys": {
        "exec": "waybar-widgets sys",
        "return-type": "json",
        "interval": 1,
        "signal": 12,
        "on-click": "sh -c 'systemctl --user is-active -q llama-server && systemctl --user stop llama-server || systemctl --user start llama-server; pkill -RTMIN+12 -x .waybar-wrapped'",
        "on-click-right": "kitty --app-id=floating_clip -e systemctl-tui",
        "on-click-middle": "foot --app-id=tp-tui -e sh -c 'sudo -v && python3 ~/.dotfiles/scripts/tp-tui.py'"
    },
    "custom/language": {
        "exec": "waybar-widgets lang-watch",
        "return-type": "json",
        "on-click": "waybar-widgets lang-next"
    },
    "custom/rec": {
        "exec": "waybar-widgets rec",
        "return-type": "json",
        "interval": 2,
        "signal": 13,
        "on-click": "sh -c 'pkill -x wf-recorder; sleep 0.2; pkill -RTMIN+13 -x .waybar-wrapped'"
    },
    "custom/notification": {
        "tooltip": false,
        "format": "{icon}",
        "format-icons": {
            "notification": "\uf0f3",
            "none": "\uf0a2",
            "dnd-notification": "\uf1f6",
            "dnd-none": "\uf1f6",
            "inhibited-notification": "\uf0f3",
            "inhibited-none": "\uf0a2",
            "dnd-inhibited-notification": "\uf1f6",
            "dnd-inhibited-none": "\uf1f6"
        },
        "return-type": "json",
        "exec-if": "which swaync-client",
        "exec": "swaync-client -swb",
        "on-click": "swaync-client -t -sw",
        "on-click-right": "swaync-client -d -sw",
        "on-click-middle": "swaync-client -C",
        "escape": true
    },
    "custom/build": {
        "exec": "waybar-widgets build",
        "return-type": "json",
        "interval": 2,
        "on-click": "kitty --app-id=floating_clip -e journalctl -u nix-daemon -u nix-optimise -u nix-gc -n 40 -f",
        "on-click-right": "kitty --app-id=floating_clip -e sh -c 'nh clean all --keep 3; echo Done; read -n 1'"
    },
    "sway/scratchpad": {
        "format": "{icon} {count}",
        "show-empty": false,
        "format-icons": [
            "\uf2d2"
        ],
        "tooltip": true,
        "tooltip-format": "{app}: {title}",
        "on-click": "swaymsg scratchpad show"
    }
}

```

## `config/waybar/nix-snowflake.svg`
```svg
<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="#7aa2f7" stroke-width="2.2" stroke-linecap="round" stroke-linejoin="round">
  <path d="M12 1.5v21M1.5 12h21M4.6 4.6l14.8 14.8M19.4 4.6L4.6 19.4"/>
  <path d="M9 4l3 3 3-3M9 20l3-3 3 3M4 9l3 3-3 3M20 9l-3 3 3 3"/>
  <circle cx="12" cy="12" r="2.4" fill="#1a1b26" stroke="#7dcfff" stroke-width="2"/>
</svg>

```

## `config/waybar/style.css`
```css
* {
    font-family: "Intel One Mono Light", "Symbols Nerd Font Mono", monospace;
    font-size: 16px;
    border: none;
    border-radius: 0px;
    margin: 0px;
    padding: 0px;
}

window#waybar {
    background-color: #1a1b26;
    color: #cfc9c2;
}

#workspaces button {
    padding: 0 8px;
    margin: 0 0px;
    min-width: 0;
    border-radius: 0px;
    color: #565f89;
    background-color: transparent;
}

#workspaces button:hover {
    color: #c0caf5;
    background-color: #24283b;
}

#workspaces button.focused,
#workspaces button.active {
    color: #7aa2f7;
    font-weight: bold;
    background-color: #24283b;
    border-bottom: 2px solid #7aa2f7;
}

#workspaces button.urgent {
    color: #1a1b26;
    font-weight: bold;
    background-color: #f7768e;
}

#mode {
    background-color: rgba(224, 175, 104, 0.16);
    color: #e0af68;
    font-weight: bold;
    padding: 0 8px;
    margin: 2px 0px;
    border-radius: 4px;
}

#mode:hover {
    background-color: rgba(224, 175, 104, 0.28);
}

#window {
    color: #7aa2f7;
}

#custom-audio,
#custom-cpu,
#custom-memory,
#custom-disk,
#custom-sys {
    padding: 0 0 0 0px;
}

#custom-audio.muted {
    color: #565f89;
}

#custom-battery.warning:not(.charging) {
    color: #e0af68;
}

#custom-battery.critical:not(.charging) {
    color: #f7768e;
}

#clock {
    color: #aa9af7;
    background-color: #24283b;
    padding: 0 8px;
    margin: 2px 0px;
    border-radius: 4px;
}

tooltip {
    background-color: #1a1b26;
    border: 1px solid #565f89;
    border-radius: 0px;
}

tooltip label {
    color: #cfc9c2;
    font-size: 15px;
    padding: 8px 10px;
}

#custom-memory.warning {
    color: #e0af68;
}

#custom-memory.critical {
    color: #f7768e;
}

#custom-cpu.warning { color: #e0af68; }
#custom-cpu.critical { color: #f7768e; }

#custom-battery.charging { color: #7dcfff; }

#custom-audio.boost { color: #f7768e; }
#custom-network.disconnected { color: #f7768e; }

#custom-disk.warning { color: #e0af68; }
#custom-disk.critical { color: #f7768e; }
#custom-sys.critical { color: #f7768e; }

window#waybar #custom-language {
    color: #bb9af7;
    font-weight: bold;
    padding: 0 8px;
    margin: 2px 0px;
    background-color: rgba(187, 154, 247, 0.16);
    border-radius: 4px;
}

window#waybar #custom-language:hover {
    background-color: rgba(187, 154, 247, 0.28);
}

window#waybar #custom-language.ru {
    color: #f7768e;
    background-color: rgba(247, 118, 142, 0.18);
}

window#waybar #custom-language.ru:hover {
    background-color: rgba(247, 118, 142, 0.30);
}

@keyframes nix-gen {
    0%   { opacity: 1.0; background-color: rgba(187, 154, 247, 0.38); }
    50%  { opacity: 0.45; background-color: rgba(125, 207, 255, 0.12); }
    100% { opacity: 1.0; background-color: rgba(187, 154, 247, 0.38); }
}

@keyframes nix-alert {
    0%   { opacity: 1.0; background-color: rgba(247, 118, 142, 0.30); }
    50%  { opacity: 0.50; background-color: rgba(247, 118, 142, 0.08); }
    100% { opacity: 1.0; background-color: rgba(247, 118, 142, 0.30); }
}

window#waybar #custom-sys {
    color: transparent;
    font-size: 0px;
    min-width: 22px;
    min-height: 22px;
    padding: 0px;
    margin: 2px 0px 2px 4px;
    border-radius: 4px;
    background-color: transparent;
    background-image: url("/home/user/.config/waybar/nix-snowflake.svg");
    background-repeat: no-repeat;
    background-position: center;
    background-size: 21px 21px;
    opacity: 0.65;
    transition: all 0.2s ease;
}

window#waybar #custom-sys.active {
    opacity: 1.0;
    background-color: rgba(125, 207, 255, 0.14);
}

window#waybar #custom-sys.generating {
    opacity: 1.0;
    animation: nix-gen 0.8s ease-in-out infinite;
}

window#waybar #custom-sys.critical {
    opacity: 1.0;
    animation: nix-alert 1.2s ease-in-out infinite;
}

window#waybar #custom-sys:hover {
    opacity: 1.0;
    background-color: rgba(187, 154, 247, 0.18);
    background-size: 22px 22px;
}

window#waybar #custom-rec.recording {
    color: #f7768e;
    font-weight: bold;
    padding: 0 8px;
    margin: 2px 0px;
    background-color: rgba(247, 118, 142, 0.18);
    border-radius: 4px;
}

window#waybar #custom-rec.recording:hover {
    background-color: rgba(247, 118, 142, 0.30);
}

window#waybar #custom-notification {
    color: #a9b1d6;
    background-color: transparent;
    padding: 0px;
    margin: 0;
}

window#waybar #custom-notification.notification,
window#waybar #custom-notification.inhibited-notification {
    color: #7aa2f7;
}

window#waybar #custom-notification.dnd-none,
window#waybar #custom-notification.dnd-notification,
window#waybar #custom-notification.dnd-inhibited-none,
window#waybar #custom-notification.dnd-inhibited-notification {
    color: #e0af68;
}

window#waybar #custom-notification:hover {
    color: #bb9af7;
}

window#waybar #custom-cpu,
window#waybar #custom-memory,
window#waybar #custom-disk,
window#waybar #custom-audio,
window#waybar #clock {
    font-feature-settings: "tnum";
}

window#waybar #custom-build.building {
    color: #e0af68;
    font-weight: bold;
    padding: 0 8px;
    margin: 2px 0px;
    background-color: rgba(224, 175, 104, 0.16);
    border-radius: 4px;
}

window#waybar #scratchpad {
    color: #7aa2f7;
    font-weight: bold;
    padding: 0 8px;
    margin: 2px 0px;
    background-color: rgba(122, 162, 247, 0.16);
    border-radius: 4px;
}

window#waybar #scratchpad:hover {
    background-color: rgba(122, 162, 247, 0.28);
}

window#waybar #custom-audio,
window#waybar #custom-cpu,
window#waybar #custom-memory,
window#waybar #custom-disk {
    background-color: #24283b;
    padding: 0 8px;
    margin: 2px 0px;
    border-radius: 4px;
}

window#waybar #custom-audio:hover,
window#waybar #custom-cpu:hover,
window#waybar #custom-memory:hover,
window#waybar #custom-disk:hover {
    background-color: #2f3549;
}

#custom-battery {
    padding: 0 6px 0 0px;
}
#tray,
#custom-network {
    padding: 0px;
}

```

## `config/yazi/keymap.toml`
```toml
[mgr]
prepend_keymap = [
    # Быстрые переходы (Go to)
    { on = [ "g", "d" ], run = "cd ~/.dotfiles", desc = "Go to ~/.dotfiles" },
    { on = [ "g", "w" ], run = "cd ~/wrk", desc = "Go to ~/wrk" },
    { on = [ "g", "n" ], run = "cd ~/.dotfiles/nixos", desc = "Go to NixOS config" },
    { on = [ "g", "c" ], run = "cd ~/.dotfiles/config", desc = "Go to user configs" },
    { on = [ "g", "t" ], run = "cd /tmp", desc = "Go to /tmp" },

    # Интеграция с Git и Zsh
    { on = [ "g", "l" ], run = 'shell "lazygit" --block', desc = "Open Lazygit in current dir" },
    { on = [ "S" ],      run = 'shell "$SHELL" --block', desc = "Drop to Zsh in current dir" },

    # Копирование содержимого файла в Wayland clipboard
    { on = [ "Y" ],      run = 'shell "wl-copy < \"$0\"" --confirm', desc = "Copy file content to clipboard" },

    # Скрыть/показать скрытые файлы по классическому Ctrl+H или .
    { on = [ "." ],      run = "hidden toggle", desc = "Toggle hidden files" },
]

```

## `config/yazi/theme.toml`
```toml
[mgr]
cwd = { fg = "#87afaf", bold = true }

hovered         = { fg = "#eeeeee", bg = "#262626", bold = true }
preview_hovered = { underline = true }

find_keyword  = { fg = "#d7d787", bold = true, underline = true }
find_position = { fg = "#87afaf", bg = "reset", bold = true }

marker_copied   = { fg = "#87af87", bg = "#87af87" }
marker_cut      = { fg = "#d78787", bg = "#d78787" }
marker_marked   = { fg = "#87afaf", bg = "#87afaf" }
marker_selected = { fg = "#d7d787", bg = "#d7d787" }

tab_active   = { fg = "#eeeeee", bg = "#303030", bold = true }
tab_inactive = { fg = "#808080", bg = "#121212" }
tab_width    = 1

border_symbol = "│"
border_style  = { fg = "#444444" }

[mode]
normal_main = { fg = "#121212", bg = "#87afaf", bold = true }
normal_alt  = { fg = "#bcbcbc", bg = "#262626" }

select_main = { fg = "#121212", bg = "#87af87", bold = true }
select_alt  = { fg = "#bcbcbc", bg = "#262626" }

unset_main  = { fg = "#121212", bg = "#d78787", bold = true }
unset_alt   = { fg = "#bcbcbc", bg = "#262626" }

[status]
overall   = { fg = "#808080", bg = "#121212" }
sep_left  = { open = "", close = "" }
sep_right = { open = "", close = "" }

progress_label  = { fg = "#d0d0d0", bold = true }
progress_normal = { fg = "#87afaf", bg = "#1c1c1c" }
progress_error  = { fg = "#d78787", bg = "#1c1c1c" }

permissions_t = { fg = "#87af87" }
permissions_r = { fg = "#bcbcbc" }
permissions_w = { fg = "#d78787" }
permissions_x = { fg = "#87afaf" }
permissions_s = { fg = "#585858" }

[filetype]
rules = [
    { mime = "image/*", fg = "#87afaf" },
    { mime = "video/*", fg = "#afafd7" },
    { mime = "audio/*", fg = "#afafd7" },
    { mime = "application/zip", fg = "#d78787" },
    { mime = "application/x-tar", fg = "#d78787" },
    { mime = "application/gzip", fg = "#d78787" },
    { mime = "application/x-7z-compressed", fg = "#d78787" },
    { url = "*", is = "exec", fg = "#87af87" },
    { url = "*/", fg = "#87afaf", bold = true },
    { url = "*", fg = "#bcbcbc" },
]

```

## `config/yazi/yazi.toml`
```toml
[mgr]
ratio          = [ 1, 4, 3 ]
sort_by        = "alphabetical"
sort_sensitive = false
sort_reverse   = false
sort_dir_first = true
linemode       = "size"
show_hidden    = false
show_symlink   = true
scrolloff      = 5

[preview]
tab_size        = 2
max_width       = 1600
max_height      = 1200
image_filter    = "triangle"
image_quality   = 80

[opener]
play = [
    { run = 'mpv %s', orphan = true, desc = "mpv" },
]
open = [
    { run = 'swayimg %s', orphan = true, desc = "swayimg" },
]
edit = [
    { run = '${EDITOR:-nvim} %s', block = true, desc = "$EDITOR" },
]
extract = [
    { run = 'ouch d -y %s', desc = "Extract with ouch" },
]
browser = [
    { run = 'google-chrome %s', orphan = true, desc = "Chrome" },
]
fallback = [
    { run = 'xdg-open %s', orphan = true, desc = "xdg-open" },
]

[open]
rules = [
    # Медиа (видео и аудио -> mpv)
    { url = "*.{mp4,mkv,webm,avi,mov,flv,wmv,m4v,ts}", use = [ "play", "reveal" ] },
    { url = "*.{mp3,flac,ogg,wav,m4a,opus,aac}", use = [ "play", "reveal" ] },
    { mime = "{audio,video}/*", use = [ "play", "reveal" ] },

    # Изображения (-> swayimg)
    { url = "*.{png,jpg,jpeg,gif,webp,svg,bmp,ico,tiff,avif}", use = [ "open", "reveal" ] },
    { mime = "image/*", use = [ "open", "reveal" ] },

    # Архивы (-> распаковка через ouch)
    { url = "*.{zip,tar,gz,bz2,xz,zst,7z,rar}", use = [ "extract", "reveal" ] },
    { mime = "application/{zip,rar,7z*,tar,gzip,x-tar,x-bzip2,x-xz,zstd}", use = [ "extract", "reveal" ] },

    # Код, конфиги и текст (-> nvim)
    { url = "*.{nix,go,py,rs,js,ts,json,toml,yaml,yml,md,txt,sh,zsh,conf,ini,css,lua}", use = [ "edit", "reveal" ] },
    { mime = "text/*", use = [ "edit", "reveal" ] },
    { mime = "application/{json,ndjson,javascript,x-shellscript}", use = [ "edit", "reveal" ] },

    # PDF и веб-страницы (-> Chrome или системный просмотрщик)
    { url = "*.{pdf,html,htm}", use = [ "browser", "fallback", "reveal" ] },
    { mime = "application/pdf", use = [ "browser", "fallback", "reveal" ] },

    # Всё остальное
    { url = "*", use = [ "fallback", "edit", "reveal" ] },
]

```

