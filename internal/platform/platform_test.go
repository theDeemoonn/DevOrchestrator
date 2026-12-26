package platform

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

func TestPMCommandAllManagers(t *testing.T) {
	tests := []struct {
		name    string
		env     Env
		action  Action
		pkg     string
		want    string
		wantErr bool
	}{
		{
			name:   "apt install non-root",
			env:    Env{OS: OSLinux, PackageManager: PMApt, IsRoot: false},
			action: ActionInstall,
			pkg:    "ripgrep",
			want:   "sudo apt-get install -y ripgrep",
		},
		{
			name:   "apt install root",
			env:    Env{OS: OSLinux, PackageManager: PMApt, IsRoot: true},
			action: ActionInstall,
			pkg:    "ripgrep",
			want:   "apt-get install -y ripgrep",
		},
		{
			name:   "apt update",
			env:    Env{OS: OSLinux, PackageManager: PMApt, IsRoot: false},
			action: ActionUpdate,
			pkg:    "git",
			want:   "sudo apt-get install --only-upgrade -y git",
		},
		{
			name:   "apt uninstall",
			env:    Env{OS: OSLinux, PackageManager: PMApt, IsRoot: true},
			action: ActionUninstall,
			pkg:    "git",
			want:   "apt-get remove -y git",
		},
		{
			name:   "dnf install",
			env:    Env{OS: OSLinux, PackageManager: PMDnf},
			action: ActionInstall,
			pkg:    "neovim",
			want:   "sudo dnf install -y neovim",
		},
		{
			name:   "dnf update",
			env:    Env{OS: OSLinux, PackageManager: PMDnf, IsRoot: true},
			action: ActionUpdate,
			pkg:    "neovim",
			want:   "dnf upgrade -y neovim",
		},
		{
			name:   "dnf uninstall",
			env:    Env{OS: OSLinux, PackageManager: PMDnf},
			action: ActionUninstall,
			pkg:    "neovim",
			want:   "sudo dnf remove -y neovim",
		},
		{
			name:   "yum install",
			env:    Env{OS: OSLinux, PackageManager: PMYum},
			action: ActionInstall,
			pkg:    "curl",
			want:   "sudo yum install -y curl",
		},
		{
			name:   "yum update",
			env:    Env{OS: OSLinux, PackageManager: PMYum},
			action: ActionUpdate,
			pkg:    "curl",
			want:   "sudo yum update -y curl",
		},
		{
			name:   "yum uninstall",
			env:    Env{OS: OSLinux, PackageManager: PMYum},
			action: ActionUninstall,
			pkg:    "curl",
			want:   "sudo yum remove -y curl",
		},
		{
			name:   "pacman install",
			env:    Env{OS: OSLinux, PackageManager: PMPacman},
			action: ActionInstall,
			pkg:    "ghostty",
			want:   "sudo pacman -S --noconfirm --needed ghostty",
		},
		{
			name:   "pacman update",
			env:    Env{OS: OSLinux, PackageManager: PMPacman},
			action: ActionUpdate,
			pkg:    "ghostty",
			want:   "sudo pacman -S --noconfirm ghostty",
		},
		{
			name:   "pacman uninstall",
			env:    Env{OS: OSLinux, PackageManager: PMPacman},
			action: ActionUninstall,
			pkg:    "ghostty",
			want:   "sudo pacman -R --noconfirm ghostty",
		},
		{
			name:   "apk install",
			env:    Env{OS: OSLinux, PackageManager: PMApk, IsRoot: true},
			action: ActionInstall,
			pkg:    "jq",
			want:   "apk add jq",
		},
		{
			name:   "apk update",
			env:    Env{OS: OSLinux, PackageManager: PMApk, IsRoot: true},
			action: ActionUpdate,
			pkg:    "jq",
			want:   "apk upgrade jq",
		},
		{
			name:   "apk uninstall",
			env:    Env{OS: OSLinux, PackageManager: PMApk, IsRoot: true},
			action: ActionUninstall,
			pkg:    "jq",
			want:   "apk del jq",
		},
		{
			name:   "zypper install",
			env:    Env{OS: OSLinux, PackageManager: PMZypper},
			action: ActionInstall,
			pkg:    "git",
			want:   "sudo zypper --non-interactive install git",
		},
		{
			name:   "zypper update",
			env:    Env{OS: OSLinux, PackageManager: PMZypper},
			action: ActionUpdate,
			pkg:    "git",
			want:   "sudo zypper --non-interactive update git",
		},
		{
			name:   "zypper uninstall",
			env:    Env{OS: OSLinux, PackageManager: PMZypper},
			action: ActionUninstall,
			pkg:    "git",
			want:   "sudo zypper --non-interactive remove git",
		},
		{
			name:   "brew cask install preserved",
			env:    Env{OS: OSDarwin, PackageManager: PMBrew},
			action: ActionInstall,
			pkg:    "--cask rex-app",
			want:   "brew install --cask rex-app",
		},
		{
			name:   "brew cask update",
			env:    Env{OS: OSDarwin, PackageManager: PMBrew},
			action: ActionUpdate,
			pkg:    "--cask zed",
			want:   "brew upgrade --cask zed",
		},
		{
			name:   "brew cask uninstall",
			env:    Env{OS: OSDarwin, PackageManager: PMBrew},
			action: ActionUninstall,
			pkg:    "--cask stablyai/orca/orca",
			want:   "brew uninstall --cask stablyai/orca/orca",
		},
		{
			name:   "winget install",
			env:    Env{OS: OSWindows, PackageManager: PMWinget},
			action: ActionInstall,
			pkg:    "ZedIndustries.Zed",
			want:   "winget install --exact --id ZedIndustries.Zed --accept-package-agreements --accept-source-agreements",
		},
		{
			name:   "winget update",
			env:    Env{OS: OSWindows, PackageManager: PMWinget},
			action: ActionUpdate,
			pkg:    "ZedIndustries.Zed",
			want:   "winget upgrade --exact --id ZedIndustries.Zed --accept-package-agreements --accept-source-agreements",
		},
		{
			name:   "winget uninstall",
			env:    Env{OS: OSWindows, PackageManager: PMWinget},
			action: ActionUninstall,
			pkg:    "ZedIndustries.Zed",
			want:   "winget uninstall --exact --id ZedIndustries.Zed",
		},
		{
			name:   "choco install",
			env:    Env{OS: OSWindows, PackageManager: PMChoco},
			action: ActionInstall,
			pkg:    "git",
			want:   "choco install git -y",
		},
		{
			name:   "choco update",
			env:    Env{OS: OSWindows, PackageManager: PMChoco},
			action: ActionUpdate,
			pkg:    "git",
			want:   "choco upgrade git -y",
		},
		{
			name:   "choco uninstall",
			env:    Env{OS: OSWindows, PackageManager: PMChoco},
			action: ActionUninstall,
			pkg:    "git",
			want:   "choco uninstall git -y",
		},
		{
			name:   "scoop install",
			env:    Env{OS: OSWindows, PackageManager: PMScoop},
			action: ActionInstall,
			pkg:    "ripgrep",
			want:   "scoop install ripgrep",
		},
		{
			name:   "scoop update",
			env:    Env{OS: OSWindows, PackageManager: PMScoop},
			action: ActionUpdate,
			pkg:    "ripgrep",
			want:   "scoop update ripgrep",
		},
		{
			name:   "scoop uninstall",
			env:    Env{OS: OSWindows, PackageManager: PMScoop},
			action: ActionUninstall,
			pkg:    "ripgrep",
			want:   "scoop uninstall ripgrep",
		},
		{
			name:    "no package manager",
			env:     Env{OS: OSLinux, PackageManager: PMNone},
			action:  ActionInstall,
			pkg:     "git",
			wantErr: true,
		},
		{
			name:    "empty package",
			env:     Env{OS: OSLinux, PackageManager: PMApt},
			action:  ActionInstall,
			pkg:     "   ",
			wantErr: true,
		},
		{
			name:    "unknown action",
			env:     Env{OS: OSLinux, PackageManager: PMApt},
			action:  Action("reinstall"),
			pkg:     "git",
			wantErr: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := PMCommand(tc.env, tc.action, tc.pkg)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("expected error, got %q", got)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestPMPreInstallCommand(t *testing.T) {
	if got := PMPreInstallCommand(Env{OS: OSLinux, PackageManager: PMApt, IsRoot: false}); got != "sudo apt-get update" {
		t.Fatalf("got %q, want sudo apt-get update", got)
	}
	if got := PMPreInstallCommand(Env{OS: OSLinux, PackageManager: PMApt, IsRoot: true}); got != "apt-get update" {
		t.Fatalf("got %q, want apt-get update", got)
	}
	if got := PMPreInstallCommand(Env{OS: OSDarwin, PackageManager: PMBrew}); got != "" {
		t.Fatalf("expected empty pre-install command for brew, got %q", got)
	}
}

type fakeDirInfo struct{ name string }

func (f fakeDirInfo) Name() string     { return f.name }
func (fakeDirInfo) Size() int64        { return 0 }
func (fakeDirInfo) Mode() os.FileMode  { return os.ModeDir | 0o755 }
func (fakeDirInfo) ModTime() time.Time { return time.Time{} }
func (fakeDirInfo) IsDir() bool        { return true }
func (fakeDirInfo) Sys() any           { return nil }

func TestFindBinaryAndAugmentedPath(t *testing.T) {
	tmp := t.TempDir()
	localBin := filepath.Join(tmp, ".local", "bin")
	if err := os.MkdirAll(localBin, 0o755); err != nil {
		t.Fatal(err)
	}
	existingDir := filepath.Join(tmp, "existing")
	if err := os.MkdirAll(existingDir, 0o755); err != nil {
		t.Fatal(err)
	}
	zedPath := filepath.Join(localBin, "zed")
	if err := os.WriteFile(zedPath, []byte("#!/bin/sh\n"), 0o755); err != nil {
		t.Fatal(err)
	}

	env := Env{
		OS:      normalizeOS(runtime.GOOS),
		HomeDir: tmp,
		LookPath: func(name string) (string, error) {
			if name == "git" {
				return "/usr/bin/git", nil
			}
			return "", errors.New("not found")
		},
		Stat: func(path string) (os.FileInfo, error) {
			if strings.HasPrefix(path, tmp) {
				return os.Stat(path)
			}
			return nil, os.ErrNotExist
		},
	}

	if p, ok := FindBinary(env, "git"); !ok || p != "/usr/bin/git" {
		t.Fatalf("expected git via LookPath, got (%q, %v)", p, ok)
	}
	if p, ok := FindBinary(env, "zed"); !ok || p != zedPath {
		t.Fatalf("expected zed at %q, got (%q, %v)", zedPath, p, ok)
	}
	if _, ok := FindBinary(env, "nonexistent-tool"); ok {
		t.Fatalf("expected nonexistent-tool not to be found")
	}

	sep := string(os.PathListSeparator)
	aug := AugmentedPath(env, existingDir)
	if !strings.Contains(aug, localBin) {
		t.Fatalf("expected AugmentedPath %q to contain %q", aug, localBin)
	}
	if !strings.HasSuffix(aug, sep+existingDir) {
		t.Fatalf("expected AugmentedPath %q to preserve %q", aug, existingDir)
	}
	already := AugmentedPath(env, localBin+sep+existingDir)
	if already != localBin+sep+existingDir {
		t.Fatalf("expected unchanged PATH when already present, got %q", already)
	}

	t.Run("virtual separator linux", func(t *testing.T) {
		home := filepath.Join(filepath.FromSlash("/home"), "alice")
		target := filepath.Join(home, ".local", "bin")
		other := filepath.Join(filepath.FromSlash("/usr"), "bin")
		vEnv := Env{
			OS:      OSLinux,
			HomeDir: home,
			Stat: func(path string) (os.FileInfo, error) {
				if path == target {
					return fakeDirInfo{name: "bin"}, nil
				}
				return nil, os.ErrNotExist
			},
		}
		missing := MissingBinDirsInPath(vEnv, other)
		if len(missing) != 1 || missing[0] != target {
			t.Fatalf("expected [%q], got %v", target, missing)
		}
		if got := AugmentedPath(vEnv, other); got != target+":"+other {
			t.Fatalf("got %q, want %q", got, target+":"+other)
		}
	})

	t.Run("virtual separator windows", func(t *testing.T) {
		home := `C:\Users\alice`
		target := filepath.Join(home, ".local", "bin")
		other := `C:\Windows\System32`
		vEnv := Env{
			OS:      OSWindows,
			HomeDir: home,
			Stat: func(path string) (os.FileInfo, error) {
				if path == target {
					return fakeDirInfo{name: "bin"}, nil
				}
				return nil, os.ErrNotExist
			},
		}
		missing := MissingBinDirsInPath(vEnv, other)
		if len(missing) != 1 || missing[0] != target {
			t.Fatalf("expected [%q], got %v", target, missing)
		}
		if got := AugmentedPath(vEnv, other); got != target+";"+other {
			t.Fatalf("got %q, want %q", got, target+";"+other)
		}
		if got := AugmentedPath(vEnv, target+";"+other); got != target+";"+other {
			t.Fatalf("expected unchanged Windows PATH, got %q", got)
		}
	})
}

func TestExpandPath(t *testing.T) {
	env := Env{OS: OSLinux, HomeDir: "/home/alice"}
	wantUnix := filepath.Join("/home/alice", ".config", "zed", "settings.json")
	if got := ExpandPath(env, "~/.config/zed/settings.json"); got != wantUnix {
		t.Fatalf("got %q, want %q", got, wantUnix)
	}
	if got := ExpandPath(env, "~"); got != "/home/alice" {
		t.Fatalf("got %q", got)
	}
	if got := ExpandPath(env, "/opt/bin"); got != "/opt/bin" {
		t.Fatalf("got %q", got)
	}

	winEnv := Env{OS: OSWindows, HomeDir: `C:\Users\alice`}
	wantWin := filepath.Join(`C:\Users\alice`, `.config\zed\settings.json`)
	if got := ExpandPath(winEnv, `~\.config\zed\settings.json`); got != wantWin {
		t.Fatalf("got %q, want %q", got, wantWin)
	}
}
