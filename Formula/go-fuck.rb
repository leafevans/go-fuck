# Homebrew formula for go-fuck.
#
# This repository doubles as a Homebrew tap, so users can install the tool with:
#
#   brew tap leafevans/go-fuck https://github.com/leafevans/go-fuck
#   brew install go-fuck
#
# The formula installs the prebuilt release archive for the current platform.
# Update it with "go run ./tools/update-packaging" when a new release is
# published (see packaging/README.md).
class GoFuck < Formula
  desc "Blazingly fast reimplementation of thefuck in Go"
  homepage "https://github.com/leafevans/go-fuck"
  version "4.5.1"
  license "MIT"

  on_macos do
    if Hardware::CPU.arm?
      url "https://github.com/leafevans/go-fuck/releases/download/v4.5.1/go-fuck_4.5.1_darwin_arm64.tar.gz"
      sha256 "88f1cdebc48165cb4aabbb06a0c370236be9a38c3c23c38e6729454c12da0930"
    else
      url "https://github.com/leafevans/go-fuck/releases/download/v4.5.1/go-fuck_4.5.1_darwin_amd64.tar.gz"
      sha256 "7685263ac0f32c7bdff64d65aa72a693d7dfa2ca2b7e9c64155be55abc686c54"
    end
  end

  on_linux do
    if Hardware::CPU.arm?
      url "https://github.com/leafevans/go-fuck/releases/download/v4.5.1/go-fuck_4.5.1_linux_arm64.tar.gz"
      sha256 "273fe622de4de05626a589b65e13ede22d4fba2743d806da490186a6bd47e2fa"
    else
      url "https://github.com/leafevans/go-fuck/releases/download/v4.5.1/go-fuck_4.5.1_linux_amd64.tar.gz"
      sha256 "cd4cbb037428bf37f048881336b18164e60b535a6190325ddc779eda77ed8493"
    end
  end

  def install
    bin.install "go-fuck"
    doc.install "THIRD_PARTY_NOTICES.md"
  end

  test do
    assert_match "go-fuck #{version}", shell_output("#{bin}/go-fuck --version")
  end
end
