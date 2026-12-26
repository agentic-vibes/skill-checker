class SkillChecker < Formula
  desc "Offline Agent Skills validator"
  homepage "https://github.com/agentic-vibes/skill-checker"
  version "0.1.0-beta.9"
  license "MIT"

  on_macos do
    on_arm do
      url "https://github.com/agentic-vibes/skill-checker/releases/download/v#{version}/skill-checker_v#{version}_darwin_arm64.tar.gz"
      sha256 "4b5ae06d0c7d3bf26fc5ffdf1ff085887eb4094cc3f8b1a81eb08331b49e6172"
    end
    on_intel do
      url "https://github.com/agentic-vibes/skill-checker/releases/download/v#{version}/skill-checker_v#{version}_darwin_amd64.tar.gz"
      sha256 "d8eb3fca595386b4b069052e98d408c87d86d1c7295116185f5bd13f59792e72"
    end
  end

  on_linux do
    on_arm do
      url "https://github.com/agentic-vibes/skill-checker/releases/download/v#{version}/skill-checker_v#{version}_linux_arm64.tar.gz"
      sha256 "61e2c3bd19c56f79a272838b8af39d250f150d33e3587aca3ac4c7588546a6d3"
    end
    on_intel do
      url "https://github.com/agentic-vibes/skill-checker/releases/download/v#{version}/skill-checker_v#{version}_linux_amd64.tar.gz"
      sha256 "f34f86edb67c44a1404e173652b07f40f2d7078782028f2ee38e698ab779bc54"
    end
  end

  def install
    bin.install "skill-checker"
  end

  test do
    assert_equal "skill-checker #{version}", shell_output("#{bin}/skill-checker --version").strip
  end
end
