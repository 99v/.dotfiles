# Рабочий OpenVPN и Split-DNS (`systemd-resolved`)

## Суть проблемы (почему отваливалась тикетница `staff.timeweb.net`)
1. **Сервер не пушит DNS:** OpenVPN-сервер (`vpn.timeweb.net`) не передаёт `dhcp-option DNS` в `PUSH_REPLY`, а лишь заворачивает в туннель (`tun0`) маршруты до `1.1.1.1` и `8.8.8.8` (`via 10.9.100.1 dev tun0`).
2. **Утечка DNS (DNS Leak):** При ручном запуске `sudo openvpn` интерфейс `tun0` остаётся без привязанных DNS-серверов (`Default Route: no`). В результате `systemd-resolved` периодически переключался на глобальный `9.9.9.9` или IPv6-резолвер домашнего роутера (`wlan0`), запросы уходили мимо VPN, и внутренние домены переставали резолвиться.

## Что исправлено в системе (`nixos/modules/core/networking.nix`)
- В `networking.nameservers` и `FallbackDNS` сервер `9.9.9.9` заменён на `8.8.8.8`, чтобы оба системных DNS (`1.1.1.1` и `8.8.8.8`) всегда маршрутизировались строго через `tun0`.
- На интерфейсах `wlan0` и `eth` отключено принятие DNS от DHCP/RA (`UseDNS = false`).

## Рабочий однострочник запуска OpenVPN (с хуком `--up`)
При поднятии `tun0` хук `--up` автоматически назначает ему DNS `1.1.1.1 8.8.8.8` и перехватывает все домены (`~.`) в туннель:

```bash
sudo openvpn --config /home/user/wrk/creds/vpn2fa/v.polischuk_udp_2fa.ovpn --auth-nocache --verb 3 --auth-user-pass /home/user/wrk/creds/vpn2fa/data.txt --script-security 2 --up '/run/current-system/sw/bin/sh -c "resolvectl dns \$1 1.1.1.1 8.8.8.8 && resolvectl domain \$1 ~." --'
```

## Быстрая диагностика при сбоях
- `resolvectl status` — на `tun0` должно быть `DNS Servers: 1.1.1.1 8.8.8.8`, `DNS Domain: ~.`, `Default Route: yes`.
- `dig staff.timeweb.net` — должен отдавать серый IP `192.168.4.153`.
