# Network Engineering & Linux NetStack Roadmap

> Практический трек обучения на базе NixOS (`systemd-networkd`, `nftables`, `tcpdump`, `net-lab` / GNS3).

## 1. Linux NetStack и чтение трафика
- [ ] **Анализ пакетов (`tcpdump` / `termshark`):** чтение флагов TCP (`SYN`, `ACK`, `RST`, `FIN`), рукопожатие, диагностика дропов и блокировок провайдера (пример: `port 853` -> `Flags [R.]`).
- [ ] **Сокеты и маршрутизация (`ss`, `iproute2`):** таблица маршрутизации (`ip r`), ARP/NDP (`ip neigh`), прослушиваемые порты и состояния соединений (`ss -tunap`).

## 2. DNS, шифрование и туннелирование
- [ ] **Современный DNS (`systemd-resolved`):** как работают split-DNS, `DNSOverTLS` (`opportunistic` vs `yes`), DNSSEC и обход DNS-hijacking.
- [ ] **VPN и Policy-Based Routing:** как устроены `WireGuard` / `vortix`, таблицы маршрутизации (`ip rule`), `fwmark` и выборочный роутинг трафика.

## 3. Фаервол, NAT и виртуальные сети Linux
- [ ] **`nftables` на практике:** семейства (`inet`), хуки (`input`, `forward`, `postrouting`), stateful-правила, NAT (`masquerade` / `snat` / `dnat`).
- [ ] **Сетевые примитивы ядра:** `ip netns` (изолированные неймспейсы), `veth`-пары, Linux Bridge (`br*`) и `tap`-интерфейсы.

## 4. Лабораторные работы (`mySystem.netLab` / GNS3)
- [ ] **L2 коммутация:** VLAN (802.1Q trunk/access), Spanning Tree Protocol (STP), диагностика петель.
- [ ] **L3 динамическая маршрутизация:** OSPF (зоны, соседи) и базовый BGP между автономными системами.
