package platform

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

// OS identifies a target operating system family.
type OS string

const (
	OSLinux   OS = "linux"
	OSDarwin  OS = "darwin"
	OSWindows OS = "windows"
	OSUnknown OS = "unknown"
)

// PackageManager identifies a supported system package manager.
type PackageManager string

const (
	PMApt    PackageManager = "apt"
	PMDnf    PackageManager = "dnf"
	PMYum    PackageManager = "yum"
	PMPacman PackageManager = "pacman"
	PMApk    PackageManager = "apk"
	PMZypper PackageManager = "zypper"
	PMBrew   PackageManager = "brew"
	PMWinget PackageManager = "winget"
	PMChoco  PackageManager = "choco"
	PMScoop  PackageManager = "scoop"
	PMNone   PackageManager = "none"
)

// Action represents a package lifecycle operation.
type Action string

const (
	ActionInstall   Action = "install"
	ActionUpdate    Action = "update"
	ActionUninstall Action = "uninstall"
)

// Env describes the runtime OS, architecture, package manager, and paths.
type Env struct {
	OS             OS
	Arch           string
	PackageManager PackageManager
	IsWSL          bool
	IsRoot         bool
	HomeDir        string
	ConfigDir      string
	HasSystemd     bool
	LookPath       func(string) (string, error)
	Stat           func(string) (os.FileInfo, error)
}

// Detect inspects the current system environment.
func Detect() Env {
	home, _ := os.UserHomeDir()
	env := Env{
		OS:       normalizeOS(runtime.GOOS),
		Arch:     runtime.GOARCH,
		IsRoot:   isRoot(),
		HomeDir:  home,
		LookPath: exec.LookPath,
		Stat:     os.Stat,
	}
	env.ConfigDir = resolveConfigDir(env)
	if env.OS == OSLinux {
		env.IsWSL = detectWSL()
		if _, err := os.Stat("/run/systemd/system"); err == nil {
			env.HasSystemd = true
		}
	}
	env.PackageManager = detectPackageManager(env)
	return env
}

func normalizeOS(goos string) OS {
	switch goos {
	case "linux":
		return OSLinux
	case "darwin":
		return OSDarwin
	case "windows":
		return OSWindows
	default:
		return OSUnknown
	}
}

func resolveConfigDir(env Env) string {
	switch env.OS {
	case OSWindows:
		if appData := os.Getenv("APPDATA"); appData != "" {
			return appData
		}
		if env.HomeDir != "" {
			return filepath.Join(env.HomeDir, "AppData", "Roaming")
		}
	default:
		if xdg := os.Getenv("XDG_CONFIG_HOME"); xdg != "" {
			return xdg
		}
		if env.HomeDir != "" {
			return filepath.Join(env.HomeDir, ".config")
		}
	}
	return ""
}

func detectWSL() bool {
	if os.Getenv("WSL_DISTRO_NAME") != "" || os.Getenv("WSL_INTEROP") != "" {
		return true
	}
	data, err := os.ReadFile("/proc/version")
	if err != nil {
		return false
	}
	lower := strings.ToLower(string(data))
	return strings.Contains(lower, "microsoft") || strings.Contains(lower, "wsl")
}

func detectPackageManager(env Env) PackageManager {
	look := env.LookPath
	if look == nil {
		look = exec.LookPath
	}
	has := func(bins ...string) bool {
		for _, b := range bins {
			if _, err := look(b); err == nil {
				return true
			}
		}
		return false
	}

	switch env.OS {
	case OSDarwin:
		if has("brew") {
			return PMBrew
		}
	case OSLinux:
		switch {
		case has("apt-get", "apt"):
			return PMApt
		case has("dnf"):
			return PMDnf
		case has("yum"):
			return PMYum
		case has("pacman"):
			return PMPacman
		case has("apk"):
			return PMApk
		case has("zypper"):
			return PMZypper
		}
	case OSWindows:
		switch {
		case has("winget"):
			return PMWinget
		case has("choco"):
			return PMChoco
		case has("scoop"):
			return PMScoop
		}
	}
	return PMNone
}

// ExpandPath replaces a leading "~" or "~/" with env.HomeDir.
func ExpandPath(env Env, p string) string {
	if p == "" {
		return ""
	}
	if p == "~" && env.HomeDir != "" {
		return env.HomeDir
	}
	if (strings.HasPrefix(p, "~/") || strings.HasPrefix(p, `~\`)) && env.HomeDir != "" {
		return filepath.Join(env.HomeDir, p[2:])
	}
	return p
}

// ExtraBinDirs returns common user-space tool directories that may not yet be in PATH.
func ExtraBinDirs(env Env) []string {
	var dirs []string
	add := func(parts ...string) {
		if len(parts) == 0 || parts[0] == "" {
			return
		}
		dirs = append(dirs, filepath.Join(parts...))
	}

	switch env.OS {
	case OSWindows:
		if env.HomeDir != "" {
			add(env.HomeDir, ".local", "bin")
			add(env.HomeDir, "go", "bin")
			add(env.HomeDir, ".cargo", "bin")
			add(env.HomeDir, ".bun", "bin")
			add(env.HomeDir, "scoop", "shims")
			add(env.HomeDir, "AppData", "Roaming", "npm")
			add(env.HomeDir, "AppData", "Local", "Microsoft", "WinGet", "Links")
			add(env.HomeDir, "AppData", "Local", "Programs", "Zed")
		}
	default:
		if env.HomeDir != "" {
			add(env.HomeDir, ".local", "bin")
			add(env.HomeDir, "go", "bin")
			add(env.HomeDir, ".cargo", "bin")
			add(env.HomeDir, ".bun", "bin")
			add(env.HomeDir, ".claude", "local")
			add(env.HomeDir, ".opencode", "bin")
		}
		if env.OS == OSDarwin {
			dirs = append(dirs, "/opt/homebrew/bin", "/opt/homebrew/sbin")
		}
		dirs = append(dirs, "/usr/local/bin", "/usr/local/go/bin")
	}

	// Deduplicate while preserving order.
	seen := make(map[string]struct{}, len(dirs))
	out := make([]string, 0, len(dirs))
	for _, d := range dirs {
		if _, ok := seen[d]; ok {
			continue
		}
		seen[d] = struct{}{}
		out = append(out, d)
	}
	return out
}

// FindBinary locates a binary on PATH or in ExtraBinDirs.
func FindBinary(env Env, bin string) (string, bool) {
	if bin == "" {
		return "", false
	}
	look := env.LookPath
	if look == nil {
		look = exec.LookPath
	}
	stat := env.Stat
	if stat == nil {
		stat = os.Stat
	}

	if p, err := look(bin); err == nil {
		return p, true
	}

	candidates := []string{bin}
	if env.OS == OSWindows && !strings.HasSuffix(strings.ToLower(bin), ".exe") &&
		!strings.HasSuffix(strings.ToLower(bin), ".cmd") &&
		!strings.HasSuffix(strings.ToLower(bin), ".bat") {
		candidates = append([]string{bin + ".exe", bin + ".cmd"}, candidates...)
	}

	for _, dir := range ExtraBinDirs(env) {
		for _, name := range candidates {
			candidate := filepath.Join(dir, name)
			info, err := stat(candidate)
			if err == nil && !info.IsDir() {
				return candidate, true
			}
		}
	}
	return "", false
}

// MissingBinDirsInPath returns existing ExtraBinDirs that are absent from currentPath.
func MissingBinDirsInPath(env Env, currentPath string) []string {
	stat := env.Stat
	if stat == nil {
		stat = os.Stat
	}
	sep := string(os.PathListSeparator)
	if env.OS == OSWindows {
		sep = ";"
	} else {
		sep = ":"
	}
	inPath := make(map[string]struct{})
	for _, entry := range strings.Split(currentPath, sep) {
		cleaned := filepath.Clean(entry)
		if entry != "" {
			inPath[cleaned] = struct{}{}
		}
	}
	var missing []string
	for _, dir := range ExtraBinDirs(env) {
		cleaned := filepath.Clean(dir)
		if _, ok := inPath[cleaned]; ok {
			continue
		}
		if info, err := stat(dir); err == nil && info.IsDir() {
			missing = append(missing, dir)
		}
	}
	return missing
}

// AugmentedPath prepends existing ExtraBinDirs missing from currentPath.
func AugmentedPath(env Env, currentPath string) string {
	missing := MissingBinDirsInPath(env, currentPath)
	if len(missing) == 0 {
		return currentPath
	}
	sep := ":"
	if env.OS == OSWindows {
		sep = ";"
	}
	if currentPath == "" {
		return strings.Join(missing, sep)
	}
	return strings.Join(missing, sep) + sep + currentPath
}

// PMPreInstallCommand returns a cache-refresh command for package managers that require it.
func PMPreInstallCommand(env Env) string {
	if env.PackageManager == PMApt {
		return sudoPrefix(env) + "apt-get update"
	}
	return ""
}

func sudoPrefix(env Env) string {
	if env.IsRoot || env.OS == OSWindows {
		return ""
	}
	return "sudo "
}

// PMCommand constructs a package manager command for the given action and package argument.
// For Homebrew casks, pkg may contain "--cask <name>" and is preserved without extra quoting.
func PMCommand(env Env, action Action, pkg string) (string, error) {
	pkg = strings.TrimSpace(pkg)
	if pkg == "" {
		return "", fmt.Errorf("empty package name for %s", env.PackageManager)
	}
	sudo := sudoPrefix(env)

	switch env.PackageManager {
	case PMApt:
		switch action {
		case ActionInstall:
			return fmt.Sprintf("%sapt-get install -y %s", sudo, pkg), nil
		case ActionUpdate:
			return fmt.Sprintf("%sapt-get install --only-upgrade -y %s", sudo, pkg), nil
		case ActionUninstall:
			return fmt.Sprintf("%sapt-get remove -y %s", sudo, pkg), nil
		}
	case PMDnf:
		switch action {
		case ActionInstall:
			return fmt.Sprintf("%sdnf install -y %s", sudo, pkg), nil
		case ActionUpdate:
			return fmt.Sprintf("%sdnf upgrade -y %s", sudo, pkg), nil
		case ActionUninstall:
			return fmt.Sprintf("%sdnf remove -y %s", sudo, pkg), nil
		}
	case PMYum:
		switch action {
		case ActionInstall:
			return fmt.Sprintf("%syum install -y %s", sudo, pkg), nil
		case ActionUpdate:
			return fmt.Sprintf("%syum update -y %s", sudo, pkg), nil
		case ActionUninstall:
			return fmt.Sprintf("%syum remove -y %s", sudo, pkg), nil
		}
	case PMPacman:
		switch action {
		case ActionInstall:
			return fmt.Sprintf("%spacman -S --noconfirm --needed %s", sudo, pkg), nil
		case ActionUpdate:
			return fmt.Sprintf("%spacman -S --noconfirm %s", sudo, pkg), nil
		case ActionUninstall:
			return fmt.Sprintf("%spacman -R --noconfirm %s", sudo, pkg), nil
		}
	case PMApk:
		switch action {
		case ActionInstall:
			return fmt.Sprintf("%sapk add %s", sudo, pkg), nil
		case ActionUpdate:
			return fmt.Sprintf("%sapk upgrade %s", sudo, pkg), nil
		case ActionUninstall:
			return fmt.Sprintf("%sapk del %s", sudo, pkg), nil
		}
	case PMZypper:
		switch action {
		case ActionInstall:
			return fmt.Sprintf("%szypper --non-interactive install %s", sudo, pkg), nil
		case ActionUpdate:
			return fmt.Sprintf("%szypper --non-interactive update %s", sudo, pkg), nil
		case ActionUninstall:
			return fmt.Sprintf("%szypper --non-interactive remove %s", sudo, pkg), nil
		}
	case PMBrew:
		switch action {
		case ActionInstall:
			return fmt.Sprintf("brew install %s", pkg), nil
		case ActionUpdate:
			return fmt.Sprintf("brew upgrade %s", pkg), nil
		case ActionUninstall:
			return fmt.Sprintf("brew uninstall %s", pkg), nil
		}
	case PMWinget:
		switch action {
		case ActionInstall:
			return fmt.Sprintf("winget install --exact --id %s --accept-package-agreements --accept-source-agreements", pkg), nil
		case ActionUpdate:
			return fmt.Sprintf("winget upgrade --exact --id %s --accept-package-agreements --accept-source-agreements", pkg), nil
		case ActionUninstall:
			return fmt.Sprintf("winget uninstall --exact --id %s", pkg), nil
		}
	case PMChoco:
		switch action {
		case ActionInstall:
			return fmt.Sprintf("choco install %s -y", pkg), nil
		case ActionUpdate:
			return fmt.Sprintf("choco upgrade %s -y", pkg), nil
		case ActionUninstall:
			return fmt.Sprintf("choco uninstall %s -y", pkg), nil
		}
	case PMScoop:
		switch action {
		case ActionInstall:
			return fmt.Sprintf("scoop install %s", pkg), nil
		case ActionUpdate:
			return fmt.Sprintf("scoop update %s", pkg), nil
		case ActionUninstall:
			return fmt.Sprintf("scoop uninstall %s", pkg), nil
		}
	case PMNone:
		return "", fmt.Errorf("no supported package manager detected on %s", env.OS)
	default:
		return "", fmt.Errorf("unsupported package manager: %s", env.PackageManager)
	}

	return "", fmt.Errorf("unsupported action %q for package manager %s", action, env.PackageManager)
}
