package app

import (
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/egoist/mygo"

	"github.com/FleetingEcho/lazygitGo/internal/datadir"
)

func TestReleaseConfigUsesUgitgoIdentity(t *testing.T) {
	const fork = "https://github.com/misswell/ugitgo"
	data, err := os.ReadFile("../../mygo.json")
	if err != nil {
		t.Fatal(err)
	}
	var config struct {
		Name, Slug, Identifier, Version, Main string
		Updates                               json.RawMessage `json:"updates"`
		Windows                               struct{ DisplayName, InstallDirName string }
		Linux                                 struct{ Command string }
	}
	if err := json.Unmarshal(data, &config); err != nil {
		t.Fatal(err)
	}
	if appName != "ugitgo" || legacyAppName != "lazygitGo" {
		t.Fatalf("application names = %q, %q; want ugitgo, lazygitGo", appName, legacyAppName)
	}
	if config.Name != appName || config.Windows.DisplayName != appName {
		t.Errorf("packaged names = %q, %q; want %q", config.Name, config.Windows.DisplayName, appName)
	}
	if config.Slug != "ugitgo" || config.Windows.InstallDirName != "ugitgo" || config.Linux.Command != "ugitgo" {
		t.Errorf("distribution slug, Windows installation directory and Linux command = %q, %q, %q",
			config.Slug, config.Windows.InstallDirName, config.Linux.Command)
	}
	if config.Main != "./cmd/lazygitGo" {
		t.Errorf("CLI entry = %q, want ./cmd/lazygitGo", config.Main)
	}
	if config.Identifier != "dev.misswell.ugitgo" {
		t.Errorf("bundle identifier = %q, want dev.misswell.ugitgo", config.Identifier)
	}
	if config.Version != "0.1.3" {
		t.Errorf("version = %q, want 0.1.3", config.Version)
	}
	if len(config.Updates) != 0 {
		t.Errorf("updates = %s; automatic installation must stay disabled until an independent key is configured", config.Updates)
	}
	if projectRepositoryURL != fork ||
		latestReleaseAPI != "https://api.github.com/repos/misswell/ugitgo/releases/latest" ||
		releasesWebBase != fork+"/releases" {
		t.Fatalf("release endpoints = %q, %q, %q; want only the fork", projectRepositoryURL, latestReleaseAPI, releasesWebBase)
	}
	packageData, err := os.ReadFile("../../package.json")
	if err != nil {
		t.Fatal(err)
	}
	var packageConfig struct {
		Homepage string `json:"homepage"`
	}
	if err := json.Unmarshal(packageData, &packageConfig); err != nil {
		t.Fatal(err)
	}
	if packageConfig.Homepage != fork {
		t.Errorf("package homepage = %q, want %q", packageConfig.Homepage, fork)
	}
}

func TestForkReadmeRepositoryLinks(t *testing.T) {
	for _, name := range []string{"../../README.md", "../../README-CN.md"} {
		data, err := os.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		text := string(data)
		for _, want := range []string{
			"https://github.com/misswell/ugitgo/releases",
			"https://github.com/misswell/ugitgo/issues",
			"git clone https://github.com/misswell/ugitgo.git\ncd ugitgo",
			"https://github.com/FleetingEcho/lazygitGo",
		} {
			if !strings.Contains(text, want) {
				t.Errorf("%s missing %q", name, want)
			}
		}
		if strings.Contains(text, "misswell/lazygitGo") {
			t.Errorf("%s still refers to the old fork repository", name)
		}
	}
}

func TestDefaultDataDirectoryUsesUgitgoName(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("uses XDG directories to isolate MyGo's default paths")
	}
	root := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(root, "config"))
	t.Setenv("XDG_CACHE_HOME", filepath.Join(root, "cache"))
	t.Setenv(datadir.DataDirEnvironment, "")
	t.Setenv(datadir.LegacyDataDirEnvironment, "")
	oldName := mygo.App.Name()
	t.Cleanup(func() { mygo.App.SetName(oldName) })
	mygo.App.SetName(appName)
	want := filepath.Join(root, "config", appName)
	if dir, err := mygo.App.Path(mygo.PathUserData); err != nil || dir != want {
		t.Fatalf("desktop data path = %q (%v), want %q", dir, err, want)
	}
	if dir, err := datadir.ResolveDataDir(""); err != nil || dir != want {
		t.Fatalf("CLI data path = %q (%v), want %q", dir, err, want)
	}
}

func TestUpdatesRemainManualUntilASignedFeedIsConfigured(t *testing.T) {
	s := newShell(nil)
	watchUpdater(s)
	if s.packageUpdate.install != nil || s.updaterEnabled {
		t.Fatalf("automatic installation enabled without a signed update feed: install=%v enabled=%v", s.packageUpdate.install != nil, s.updaterEnabled)
	}
	if s.checkForUpdates == nil {
		t.Fatal("manual release page action is missing")
	}
	s.checkForUpdates()
}

func TestReleaseWorkflowOnlyVerifiesTags(t *testing.T) {
	release, err := os.ReadFile("../../.github/workflows/release.yml")
	if err != nil {
		t.Fatal(err)
	}
	script := string(release)
	for _, forbidden := range []string{
		"contents: write", "draft-release:", "build:", "publish:", "go tool mygo build",
		"MYGO_UPDATER_PRIVATE_KEY", "-upload", "gh release", "--draft=false",
	} {
		if strings.Contains(script, forbidden) {
			t.Errorf("tag workflow still contains unattended release step %q", forbidden)
		}
	}
	for _, required := range []string{
		`tags: ["v*"]`, "uses: ./.github/workflows/verify.yml", "contents: read",
	} {
		if !strings.Contains(script, required) {
			t.Errorf("tag workflow lacks %q", required)
		}
	}

	verify, err := os.ReadFile("../../.github/workflows/verify.yml")
	if err != nil {
		t.Fatal(err)
	}
	verification := string(verify)
	for _, required := range []string{
		"go tool mygo vet .",
		"LAZYGITGO_TEST_REQUIRE_OPENSSH",
		"scripts/test-shard.sh",
		"TestJJ",
		"build/linux-amd64/ugitgo",
		"ugitgo_$(jq -r .version mygo.json)_amd64.deb",
		"dev.misswell.ugitgo",
		"build/windows-amd64/ugitgo.exe",
	} {
		if !strings.Contains(verification, required) {
			t.Errorf("verification workflow lacks %q", required)
		}
	}
}

// The app always has a version to show, even when it runs from `go run` and
// the build carried none.
func TestCurrentAppVersionIsNeverEmpty(t *testing.T) {
	if version := currentAppVersion(); strings.TrimSpace(version) == "" {
		t.Fatal("the running build has no version to show")
	}
	if appVersionFallback == "" {
		t.Fatal("the fallback version is empty")
	}
	if appVersionFallback != "0.1.3" {
		t.Fatalf("fallback version = %q, want 0.1.3", appVersionFallback)
	}
}
