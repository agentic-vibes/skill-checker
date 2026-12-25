package main

import (
	"fmt"
	"strings"

	"github.com/agentic-vibes/skill-checker/internal/model"
)

const project = "https://github.com/agentic-vibes/skill-checker"

// Stage both manifests alongside the archives. Maintainers promote them
// only after checking the hashes against the published release.
func writePackages(hashes map[string]string) {
	var brew strings.Builder
	fmt.Fprintf(&brew, `class SkillChecker < Formula
  desc "Offline Agent Skills validator"
  homepage %q
  version %q
  license "MIT"
`, project, model.Version)
	for _, os := range []struct{ ruby, platform string }{{"macos", "darwin"}, {"linux", "linux"}} {
		fmt.Fprintf(&brew, "\n  on_%s do\n", os.ruby)
		for _, cpu := range []struct{ ruby, arch string }{{"arm", "arm64"}, {"intel", "amd64"}} {
			key := os.platform + "_" + cpu.arch
			fmt.Fprintf(&brew, `    on_%s do
      url "%s/releases/download/v#{version}/skill-checker_v#{version}_%s.tar.gz"
      sha256 "%s"
    end
`, cpu.ruby, project, key, hashes[key])
		}
		brew.WriteString("  end\n")
	}
	brew.WriteString(`
  def install
    bin.install "skill-checker"
  end

  test do
    assert_equal "skill-checker #{version}", shell_output("#{bin}/skill-checker --version").strip
  end
end
`)
	write("skill-checker.rb", []byte(brew.String()))
	scoop := fmt.Sprintf(`{
    "version": "%[1]s",
    "description": "Offline Agent Skills validator",
    "homepage": "%[2]s",
    "license": "MIT",
    "architecture": {
        "64bit": {
            "url": "%[2]s/releases/download/v%[1]s/skill-checker_v%[1]s_windows_amd64.zip",
            "hash": "%[3]s"
        },
        "arm64": {
            "url": "%[2]s/releases/download/v%[1]s/skill-checker_v%[1]s_windows_arm64.zip",
            "hash": "%[4]s"
        }
    },
    "bin": "skill-checker.exe"
}
`, model.Version, project, hashes["windows_amd64"], hashes["windows_arm64"])
	write("skill-checker.json", []byte(scoop))
}
