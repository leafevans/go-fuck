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
  version "4.4.1"
  license "MIT"

  on_macos do
    if Hardware::CPU.arm?
      url "https://github.com/leafevans/go-fuck/releases/download/v4.4.1/go-fuck_4.4.1_darwin_arm64.tar.gz"
      sha256 "ee401d060fc0cd17f9648aa3126d910e354c68f8b2834b31ca16636eb495d013"
    else
      url "https://github.com/leafevans/go-fuck/releases/download/v4.4.1/go-fuck_4.4.1_darwin_amd64.tar.gz"
      sha256 "36f4a6ec21b820d4c10299131280e3778bd039c83f6d18c77e337e2bdde50126"
    end
  end

  on_linux do
    if Hardware::CPU.arm?
      url "https://github.com/leafevans/go-fuck/releases/download/v4.4.1/go-fuck_4.4.1_linux_arm64.tar.gz"
      sha256 "a8a2aa3ae163b39b67af83629e28c6ca2d31f70ae0ac19b8402376e08f30ce02"
    else
      url "https://github.com/leafevans/go-fuck/releases/download/v4.4.1/go-fuck_4.4.1_linux_amd64.tar.gz"
      sha256 "b01692c3438dd87639dda2faee1895d2b354ec99144a38ec2c17935f87d7ab6f"
    end
  end

  def install
    bin.install "go-fuck"
  end

  test do
    assert_match "go-fuck #{version}", shell_output("#{bin}/go-fuck --version")
  end
end
