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
  version "4.4.2"
  license "MIT"

  on_macos do
    if Hardware::CPU.arm?
      url "https://github.com/leafevans/go-fuck/releases/download/v4.4.2/go-fuck_4.4.2_darwin_arm64.tar.gz"
      sha256 "bf358ed51be2dbf31b131734939a4c0c04a81a41a79ca363fa4d16fb03570e78"
    else
      url "https://github.com/leafevans/go-fuck/releases/download/v4.4.2/go-fuck_4.4.2_darwin_amd64.tar.gz"
      sha256 "3e9fcbab37aa20e2774ce946ffd3448ae4db35ea5dcbf8de5c04a54e6bed331e"
    end
  end

  on_linux do
    if Hardware::CPU.arm?
      url "https://github.com/leafevans/go-fuck/releases/download/v4.4.2/go-fuck_4.4.2_linux_arm64.tar.gz"
      sha256 "30bf3d64f438cf6e629f0a60ed3c1a9270a11af3deadb64b7ebe85f7553b55a4"
    else
      url "https://github.com/leafevans/go-fuck/releases/download/v4.4.2/go-fuck_4.4.2_linux_amd64.tar.gz"
      sha256 "11e6171d03d5895a821704244c07e7bf2c554eed54b68d57fce5662a7d7c6aa4"
    end
  end

  def install
    bin.install "go-fuck"
  end

  test do
    assert_match "go-fuck #{version}", shell_output("#{bin}/go-fuck --version")
  end
end
