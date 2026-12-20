package project

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestEvidenceIntegrity(t *testing.T) {
	t.Run("lockfile", func(t *testing.T) {
		data := string(readOSVFixture(t, "osv-compliant.json"))
		for _, root := range []string{"/project", "/work", "C:/workspace"} {
			for _, file := range []string{"package-lock.json", root + "/package-lock.json", "nested/package-lock.json", root + "/nested/package-lock.json", "/other/package-lock.json"} {
				want := "ERROR"
				if file == "package-lock.json" || file == root+"/package-lock.json" {
					want = "PASSED"
				}
				if strings.HasPrefix(root, "C:") {
					file = strings.ReplaceAll(file, "/", "\\\\")
				}
				output := strings.ReplaceAll(data, "/project/compliant/package-lock.json", file)
				if got, _ := osvOutcome([]byte(output), false, root, "package-lock.json", 0, "low", ""); got != want {
					t.Errorf("%s in %s: %s, want %s", file, root, got, want)
				}
			}
		}
	})
	t.Run("portable policy", func(t *testing.T) {
		var cfg configuration
		profile := verificationProfile{Command: []string{"missing-scanner"}, ResultFormat: "osv-scanner"}
		cfg.Profiles = map[string]verificationProfile{"scan": profile}
		original, _ := (VerificationPlan{MinimumSeverity: "low"}).contextHashes(profile)
		evidence := HistoricalEvidence{ImportedFrom: "bundle", contextPortable: original}
		for _, policy := range []string{"", "low", "high"} {
			cfg.Security.MinimumSeverity = policy
			fallback, ok := declaredProfile(cfg, "scan")
			if !ok || fallback.minimumSeverity == "" {
				t.Fatal("missing policy")
			}
			plan := VerificationPlan{MinimumSeverity: fallback.minimumSeverity}
			if evidence.matchesPlan(plan, profile, matchPortable) != (policy != "high") {
				t.Errorf("unexpected context for %q", policy)
			}
		}
	})
	t.Run("bundle boundaries", func(t *testing.T) {
		for _, size := range []struct {
			entry, archive int
			valid          bool
		}{{32 << 20, 64 << 20, true}, {32<<20 + 1, 0, false}, {0, 64<<20 + 1, false}} {
			if (checkBundleLimits(size.entry, size.archive) == nil) != size.valid {
				t.Errorf("unexpected limit for %+v", size)
			}
		}
	})
	t.Run("quality thresholds", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), ConfigFile)
		for _, n := range []int{0, 1, 2, 1000, 1001} {
			if err := os.WriteFile(path, []byte(fmt.Sprintf("[quality]\nminimum_attempts=%d\n", n)), 0600); err != nil {
				t.Fatal(err)
			}
			cfg, _, err := loadConfiguration(path, "example")
			if (err == nil) != (n == 2 || n == 1000) || err == nil && *cfg.Quality.MinimumAttempts != n {
				t.Errorf("%d: %v", n, err)
			}
		}
	})
}
