local utils = require 'mp.utils'
local pid = utils.getpid()

-- Безопасная функция для запуска команд напрямую без оболочки sh
local function run_cmd(args)
    local res = utils.subprocess({args = args, subprocess_capture_output = true})
    if res and res.status == 0 then
        return res.stdout
    end
    return nil
end

local function center_floating_mpv()
   -- Запуск xdotool напрямую
   local xdotool_out = run_cmd({"xdotool", "search", "--pid", tostring(pid)})
   if not xdotool_out then return end
   
   -- Берем только первую строчку ID окна
   local mpv_window_id = xdotool_out:match("[^\r\n]+")
   if not mpv_window_id then return end

   -- Запуск xprop напрямую
   local floating_info = run_cmd({"xprop", "-id", mpv_window_id})
   if not floating_info then return end

   -- Если окно плавающее, центрируем его через i3-msg напрямую
   if string.match(floating_info, "FLOATING") then
      utils.subprocess({args = {"i3-msg", "-q", "[id=" .. mpv_window_id .. "] move position center"}})
   end
end

mp.register_event("playback-restart", center_floating_mpv)
mp.observe_property("fullscreen", "bool", center_floating_mpv)
