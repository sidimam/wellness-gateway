package posture

import (
	"fmt"
	"os"
	"runtime"
	"strconv"
	"strings"
)

// Lettura dei fatti del container da /proc, /sys e /etc (solo Linux). Le funzioni Parse* lavorano su testo, così i test
// non dipendono dal sistema su cui girano.

// capNames: nomi delle capability Linux per numero di bit.
var capNames = []string{"CHOWN", "DAC_OVERRIDE", "DAC_READ_SEARCH", "FOWNER", "FSETID", "KILL", "SETGID", "SETUID",
	"SETPCAP", "LINUX_IMMUTABLE", "NET_BIND_SERVICE", "NET_BROADCAST", "NET_ADMIN", "NET_RAW", "IPC_LOCK", "IPC_OWNER",
	"SYS_MODULE", "SYS_RAWIO", "SYS_CHROOT", "SYS_PTRACE", "SYS_PACCT", "SYS_ADMIN", "SYS_BOOT", "SYS_NICE",
	"SYS_RESOURCE", "SYS_TIME", "SYS_TTY_CONFIG", "MKNOD", "LEASE", "AUDIT_WRITE", "AUDIT_CONTROL", "SETFCAP",
	"MAC_OVERRIDE", "MAC_ADMIN", "SYSLOG", "WAKE_ALARM", "BLOCK_SUSPEND", "AUDIT_READ", "PERFMON", "BPF",
	"CHECKPOINT_RESTORE"}

// neededCaps: quelle che servono a entrypoint.sh (chown di /config e su-exec 99:100).
var neededCaps = map[string]bool{"CHOWN": true, "SETUID": true, "SETGID": true}

// ParseProcStatus legge NoNewPrivs e CapBnd da /proc/self/status. capExtra è nil se CapBnd manca.
func ParseProcStatus(text string) (nnp *bool, capExtra []string) {
	for _, line := range strings.Split(text, "\n") {
		k, v, ok := strings.Cut(line, ":")
		if !ok {
			continue
		}
		v = strings.TrimSpace(v)
		switch k {
		case "NoNewPrivs":
			b := v == "1"
			nnp = &b
		case "CapBnd":
			mask, err := strconv.ParseUint(v, 16, 64)
			if err != nil {
				continue
			}
			capExtra = []string{}
			for i := 0; i < 64; i++ {
				if mask&(1<<uint(i)) == 0 {
					continue
				}
				name := fmt.Sprintf("CAP_%d", i)
				if i < len(capNames) {
					name = capNames[i]
				}
				if !neededCaps[name] {
					capExtra = append(capExtra, name)
				}
			}
		}
	}
	return nnp, capExtra
}

// ParseMemLimit: "max" se non c'è limite, altrimenti il limite leggibile. v1 usa un numero enorme per «nessun limite».
func ParseMemLimit(text string) string {
	t := strings.TrimSpace(text)
	if t == "" {
		return ""
	}
	if t == "max" {
		return "max"
	}
	n, err := strconv.ParseUint(t, 10, 64)
	if err != nil {
		return ""
	}
	if n >= 1<<60 {
		return "max"
	}
	switch {
	case n >= 1<<30 && n%(1<<30) == 0:
		return fmt.Sprintf("%d GiB", n>>30)
	default:
		return fmt.Sprintf("%d MiB", n>>20)
	}
}

// ParseAlpine: da "3.24.1" al ramo "3.24".
func ParseAlpine(text string) string {
	parts := strings.Split(strings.TrimSpace(text), ".")
	if len(parts) < 2 {
		return ""
	}
	return parts[0] + "." + parts[1]
}

// ReadSystem riempie i fatti del container leggendo il sistema su cui gira il gateway.
func ReadSystem(f *Facts) {
	f.Linux = runtime.GOOS == "linux"
	f.Root = os.Geteuid() == 0
	if !f.Linux {
		return
	}
	if b, err := os.ReadFile("/proc/self/status"); err == nil {
		f.NoNewPrivs, f.CapExtra = ParseProcStatus(string(b))
	}
	if b, err := os.ReadFile("/sys/fs/cgroup/memory.max"); err == nil {
		f.MemLimit = ParseMemLimit(string(b))
	} else if b, err := os.ReadFile("/sys/fs/cgroup/memory/memory.limit_in_bytes"); err == nil {
		f.MemLimit = ParseMemLimit(string(b))
	}
	if b, err := os.ReadFile("/etc/alpine-release"); err == nil {
		f.Alpine = ParseAlpine(string(b))
	}
}

// FileFact legge esistenza e permessi di un file.
func FileFact(name, path string) File {
	st, err := os.Stat(path)
	if err != nil {
		return File{Name: name}
	}
	return File{Name: name, Mode: st.Mode(), Exists: true}
}
