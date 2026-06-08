<div align="center">

```
██╗   ██╗██████╗ ███████╗    ██████╗ ██████╗ ████████╗
██║   ██║██╔══██╗██╔════╝   ██╔═══██╗██╔══██╗╚══██╔══╝
██║   ██║██████╔╝███████╗   ██║   ██║██████╔╝   ██║   
╚██╗ ██╔╝██╔═══╝ ╚════██║   ██║   ██║██╔═══╝    ██║   
 ╚████╔╝ ██║     ███████║   ╚██████╔╝██║        ██║   
  ╚═══╝  ╚═╝     ╚══════╝    ╚═════╝ ╚═╝        ╚═╝   
```

# VPS Kernel Optimizer
### 3x-ui / VLESS Edition

[![Go](https://img.shields.io/badge/Go-1.22-00ADD8?style=flat-square&logo=go)](https://golang.org)
[![Platform](https://img.shields.io/badge/Platform-Linux-FCC624?style=flat-square&logo=linux)](https://linux.org)
[![Arch](https://img.shields.io/badge/Arch-amd64%20%7C%20arm64-blue?style=flat-square)]()
[![License](https://img.shields.io/badge/License-MIT-green?style=flat-square)]()
[![Author](https://img.shields.io/badge/Author-Janidu%20Emalga-magenta?style=flat-square)]()
[![Powered](https://img.shields.io/badge/Powered%20by-Anonytec-cyan?style=flat-square)]()

**Coded by [Janidu Emalga](https://github.com/janiduemalga) · Powered by Anonytec**

</div>

---

## 🇱🇰 සිංහල විස්තරය

### මෙය කුමක්ද?

**VPS Kernel Optimizer** යනු 3x-ui / VLESS proxy panel ධාවනය කරන Linux VPS servers සඳහා විශේෂයෙන් නිර්මාණය කළ kernel-level optimization tool එකකි.

### ✅ කරන දේවල්

| Module | විස්තර |
|--------|--------|
| 🧠 **Kernel sysctl** | TCP buffers RAM ප්‍රමාණය අනුව auto-scale කරයි |
| 🚀 **BBR + FQ** | Google BBR congestion control — speed ↑ ping ↓ |
| 📁 **File Descriptors** | Default 1024 → **1,000,000** (connections වැඩිවේ) |
| 🌐 **NIC Tuning** | txqueuelen, GRO/TSO/GSO offload optimize |
| ⚡ **CPU Governor** | Performance mode (VM safe) |
| ⚖️ **IRQ Balance** | Multi-core CPU load balancing |
| 🔒 **3x-ui Hardening** | Systemd override + auto-restart + priority boost |
| 💾 **Swap / Memory** | RAM < 1GB නම් auto swap create |
| 🔵 **HugePages** | Low-latency madvise mode |
| 🌍 **DNS** | Cloudflare 1.1.1.1 + Google 8.8.8.8 |
| 📋 **Journal** | Log size 200MB limit (disk I/O අඩු කරයි) |
| ✔️ **Validation** | Apply කළ settings auto-verify |

### 🛡️ ආරක්ෂාව

- **Auto Backup** — Apply කිරීමට **පෙර** සියලු config files backup වේ
- **Rollback Script** — ගැටළුවක් ඇත්නම් `bash rollback.sh` run කළ විට **සියල්ල revert** වේ  
- **VM-Safe** — Unsupported features auto-skip (ring buffer, cpufreq, etc.)
- **RAM-Scaled** — Buffers RAM ප්‍රමාණය අනුව automatically calculate කරයි
- **Validate** — සෑම setting එකක්ම apply කළ පසු verify කරයි

### ⚡ Install කිරීම

```bash
# Upload to your VPS
git clone https://github.com/JaniduXxX/vps-optimizer.git
cd vps-optimizer

# Install (auto-detects amd64 or arm64)
sudo bash install.sh

# Run
sudo vps-optimizer
```

### ↩️ Rollback (ගැටළු ඇත්නම්)

```bash
bash /root/.vps_opt_backup_DATE/rollback.sh
reboot
```

---

## 🌐 English Description

### What is this?

**VPS Kernel Optimizer** is a kernel-level performance and stability tuning tool specifically designed for Linux VPS servers running **3x-ui / VLESS** proxy panels. 
### ✅ What it does

- Tunes **TCP/IP stack** at kernel level for maximum throughput
- Enables **Google BBR** congestion control for better speed & stability
- Raises **file descriptor limits** from 1,024 → **1,000,000**
- Optimizes **network interface** (NIC) with hardware offloading
- Sets **CPU governor** to performance mode
- Hardens **3x-ui / xray systemd service** with auto-restart
- Configures **fast DNS** resolvers (Cloudflare + Google)
- Reduces unnecessary **disk I/O** via journal limits
- **Validates** every setting after applying

### 🛡️ Safety Features

- ✅ Full **config backup** before any changes
- ✅ Auto-generated **rollback script**
- ✅ **VM-safe** — unsupported features are gracefully skipped
- ✅ **RAM-scaled buffers** — adapts to your VPS memory size
- ✅ **Post-apply validation** — verifies settings were applied

### 📋 Requirements

| Requirement | Minimum |
|-------------|---------|
| OS | Ubuntu 20.04+ / Debian 10+ / AlmaLinux 8+ |
| Kernel | 4.x+ (5.x+ recommended for BBR) |
| RAM | 512MB+ |
| Architecture | x86_64 (amd64) or arm64 |
| Access | Root / sudo |

### ⚡ Quick Install

```bash
# Upload to your VPS
git clone https://github.com/JaniduXxX/vps-optimizer.git
cd vps-optimizer

# Install (auto-detects amd64 or arm64)
sudo bash install.sh

# Run
sudo vps-optimizer
```

### 🔄 Rollback

```bash
# Revert all changes
bash /root/.vps_opt_backup_DATE/rollback.sh
reboot
```

---

## 📁 Repository Structure

```
vps-optimizer/
├── 📄 README.md                      # This file
├── ⚙️  main.go                        # Go source code
├── 📦 go.mod                         # Go module
├── 🔧 install.sh                     # Auto-install script
├── 🖥️  vps-optimizer-linux-amd64     # Compiled binary (x86_64)
└── 🖥️  vps-optimizer-linux-arm64     # Compiled binary (ARM64)
```

---

## 🖥️ Screenshots

```
  ╔══════════════════════════════════════════════════════════╗
  ║  VPS Kernel Optimizer        3x-ui / VLESS  v2.0        ║
  ║  Coded by Janidu Emalga  ·  Powered by Anonytec         ║
  ╠══════════════════════════════════════════════════════════╣
  ║  MODULES                                                ║
  ║  ✔ Backup config          ✔ Kernel sysctl               ║
  ║  ✔ BBR + FQ control       ✔ File descriptors            ║
  ║  ✔ NIC tuning             ✔ CPU governor                ║
  ║  ✔ IRQ balance            ▶ 3x-ui hardening             ║
  ║  ○ Swap / memory          ○ HugePages latency           ║
  ║  ○ DNS optimize           ○ Journal limit               ║
  ║  ○ Validate settings                                    ║
  ╠══════════════════════════════════════════════════════════╣
  ║  PROGRESS                                               ║
  ║  [███████████████████░░░░░░░░░░░░░░░░░░░░]  61%         ║
  ╚══════════════════════════════════════════════════════════╝

  ╔══════════════════════════════════════════════════════════╗
  ║              ╔═══╗                                      ║
  ║              ║ ✓ ║   OPTIMIZATION COMPLETE              ║
  ║              ╚═══╝                                      ║
  ║         Anonytec  ·  Janidu Emalga                      ║
  ╠══════════════════════════════════════════════════════════╣
  ║  MODULES: 13     ELAPSED: 4.2s     SUCCESS: 100%        ║
  ║  run: reboot  to apply all changes                      ║
  ╚══════════════════════════════════════════════════════════╝
```

---

## 🔒 Protection & Watermark

Binary ඇතුළේ embed කළ watermark:
```
Author    : Janidu Emalga
Powered by: Anonytec  
Build ID  : AT-[unique hash]
Version   : 2.0
```

Compiled Go binary නිසා:
- Source code කියවිය නොහැකිය
- Easily modify කළ නොහැකිය
- Watermark strip කිරීම ඉතා අමාරුය

---

## 📄 License

```
MIT License — Copyright (c) 2026 Janidu Emalga / Anonytec

Permission is hereby granted, free of charge, to any person obtaining
a copy of this software to use, copy, modify, merge, publish, distribute,
sublicense, and/or sell copies of the Software, subject to the following:

The above copyright notice and this permission notice shall be included
in all copies or substantial portions of the Software.
```

---

## 🤝 Contributing

Pull requests welcome! Issues report කරන්නට:  
📧 GitHub Issues tab use කරන්න.

---

<div align="center">

**Made with ❤️ by [Janidu Emalga](https://github.com/janiduemalga)**  
**Powered by [Anonytec](https://github.com/anonytec)**

⭐ Star this repo if it helped you!

</div>
