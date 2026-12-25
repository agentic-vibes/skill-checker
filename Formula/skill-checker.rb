class SkillChecker < Formula
  desc "Offline Agent Skills validator"
  homepage "https://github.com/agentic-vibes/skill-checker"
  version "0.1.0-beta.3"
  license "MIT"

  on_macos do
    on_arm do
      url "https://github.com/agentic-vibes/skill-checker/releases/download/v#{version}/skill-checker_v#{version}_darwin_arm64.tar.gz"
      sha256 "6d28d8449bac93e34d891384c6d68b2787bec0004daf77cc6e576a8f9864856f"
    end
    on_intel do
      url "https://github.com/agentic-vibes/skill-checker/releases/download/v#{version}/skill-checker_v#{version}_darwin_amd64.tar.gz"
      sha256 "b2f15934704d15424d9f22e98175df64e27f724e4137c401b764e6675d7a0e0c"
    end
  end

  on_linux do
    on_arm do
      url "https://github.com/agentic-vibes/skill-checker/releases/download/v#{version}/skill-checker_v#{version}_linux_arm64.tar.gz"
      sha256 "3065d3cbe12a3962290e1038d6299e4813762b9cfca9c6468ede30e48125f495"
    end
    on_intel do
      url "https://github.com/agentic-vibes/skill-checker/releases/download/v#{version}/skill-checker_v#{version}_linux_amd64.tar.gz"
      sha256 "a7f08c5ad40b2d18d8341d81a5b7d03b2737b9019f83972bfdf866875b2a258c"
    end
  end

  def install
    bin.install "skill-checker"
  end

  test do
    assert_equal "skill-checker #{version}", shell_output("#{bin}/skill-checker --version").strip
  end
end
