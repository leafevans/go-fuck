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
  version "4.5.2"
  license "MIT"

  on_macos do
    if Hardware::CPU.arm?
      url "https://github.com/leafevans/go-fuck/releases/download/v4.5.2/go-fuck_4.5.2_darwin_arm64.tar.gz"
      sha256 "181d2b51d17db108f6a5a5a04a63f91d1f9239a667c749e3c31d8b5127a3c01b"
    else
      url "https://github.com/leafevans/go-fuck/releases/download/v4.5.2/go-fuck_4.5.2_darwin_amd64.tar.gz"
      sha256 "6369faedc8a0049f19c32dc337c26353244ec912e36dc3fc448cd3f392cc0769"
    end
  end

  on_linux do
    if Hardware::CPU.arm?
      url "https://github.com/leafevans/go-fuck/releases/download/v4.5.2/go-fuck_4.5.2_linux_arm64.tar.gz"
      sha256 "b3a6a5932fb45366291a3a65efa8ece69e9ed3d6bfbbd748b3564e08d91ca481"
    else
      url "https://github.com/leafevans/go-fuck/releases/download/v4.5.2/go-fuck_4.5.2_linux_amd64.tar.gz"
      sha256 "c91081bbf475363455200c361029d5a1277a27100d50794bca25fb1e2b37eb9d"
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
