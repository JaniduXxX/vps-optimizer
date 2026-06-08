#!/bin/bash
# ╔══════════════════════════════════════════════════════════╗
# ║   Anonytec VPS Optimizer — Installer                    ║
# ║   Coded by Janidu Emalga | Powered by Anonytec          ║
# ╚══════════════════════════════════════════════════════════╝
R='\033[0;31m';G='\033[0;32m';Y='\033[1;33m';C='\033[0;36m';M='\033[0;35m';B='\033[1m';NC='\033[0m'

clear
echo -e "${C}${B}"
cat << 'BANNER'
  ╔══════════════════════════════════════════════════════════╗
  ║   VPS OPTIMIZER — Installer                             ║
  ║   Coded by  : Janidu Emalga                             ║
  ║   Powered by: Anonytec                                  ║
  ╚══════════════════════════════════════════════════════════╝
BANNER
echo -e "${NC}"

[[ $EUID -ne 0 ]] && { echo -e "${R}[✘]${NC} Root required: sudo bash install.sh"; exit 1; }

ARCH=$(uname -m)
case "$ARCH" in
  x86_64)  BIN="vps-optimizer-linux-amd64" ;;
  aarch64) BIN="vps-optimizer-linux-arm64" ;;
  *)       echo -e "${R}[✘]${NC} Unsupported arch: $ARCH"; exit 1 ;;
esac

echo -e "${G}[✔]${NC} Architecture: ${C}$ARCH${NC}"

[[ ! -f "$BIN" ]] && { echo -e "${R}[✘]${NC} Binary not found: $BIN"; exit 1; }

install -m 755 "$BIN" /usr/local/bin/vps-optimizer
echo -e "${G}[✔]${NC} Installed → ${C}/usr/local/bin/vps-optimizer${NC}"
echo ""
echo -e "${Y}⚡ Run:${NC} ${C}sudo vps-optimizer${NC}"
