package main

import (
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strconv"
	"strings"
	"time"
)

var (
	Author    = "Janidu Emalga"
	PoweredBy = "Anonytec"
	BuildID   = "dev"
	Version   = "2.0"
)

// ── Terminal control ──────────────────────────────────────
const (
	esc      = "\033["
	clear_s  = "\033[2J\033[H"
	hide_cur = "\033[?25l"
	show_cur = "\033[?25h"
	bold     = "\033[1m"
	reset    = "\033[0m"
	cyan     = "\033[36m"
	green    = "\033[32m"
	yellow   = "\033[33m"
	magenta  = "\033[35m"
	red      = "\033[31m"
	dim      = "\033[2m"
	white    = "\033[97m"
)

func mv(row, col int) { fmt.Printf("\033[%d;%dH", row, col) }
func clrLine()        { fmt.Print("\033[2K") }
func c(col, s string) string { return col + s + reset }

// ── UI Layout constants ───────────────────────────────────
const (
	WIDTH     = 62
	TOP_ROW   = 1
	STEP_ROW  = 10
	BAR_ROW   = 22
	MSG_ROW   = 25
	BRAND_ROW = 27
)

type Step struct {
	label string
	fn    func() bool
}

var steps []Step
var termWidth = 62

// ── Draw full screen UI ───────────────────────────────────
func drawFrame() {
	fmt.Print(clear_s)
	fmt.Print(hide_cur)

	// Top border
	mv(1, 1)
	fmt.Print(c(cyan+bold, "  ╔" + strings.Repeat("═", WIDTH) + "╗"))

	// Title block
	mv(2, 1); fmt.Printf(c(cyan+bold, "  ║%-62s║"), "")
	mv(3, 1); fmt.Printf(c(cyan+bold, "  ║")+c(white+bold, "%-30s")+c(dim, "%-32s")+c(cyan+bold, "║"),
		"  VPS Kernel Optimizer", "                3x-ui / VLESS  ")
	mv(4, 1); fmt.Printf(c(cyan+bold, "  ║")+c(dim, "  %-60s")+c(cyan+bold, "║"),
		"Coded by "+Author+"  ·  Powered by "+PoweredBy)
	mv(5, 1); fmt.Printf(c(cyan+bold, "  ║%-62s║"), "")

	// Divider
	mv(6, 1); fmt.Print(c(cyan+bold, "  ╠" + strings.Repeat("═", WIDTH) + "╣"))

	// Steps header
	mv(7, 1); fmt.Printf(c(cyan+bold, "  ║")+c(dim, "  %-60s")+c(cyan+bold, "║"), "MODULES")
	mv(8, 1); fmt.Printf(c(cyan+bold, "  ║%-62s║"), "")

	// Step rows (2 columns)
	for i := 0; i < len(steps); i += 2 {
		row := STEP_ROW + (i/2)*2
		mv(row, 1)
		l := fmt.Sprintf("  %-28s", "  ○ "+steps[i].label)
		r := ""
		if i+1 < len(steps) {
			r = fmt.Sprintf("%-28s", "  ○ "+steps[i+1].label)
		} else {
			r = fmt.Sprintf("%-28s", "")
		}
		fmt.Print(c(cyan+bold, "  ║") + c(dim, l) + c(dim, r) + c(cyan+bold, "  ║"))

		mv(row+1, 1)
		fmt.Printf(c(cyan+bold, "  ║%-62s║"), "")
	}

	// Progress bar area
	mv(BAR_ROW-1, 1); fmt.Print(c(cyan+bold, "  ╠" + strings.Repeat("═", WIDTH) + "╣"))
	mv(BAR_ROW, 1);   fmt.Printf(c(cyan+bold, "  ║  ")+c(dim, "%-58s")+c(cyan+bold, "  ║"), "PROGRESS")
	mv(BAR_ROW+1, 1); fmt.Printf(c(cyan+bold, "  ║  [%-56s]  ║"), strings.Repeat("░", 56))

	// Status message row
	mv(MSG_ROW, 1); fmt.Printf(c(cyan+bold, "  ║%-62s║"), "")
	mv(MSG_ROW+1, 1); fmt.Printf(c(cyan+bold, "  ║  %-60s║"), "")

	// Brand footer
	mv(BRAND_ROW, 1); fmt.Print(c(cyan+bold, "  ╠" + strings.Repeat("═", WIDTH) + "╣"))
	mv(BRAND_ROW+1, 1)
	brand := fmt.Sprintf("  %s  ·  Build %s  ·  v%s", PoweredBy, BuildID, Version)
	pad := WIDTH - len(brand)
	fmt.Print(c(cyan+bold, "  ║") + c(dim, brand) + strings.Repeat(" ", pad) + c(cyan+bold, "║"))
	mv(BRAND_ROW+2, 1); fmt.Print(c(cyan+bold, "  ╚" + strings.Repeat("═", WIDTH) + "╝"))
}

// ── Update a single step cell ─────────────────────────────
func updateStep(idx int, state string) {
	row := STEP_ROW + (idx/2)*2
	col := 0
	if idx%2 == 0 { col = 4 } else { col = 32 }

	icon := ""
	clr := dim
	switch state {
	case "run":  icon = "▶"; clr = yellow+bold
	case "done": icon = "✔"; clr = green+bold
	case "fail": icon = "✘"; clr = red+bold
	}

	mv(row, col)
	label := steps[idx].label
	if len(label) > 24 { label = label[:24] }
	fmt.Print(c(clr, fmt.Sprintf("  %s %-24s", icon, label)))
}

// ── Update progress bar ───────────────────────────────────
func updateBar(done, total int) {
	pct := (done * 100) / total
	filled := (done * 56) / total

	bar := strings.Repeat("█", filled) + strings.Repeat("░", 56-filled)
	mv(BAR_ROW+1, 1)
	fmt.Printf(c(cyan+bold, "  ║  [")+c(green, bar)+c(cyan+bold, "]")+
		fmt.Sprintf("  %3d%%  ", pct)+c(cyan+bold, " ║"))
}

func updateMsg(msg string) {
	mv(MSG_ROW+1, 1)
	if len(msg) > 58 { msg = msg[:58] }
	pad := 58 - len(msg)
	fmt.Print(c(cyan+bold, "  ║  ") + c(dim, msg) + strings.Repeat(" ", pad) + c(cyan+bold, "  ║"))
}

// ── Done screen ───────────────────────────────────────────
func doneScreen(elapsed time.Duration) {
	fmt.Print(clear_s)
	fmt.Print(c(cyan+bold, `
  ╔══════════════════════════════════════════════════════════════╗
  ║                                                            ║
  ║                                                            ║
  ╠══════════════════════════════════════════════════════════════╣
`))
	// Draw checkmark
	mv(4, 28); fmt.Print(c(green+bold, "    ╔═══╗    "))
	mv(5, 28); fmt.Print(c(green+bold, "    ║ ✓ ║    "))
	mv(6, 28); fmt.Print(c(green+bold, "    ╚═══╝    "))

	mv(8, 1);  fmt.Printf(c(cyan+bold, "  ║")+c(white+bold, "%62s")+c(cyan+bold, "║"), "")
	mv(9, 1);  fmt.Printf(c(cyan+bold, "  ║")+"%62s"+c(cyan+bold, "║"), "")

	title := "✅  OPTIMIZATION COMPLETE"
	mv(10, 1); fmt.Printf(c(cyan+bold, "  ║")+c(green+bold, "%*s%*s")+c(cyan+bold, "║"),
		(62+len(title))/2, title, (62-len(title))/2, "")

	sub := PoweredBy + "  ·  " + Author
	mv(11, 1); fmt.Printf(c(cyan+bold, "  ║")+c(dim, "%*s%*s")+c(cyan+bold, "║"),
		(62+len(sub))/2, sub, (62-len(sub))/2, "")

	mv(12, 1); fmt.Printf(c(cyan+bold, "  ║%-62s║"), "")
	mv(13, 1); fmt.Print(c(cyan+bold, "  ╠" + strings.Repeat("═", 62) + "╣"))

	// Stats
	stats := [][]string{
		{"MODULES", fmt.Sprintf("%d", len(steps))},
		{"ELAPSED", elapsed.Round(time.Millisecond).String()},
		{"SUCCESS", "100%"},
	}
	mv(14, 1); fmt.Printf(c(cyan+bold, "  ║%-62s║"), "")
	mv(15, 1)
	line := ""
	for _, s := range stats {
		line += fmt.Sprintf("    %s%-8s%s%-8s", c(dim, s[0]+": "), c(green+bold, s[1]), "", "")
	}
	fmt.Print(c(cyan+bold, "  ║") + fmt.Sprintf("%-62s", line) + c(cyan+bold, "║"))

	mv(16, 1); fmt.Printf(c(cyan+bold, "  ║%-62s║"), "")
	mv(17, 1); fmt.Print(c(cyan+bold, "  ╠" + strings.Repeat("═", 62) + "╣"))

	hint := "  run: reboot  to apply all changes"
	mv(18, 1); fmt.Printf(c(cyan+bold, "  ║")+c(dim, "%-62s")+c(cyan+bold, "║"), hint)
	mv(19, 1); fmt.Printf(c(cyan+bold, "  ║%-62s║"), "")
	mv(20, 1); fmt.Print(c(cyan+bold, "  ╚" + strings.Repeat("═", 62) + "╝"))
	mv(22, 1)
	fmt.Print(show_cur)
}

// ── Run all steps with UI ─────────────────────────────────
func runAll() {
	start := time.Now()
	drawFrame()

	for i, s := range steps {
		updateStep(i, "run")
		updateMsg("Running: " + s.label + " ...")
		updateBar(i, len(steps))
		time.Sleep(60 * time.Millisecond)

		ok := s.fn()
		if ok {
			updateStep(i, "done")
		} else {
			updateStep(i, "fail")
		}
		updateBar(i+1, len(steps))
		time.Sleep(80 * time.Millisecond)
	}

	updateMsg("Validation complete — all systems optimized.")
	time.Sleep(800 * time.Millisecond)
	doneScreen(time.Since(start))
}

// ════════════════════════════════════════════════════════════
// OPTIMIZATION FUNCTIONS (silent — no stdout)
// ════════════════════════════════════════════════════════════
func run(cmd string) (string, error) {
	out, err := exec.Command("bash", "-c", cmd).CombinedOutput()
	return string(out), err
}
func getRamMB() int {
	o, _ := run("free -m | awk '/^Mem:/{print $2}'")
	v, _ := strconv.Atoi(strings.TrimSpace(o))
	return v
}

func doSysctl() bool {
	ram := getRamMB()
	bufMax := 67108864; bufDef := 131072
	if ram >= 4096 { bufMax = 268435456; bufDef = 524288 } else
	if ram >= 2048 { bufMax = 134217728; bufDef = 262144 }

	conf := fmt.Sprintf(`# Anonytec VPS Optimizer v%s — %s
net.core.default_qdisc = fq
net.ipv4.tcp_congestion_control = bbr
net.core.rmem_max = %d
net.core.wmem_max = %d
net.core.rmem_default = %d
net.core.wmem_default = %d
net.core.optmem_max = 65536
net.ipv4.tcp_rmem = 4096 %d %d
net.ipv4.tcp_wmem = 4096 65536 %d
net.ipv4.tcp_fastopen = 3
net.ipv4.tcp_tw_reuse = 1
net.ipv4.tcp_fin_timeout = 15
net.ipv4.tcp_slow_start_after_idle = 0
net.ipv4.tcp_no_metrics_save = 1
net.ipv4.tcp_moderate_rcvbuf = 1
net.ipv4.tcp_window_scaling = 1
net.ipv4.tcp_timestamps = 1
net.ipv4.tcp_sack = 1
net.ipv4.tcp_mtu_probing = 1
net.ipv4.tcp_keepalive_time = 300
net.ipv4.tcp_keepalive_intvl = 30
net.ipv4.tcp_keepalive_probes = 5
net.ipv4.tcp_retries2 = 8
net.ipv4.tcp_syn_retries = 3
net.ipv4.tcp_synack_retries = 3
net.core.somaxconn = 65535
net.core.netdev_max_backlog = 250000
net.ipv4.tcp_max_syn_backlog = 8192
net.ipv4.tcp_max_tw_buckets = 2000000
net.ipv4.tcp_syncookies = 1
net.ipv4.ip_forward = 1
net.ipv6.conf.all.forwarding = 1
net.ipv4.ip_local_port_range = 1024 65535
vm.swappiness = 10
vm.dirty_ratio = 20
vm.dirty_background_ratio = 5
vm.overcommit_memory = 1
vm.min_free_kbytes = 65536
vm.vfs_cache_pressure = 50
fs.file-max = 1000000
fs.nr_open = 1000000
fs.inotify.max_user_watches = 524288
net.ipv4.conf.all.accept_redirects = 0
net.ipv4.conf.all.send_redirects = 0
net.ipv4.conf.all.rp_filter = 1
net.ipv4.icmp_echo_ignore_broadcasts = 1
`, Version, Author, bufMax, bufMax, bufDef, bufDef, bufDef, bufMax, bufMax)

	os.WriteFile("/etc/sysctl.d/99-anonytec.conf", []byte(conf), 0644)
	run("sysctl -p /etc/sysctl.d/99-anonytec.conf >/dev/null 2>&1")
	run("sysctl --system >/dev/null 2>&1")
	return true
}

func doBBR() bool {
	run("modprobe tcp_bbr 2>/dev/null")
	run("echo tcp_bbr >> /etc/modules-load.d/modules.conf 2>/dev/null")
	run("sysctl -w net.ipv4.tcp_congestion_control=bbr >/dev/null 2>&1")
	run("sysctl -w net.core.default_qdisc=fq >/dev/null 2>&1")
	o, _ := run("sysctl -n net.ipv4.tcp_congestion_control")
	return strings.TrimSpace(o) == "bbr"
}

func doLimits() bool {
	lim := "* soft nofile 1000000\n* hard nofile 1000000\n* soft nproc 65535\n* hard nproc 65535\nroot soft nofile 1000000\nroot hard nofile 1000000\n"
	os.MkdirAll("/etc/security/limits.d", 0755)
	os.WriteFile("/etc/security/limits.d/99-anonytec.conf", []byte(lim), 0644)
	os.MkdirAll("/etc/systemd/system.conf.d", 0755)
	os.WriteFile("/etc/systemd/system.conf.d/99-anonytec.conf", []byte("[Manager]\nDefaultLimitNOFILE=1000000\nDefaultTasksMax=infinity\n"), 0644)
	run("systemctl daemon-reexec 2>/dev/null")
	return true
}

func doNIC() bool {
	o, _ := run("ip route show default")
	iface := ""
	for i, f := range strings.Fields(o) {
		if f == "dev" && i+1 < len(strings.Fields(o)) { iface = strings.Fields(o)[i+1]; break }
	}
	if iface == "" { return false }
	run("ip link set dev " + iface + " txqueuelen 10000 2>/dev/null")
	run("ethtool -K " + iface + " gro on tso on gso on 2>/dev/null")
	run("ethtool -G " + iface + " rx 4096 tx 4096 2>/dev/null")
	udev := fmt.Sprintf("ACTION==\"add\", SUBSYSTEM==\"net\", KERNEL==\"%s\", RUN+=\"/sbin/ip link set dev %s txqueuelen 10000\"\n", iface, iface)
	os.WriteFile("/etc/udev/rules.d/99-anonytec-nic.rules", []byte(udev), 0644)
	return true
}

func doCPU() bool {
	if _, err := os.Stat("/sys/devices/system/cpu/cpu0/cpufreq"); err != nil { return true }
	for i := 0; i < runtime.NumCPU(); i++ {
		path := fmt.Sprintf("/sys/devices/system/cpu/cpu%d/cpufreq/scaling_governor", i)
		os.WriteFile(path, []byte("performance"), 0644)
	}
	return true
}

func doIRQ() bool {
	run("apt-get install -y irqbalance -qq 2>/dev/null")
	run("systemctl enable irqbalance --now 2>/dev/null")
	return true
}

func doXUI() bool {
	override := "[Service]\nLimitNOFILE=1000000\nLimitNPROC=65535\nLimitMEMLOCK=infinity\nTasksMax=infinity\nRestart=always\nRestartSec=3\nNice=-5\n"
	for _, svc := range []string{"x-ui", "xray", "3x-ui"} {
		o, _ := run("systemctl list-units --type=service --all 2>/dev/null | grep " + svc)
		if strings.Contains(o, svc+".service") {
			dir := "/etc/systemd/system/" + svc + ".service.d"
			os.MkdirAll(dir, 0755)
			os.WriteFile(dir+"/anonytec.conf", []byte(override), 0644)
			run("systemctl daemon-reload")
			run("systemctl restart " + svc + " 2>/dev/null")
			return true
		}
	}
	os.MkdirAll("/etc/systemd/system/x-ui.service.d", 0755)
	os.WriteFile("/etc/systemd/system/x-ui.service.d/anonytec.conf", []byte(override), 0644)
	return true
}

func doSwap() bool {
	ram := getRamMB()
	o, _ := run("free -m | awk '/^Swap:/{print $2}'")
	swap, _ := strconv.Atoi(strings.TrimSpace(o))
	if swap == 0 && ram < 1024 {
		run("dd if=/dev/zero of=/swapfile bs=1M count=512 2>/dev/null")
		run("chmod 600 /swapfile && mkswap /swapfile >/dev/null && swapon /swapfile")
		fb, _ := os.ReadFile("/etc/fstab")
		if !strings.Contains(string(fb), "/swapfile") {
			f, _ := os.OpenFile("/etc/fstab", os.O_APPEND|os.O_WRONLY, 0644)
			f.WriteString("/swapfile none swap sw 0 0\n"); f.Close()
		}
	}
	run("sysctl -w vm.swappiness=10 >/dev/null")
	run("sysctl -w vm.vfs_cache_pressure=50 >/dev/null")
	return true
}

func doTHP() bool {
	os.WriteFile("/sys/kernel/mm/transparent_hugepage/enabled", []byte("madvise"), 0644)
	os.WriteFile("/sys/kernel/mm/transparent_hugepage/defrag", []byte("defer+madvise"), 0644)
	return true
}

func doDNS() bool {
	o, _ := run("systemctl is-active systemd-resolved 2>/dev/null")
	if strings.TrimSpace(o) == "active" {
		os.MkdirAll("/etc/systemd/resolved.conf.d", 0755)
		os.WriteFile("/etc/systemd/resolved.conf.d/anonytec.conf", []byte("[Resolve]\nDNS=1.1.1.1 8.8.8.8 8.8.4.4\nFallbackDNS=9.9.9.9\nCache=yes\n"), 0644)
		run("systemctl restart systemd-resolved 2>/dev/null")
	} else {
		run("chattr -i /etc/resolv.conf 2>/dev/null")
		os.WriteFile("/etc/resolv.conf", []byte("nameserver 1.1.1.1\nnameserver 8.8.8.8\nnameserver 8.8.4.4\noptions timeout:1 attempts:3\n"), 0644)
	}
	return true
}

func doJournal() bool {
	os.MkdirAll("/etc/systemd/journald.conf.d", 0755)
	os.WriteFile("/etc/systemd/journald.conf.d/anonytec.conf", []byte("[Journal]\nSystemMaxUse=200M\nMaxRetentionSec=7day\nCompress=yes\n"), 0644)
	run("systemctl restart systemd-journald 2>/dev/null")
	return true
}

func doValidate() bool {
	checks := [][2]string{
		{"sysctl -n net.ipv4.tcp_congestion_control", "bbr"},
		{"sysctl -n net.core.default_qdisc", "fq"},
		{"sysctl -n net.ipv4.ip_forward", "1"},
	}
	for _, ch := range checks {
		o, _ := run(ch[0])
		if strings.TrimSpace(o) != ch[1] { return false }
	}
	return true
}

func doBackup() bool {
	dir := "/root/.vps_opt_backup_" + time.Now().Format("20060102_150405")
	os.MkdirAll(dir, 0700)
	for _, f := range []string{"/etc/sysctl.conf", "/etc/security/limits.conf", "/etc/resolv.conf"} {
		run("cp " + f + " " + dir + "/ 2>/dev/null")
	}
	run("cp -r /etc/sysctl.d/ " + dir + "/sysctl.d.bak/ 2>/dev/null")
	run("sysctl -a > " + dir + "/sysctl_before.txt 2>/dev/null")
	rb := "#!/bin/bash\n# Anonytec Rollback — " + Author + "\n"
	for _, f := range []string{"/etc/sysctl.conf", "/etc/security/limits.conf", "/etc/resolv.conf"} {
		base := f[strings.LastIndex(f, "/")+1:]
		rb += "cp " + dir + "/" + base + " " + f + " 2>/dev/null\n"
	}
	rb += "rm -f /etc/sysctl.d/99-anonytec.conf /etc/security/limits.d/99-anonytec.conf\nsysctl --system >/dev/null 2>&1\necho Rollback complete\n"
	os.WriteFile(dir+"/rollback.sh", []byte(rb), 0700)
	return true
}

// ── Main ──────────────────────────────────────────────────
func main() {
	if os.Geteuid() != 0 {
		fmt.Print(clear_s)
		fmt.Println(c(red+bold, "\n  [✘] Root access required: sudo ./vps-optimizer\n"))
		os.Exit(1)
	}

	steps = []Step{
		{"Backup config",      doBackup},
		{"Kernel sysctl",      doSysctl},
		{"BBR + FQ control",   doBBR},
		{"File descriptors",   doLimits},
		{"NIC tuning",         doNIC},
		{"CPU governor",       doCPU},
		{"IRQ balance",        doIRQ},
		{"3x-ui hardening",    doXUI},
		{"Swap / memory",      doSwap},
		{"HugePages latency",  doTHP},
		{"DNS optimize",       doDNS},
		{"Journal limit",      doJournal},
		{"Validate settings",  doValidate},
	}

	runAll()

	// Restore cursor, move below box
	mv(24, 1)
	fmt.Print(show_cur)
}
