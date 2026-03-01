// GhostWrite — Fileless Persistence Engine
// ━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━
// Research framework demonstrating 7 fileless persistence techniques
// that survive reboot WITHOUT writing a single file to disk.
//
// Techniques: ADS · WMI Event Sub · COM Hijack · Registry Run Keys
//             Scheduled Tasks · Service DLL · Environment Variables
//
// Author : mazen91111 (parasite911)
// License: MIT — For authorized security research ONLY.

package main

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"strings"
	"time"
)

// ─── ANSI Colors ─────────────────────────────────────────────────────────────
const (
	Red    = "\033[31m"
	Green  = "\033[32m"
	Yellow = "\033[33m"
	Cyan   = "\033[36m"
	Mag    = "\033[35m"
	Bright = "\033[1m"
	Reset  = "\033[0m"
)

// ─── Persistence Technique Definition ─────────────────────────────────────
type PersistenceTechnique struct {
	Name        string
	MitreID     string
	Description string
	Registry    string
	Fileless    bool
	Stealth     int // 1-10
	Survival    string
	Detection   string
	Method      string
}

// ─── 7 Fileless Persistence Techniques ────────────────────────────────────
var Techniques = []PersistenceTechnique{
	{
		Name:        "NTFS Alternate Data Streams (ADS)",
		MitreID:     "T1564.004",
		Description: "Hide payload in ADS of existing legitimate file — invisible to dir/explorer",
		Registry:    "N/A (filesystem metadata)",
		Fileless:    true,
		Stealth:     9,
		Survival:    "Survives reboot, hidden from normal file listing",
		Detection:   "streams.exe, PowerShell Get-Item -Stream, forensic ADS scanner",
		Method:      "echo payload > C:\\Windows\\System32\\notepad.exe:hidden.ps1",
	},
	{
		Name:        "WMI Event Subscription",
		MitreID:     "T1546.003",
		Description: "Permanent WMI event consumer executes payload on system events (boot, login, timer)",
		Registry:    "ROOT\\subscription namespace in WMI repository",
		Fileless:    true,
		Stealth:     8,
		Survival:    "Persists in WMI repository — survives reboot and most AV scans",
		Detection:   "Get-WMIObject __EventConsumer, Autoruns, Sysmon EventID 19-21",
		Method:      "EventFilter + CommandLineEventConsumer + FilterToConsumerBinding",
	},
	{
		Name:        "COM Object Hijacking",
		MitreID:     "T1546.015",
		Description: "Replace legitimate COM InprocServer32 DLL path with payload DLL in HKCU",
		Registry:    "HKCU\\Software\\Classes\\CLSID\\{CLSID}\\InprocServer32",
		Fileless:    true,
		Stealth:     9,
		Survival:    "Triggered every time the hijacked COM object is instantiated",
		Detection:   "Registry diff, COM object enumeration, Autoruns COM tab",
		Method:      "HKCU CLSID override takes priority over HKLM — no admin needed",
	},
	{
		Name:        "Registry Run Key Payload",
		MitreID:     "T1547.001",
		Description: "Store encoded payload directly in registry value — decoded and executed at logon",
		Registry:    "HKCU\\Software\\Microsoft\\Windows\\CurrentVersion\\Run",
		Fileless:    true,
		Stealth:     5,
		Survival:    "Executes every user logon — payload lives in registry only",
		Detection:   "Autoruns, reg query, Sysmon EventID 12/13",
		Method:      "powershell -enc <base64_payload> stored as Run value",
	},
	{
		Name:        "Scheduled Task (COM Handler)",
		MitreID:     "T1053.005",
		Description: "Create scheduled task that triggers COM handler instead of executable",
		Registry:    "C:\\Windows\\System32\\Tasks\\ (XML, but triggers COM not EXE)",
		Fileless:    true,
		Stealth:     7,
		Survival:    "Task Scheduler persists across reboots — COM handler avoids file path",
		Detection:   "schtasks /query, Get-ScheduledTask, Task Scheduler event logs",
		Method:      "Register-ScheduledTask with -ComHandler pointing to hijacked CLSID",
	},
	{
		Name:        "Service DLL (svchost)",
		MitreID:     "T1543.003",
		Description: "Register service that loads payload DLL via svchost.exe — blends with system services",
		Registry:    "HKLM\\SYSTEM\\CurrentControlSet\\Services\\<svc>\\Parameters\\ServiceDll",
		Fileless:    true,
		Stealth:     8,
		Survival:    "Starts as Windows service — high privilege, early boot",
		Detection:   "sc query, service DLL path verification, Process Monitor",
		Method:      "ServiceDll registry value points to payload — svchost loads it",
	},
	{
		Name:        "Environment Variable DLL Injection",
		MitreID:     "T1574.007",
		Description: "Set PATHEXT or COR_PROFILER to force DLL load into every .NET/process launch",
		Registry:    "HKCU\\Environment\\COR_PROFILER / COR_ENABLE_PROFILING",
		Fileless:    true,
		Stealth:     8,
		Survival:    "Every .NET process loads the profiler DLL — system-wide injection",
		Detection:   "Environment variable audit, .NET profiler enumeration",
		Method:      "COR_ENABLE_PROFILING=1 + COR_PROFILER={CLSID} in user environment",
	},
}

// ─── Technique Fingerprint ──────────────────────────────────────────────────
func techniqueFingerprint(t PersistenceTechnique) string {
	data := t.Name + t.MitreID + t.Method
	hash := sha256.Sum256([]byte(data))
	return hex.EncodeToString(hash[:8])
}

// ─── Report Printer ─────────────────────────────────────────────────────────
func printReport() {
	sep := strings.Repeat("━", 72)
	sep2 := strings.Repeat("─", 72)

	fmt.Printf("\n%s%s%s\n", Cyan, sep, Reset)
	fmt.Printf("%s  GhostWrite — Fileless Persistence Engine%s\n", Bright, Reset)
	fmt.Printf("%s  7 techniques that survive reboot without touching disk%s\n", Cyan, sep, Reset)
	fmt.Printf("%s%s%s\n\n", Cyan, sep, Reset)

	for i, t := range Techniques {
		fp := techniqueFingerprint(t)
		stealthBar := strings.Repeat("█", t.Stealth) + strings.Repeat("░", 10-t.Stealth)

		fmt.Printf("  %s┃%s %s#%d  %s%s%s\n", Green, Reset, Bright, i+1, t.Name, Reset, "")
		fmt.Printf("  %s┃%s MITRE: %s%s%s  │  Fingerprint: %s%s%s\n",
			Green, Reset, Mag, t.MitreID, Reset, Cyan, fp, Reset)
		fmt.Printf("  %s┃%s %s\n", Green, Reset, t.Description)
		fmt.Printf("  %s┃%s Stealth: [%s%s%s] %d/10\n",
			Green, Reset, Yellow, stealthBar, Reset, t.Stealth)
		fmt.Printf("  %s┃%s Registry: %s%s%s\n", Green, Reset, Yellow, t.Registry, Reset)
		fmt.Printf("  %s┃%s Survival: %s%s%s\n", Green, Reset, Green, t.Survival, Reset)
		fmt.Printf("  %s┃%s Detection: %s%s%s\n", Green, Reset, Red, t.Detection, Reset)
		fmt.Printf("  %s┃%s Method: %s%s%s\n", Green, Reset, Cyan, t.Method, Reset)
		fmt.Printf("  %s%s%s\n", Cyan, sep2, Reset)
	}
}

func printStealthMatrix() {
	sep2 := strings.Repeat("─", 72)
	fmt.Printf("\n  %s[ STEALTH MATRIX ]%s\n", Bright, Reset)
	fmt.Printf("  %s\n", sep2)
	fmt.Printf("  %-36s %s  %s  %s\n", "Technique", "Stealth", "Admin", "MITRE")
	fmt.Printf("  %s\n", sep2)

	for _, t := range Techniques {
		bar := strings.Repeat("█", t.Stealth) + strings.Repeat("░", 10-t.Stealth)
		admin := "No"
		if t.MitreID == "T1543.003" {
			admin = "Yes"
		}
		adminCol := Green
		if admin == "Yes" {
			adminCol = Red
		}
		fmt.Printf("  %s%-36s%s [%s%s%s] %s%s%s   %s%s%s\n",
			Yellow, t.Name, Reset,
			Yellow, bar, Reset,
			adminCol, admin, Reset,
			Mag, t.MitreID, Reset)
	}
	fmt.Printf("  %s\n", sep2)
}

func printDetectionSummary() {
	sep2 := strings.Repeat("─", 72)
	fmt.Printf("\n  %s[ DETECTION COVERAGE ]%s\n", Bright, Reset)
	fmt.Printf("  %s\n", sep2)

	detections := map[string]int{
		"Autoruns":           0,
		"Sysmon":             0,
		"Registry Audit":     0,
		"WMI Query":          0,
		"Process Monitor":    0,
		"Environment Audit":  0,
		"Forensic Scanner":   0,
	}

	for _, t := range Techniques {
		if strings.Contains(t.Detection, "Autoruns") {
			detections["Autoruns"]++
		}
		if strings.Contains(t.Detection, "Sysmon") {
			detections["Sysmon"]++
		}
		if strings.Contains(t.Detection, "reg") || strings.Contains(t.Detection, "Registry") {
			detections["Registry Audit"]++
		}
		if strings.Contains(t.Detection, "WMI") {
			detections["WMI Query"]++
		}
		if strings.Contains(t.Detection, "Process Monitor") {
			detections["Process Monitor"]++
		}
		if strings.Contains(t.Detection, "Environment") || strings.Contains(t.Detection, "profiler") {
			detections["Environment Audit"]++
		}
		if strings.Contains(t.Detection, "forensic") || strings.Contains(t.Detection, "scanner") || strings.Contains(t.Detection, "streams") {
			detections["Forensic Scanner"]++
		}
	}

	for tool, count := range detections {
		bar := strings.Repeat("█", count) + strings.Repeat("░", 7-count)
		fmt.Printf("    %s%-20s%s [%s%s%s] %d/%d techniques\n",
			Cyan, tool, Reset, Green, bar, Reset, count, len(Techniques))
	}

	fmt.Printf("  %s\n", sep2)

	// MITRE coverage
	fmt.Printf("\n  %s[ MITRE ATT&CK COVERAGE ]%s\n", Bright, Reset)
	seen := map[string]bool{}
	for _, t := range Techniques {
		if !seen[t.MitreID] {
			fmt.Printf("    %s%s%s  %s\n", Mag, t.MitreID, Reset, t.Name)
			seen[t.MitreID] = true
		}
	}
}

func printBanner() {
	fmt.Println(Cyan + `
  ╔══════════════════════════════════════════════════════════════════╗
  ║       GhostWrite — Fileless Persistence Engine (Go)            ║
  ║   ADS · WMI · COM Hijack · Registry · Scheduled Tasks         ║
  ║      Author: mazen91111 (parasite911)  ·  Red Team Research    ║
  ╚══════════════════════════════════════════════════════════════════╝` + Reset)
}

func main() {
	printBanner()

	if len(os.Args) > 1 {
		switch os.Args[1] {
		case "--matrix":
			printStealthMatrix()
			return
		case "--detect":
			printDetectionSummary()
			return
		case "--help":
			fmt.Println("Usage: ghostwrite [--demo|--matrix|--detect]")
			fmt.Println("  --demo     Full persistence techniques report")
			fmt.Println("  --matrix   Stealth comparison matrix")
			fmt.Println("  --detect   Detection coverage analysis")
			return
		}
	}

	// Default: full demo
	fmt.Printf("\n  %s[*] Analyzing 7 fileless persistence techniques...%s\n", Cyan, Reset)
	time.Sleep(300 * time.Millisecond)

	printReport()
	printStealthMatrix()
	printDetectionSummary()

	fmt.Printf("\n  %s[+] GhostWrite analysis complete.%s\n\n", Green, Reset)
}

