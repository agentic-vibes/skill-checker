class SkillChecker < Formula
  desc "Offline Agent Skills validator"
  homepage "https://github.com/agentic-vibes/skill-checker"
  version "0.1.0-beta.6"
  license "MIT"

  on_macos do
    on_arm do
      url "https://github.com/agentic-vibes/skill-checker/releases/download/v#{version}/skill-checker_v#{version}_darwin_arm64.tar.gz"
      sha256 "fff109a2f9cc8699de197a38d293508ade3b4a5de58745958a5a2599fb266919"
    end
    on_intel do
      url "https://github.com/agentic-vibes/skill-checker/releases/download/v#{version}/skill-checker_v#{version}_darwin_amd64.tar.gz"
      sha256 "7adfee5186f6009d02c887132595359a1e0a493aedb1b807a7e6c9af0759dccb"
    end
  end

  on_linux do
    on_arm do
      url "https://github.com/agentic-vibes/skill-checker/releases/download/v#{version}/skill-checker_v#{version}_linux_arm64.tar.gz"
      sha256 "458f165ba6eb548610db03996e4aa9ccccde30e77e48d8fa7863273743b508f6"
    end
    on_intel do
      url "https://github.com/agentic-vibes/skill-checker/releases/download/v#{version}/skill-checker_v#{version}_linux_amd64.tar.gz"
      sha256 "5415579355609762035179ca0f021ace29bc9f1080d6dedec6c455e95a8425e5"
    end
  end

  def install
    bin.install "skill-checker"
  end

  test do
    assert_equal "skill-checker #{version}", shell_output("#{bin}/skill-checker --version").strip
  end
end
