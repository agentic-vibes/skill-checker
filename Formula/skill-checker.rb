class SkillChecker < Formula
  desc "Offline Agent Skills validator"
  homepage "https://github.com/agentic-vibes/skill-checker"
  version "0.1.0-beta.8"
  license "MIT"

  on_macos do
    on_arm do
      url "https://github.com/agentic-vibes/skill-checker/releases/download/v#{version}/skill-checker_v#{version}_darwin_arm64.tar.gz"
      sha256 "7484d7bd39a27da4ec716440122dedb003d37cecd45fa1c0aee3f96986d7597c"
    end
    on_intel do
      url "https://github.com/agentic-vibes/skill-checker/releases/download/v#{version}/skill-checker_v#{version}_darwin_amd64.tar.gz"
      sha256 "835b374c42a33b1d99ae32df69931c9470306ba69b02cc5e8706b7a47bdb76fd"
    end
  end

  on_linux do
    on_arm do
      url "https://github.com/agentic-vibes/skill-checker/releases/download/v#{version}/skill-checker_v#{version}_linux_arm64.tar.gz"
      sha256 "d3dafb3b65ca0cbbb5574a2d1cc9170dcc2924ec2df7e0c3121f61fbe42e6500"
    end
    on_intel do
      url "https://github.com/agentic-vibes/skill-checker/releases/download/v#{version}/skill-checker_v#{version}_linux_amd64.tar.gz"
      sha256 "cf083d8030481bee1654ed8273d822eac134576772916503f97d582b8878f182"
    end
  end

  def install
    bin.install "skill-checker"
  end

  test do
    assert_equal "skill-checker #{version}", shell_output("#{bin}/skill-checker --version").strip
  end
end
