class SkillChecker < Formula
  desc "Offline Agent Skills validator"
  homepage "https://github.com/agentic-vibes/skill-checker"
  version "0.1.0-beta.5"
  license "MIT"

  on_macos do
    on_arm do
      url "https://github.com/agentic-vibes/skill-checker/releases/download/v#{version}/skill-checker_v#{version}_darwin_arm64.tar.gz"
      sha256 "dac05717199b3c37da6cedb8de2407373d5905f2a807b9193ff1786631abebf7"
    end
    on_intel do
      url "https://github.com/agentic-vibes/skill-checker/releases/download/v#{version}/skill-checker_v#{version}_darwin_amd64.tar.gz"
      sha256 "5d74a72983d3003007532bad1253ba5d1590903aaff81c03be5ebe21ced3c0f6"
    end
  end

  on_linux do
    on_arm do
      url "https://github.com/agentic-vibes/skill-checker/releases/download/v#{version}/skill-checker_v#{version}_linux_arm64.tar.gz"
      sha256 "34db68020bc72d688acaecc54e6cee138634171a99262834916be042245419d8"
    end
    on_intel do
      url "https://github.com/agentic-vibes/skill-checker/releases/download/v#{version}/skill-checker_v#{version}_linux_amd64.tar.gz"
      sha256 "d12a7ed63e2a1b5035ff8365623fc11ede6c0f957a67576c01b874629daa2514"
    end
  end

  def install
    bin.install "skill-checker"
  end

  test do
    assert_equal "skill-checker #{version}", shell_output("#{bin}/skill-checker --version").strip
  end
end
