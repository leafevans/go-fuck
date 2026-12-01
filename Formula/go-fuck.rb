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
  version "4.5.3"
  license "MIT"

  on_macos do
    if Hardware::CPU.arm?
      url "https://github.com/leafevans/go-fuck/releases/download/v4.5.3/go-fuck_4.5.3_darwin_arm64.tar.gz"
      sha256 "d1808a57585e327ffa7996f09d664c1fa3c1f0f30d9a4e3990af1bae4b805d32"
    else
      url "https://github.com/leafevans/go-fuck/releases/download/v4.5.3/go-fuck_4.5.3_darwin_amd64.tar.gz"
      sha256 "867ec57d0352ca588e22a20ea88f3fd2788c3ef184f663c4bfc9b203efdd7519"
    end
  end

  on_linux do
    if Hardware::CPU.arm?
      url "https://github.com/leafevans/go-fuck/releases/download/v4.5.3/go-fuck_4.5.3_linux_arm64.tar.gz"
      sha256 "7e1958385ae4c13709e62c1daf667dc5fd36530f24272d01461ab6b6008940d0"
    else
      url "https://github.com/leafevans/go-fuck/releases/download/v4.5.3/go-fuck_4.5.3_linux_amd64.tar.gz"
      sha256 "82e35ae6fd685b0db5ac1afbdb5b25bd1c1026dd3a2164ede146ab9210645a17"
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
