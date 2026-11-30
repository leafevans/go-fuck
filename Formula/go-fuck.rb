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
  version "4.4.0"
  license "MIT"

  on_macos do
    if Hardware::CPU.arm?
      url "https://github.com/leafevans/go-fuck/releases/download/v4.4.0/go-fuck_4.4.0_darwin_arm64.tar.gz"
      sha256 "fdaba1e74cb931601212998952d4298091efc5ddb29aa1c8b8aa7b7ad47c0f91"
    else
      url "https://github.com/leafevans/go-fuck/releases/download/v4.4.0/go-fuck_4.4.0_darwin_amd64.tar.gz"
      sha256 "1054ab1dadedc4559f4b5529ad026a696a73935db200ee3fd672a014a01403f1"
    end
  end

  on_linux do
    if Hardware::CPU.arm?
      url "https://github.com/leafevans/go-fuck/releases/download/v4.4.0/go-fuck_4.4.0_linux_arm64.tar.gz"
      sha256 "3dd0e94443cbd2c39fd9d907d43061f47db886e69c6ec703d704ef76df877707"
    else
      url "https://github.com/leafevans/go-fuck/releases/download/v4.4.0/go-fuck_4.4.0_linux_amd64.tar.gz"
      sha256 "5733958aae74f01e7dffb71f4e37c1c7e0ab4071652e46bc3f08c45b253e0156"
    end
  end

  def install
    bin.install "go-fuck"
  end

  test do
    assert_match "go-fuck #{version}", shell_output("#{bin}/go-fuck --version")
  end
end
