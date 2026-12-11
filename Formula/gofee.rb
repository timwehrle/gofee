class Gofee < Formula
  desc "Generate passwords and PINs from the command line"
  homepage "https://github.com/timwehrle/gofee"
  url "https://github.com/timwehrle/gofee/archive/refs/tags/v0.2.3.tar.gz"
  sha256 "e37df40c3d8ee13e7d8b1478c941c4162adc9061ad45ba3031b4c3159b70477c"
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
