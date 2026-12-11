class Gofee < Formula
  desc "Generate passwords and PINs from the command line"
  homepage "https://github.com/timwehrle/gofee"
  url "https://github.com/timwehrle/gofee/archive/refs/tags/v0.2.1.tar.gz"
  sha256 "f2567a506b74f2a1b590d821e616ea1bf66c83583118ea8cd82784a68d3edc92"
  license "MIT"

  depends_on "go" => :build

  deny_network_access!

  def fetch
    system "go", "mod", "download"
  end

  def install
    # The current source archive predates the move to internal/cli.
    cli_package = (buildpath/"internal/cli").directory? ? "internal/cli" : "cmd"
    ldflags = "-X github.com/timwehrle/gofee/#{cli_package}.version=#{version}"
    system "go", "build", *std_go_args(ldflags: ldflags)
  end

  test do
    assert_equal "gofee version #{version}\n", shell_output("#{bin}/gofee --version")
    assert_match(/\A[0-9]{6}\n\z/, shell_output("#{bin}/gofee --quiet --type pin --length 6"))
  end
end
