class Gofee < Formula
  desc "Generate passwords and PINs from the command line"
  homepage "https://github.com/timwehrle/gofee"
  url "https://github.com/timwehrle/gofee/archive/refs/tags/v0.2.0.tar.gz"
  sha256 "b600dbb1792781e14cb6808656a00f381733182fdf9e99d75f0fe08974fce4d4"
  license "MIT"

  depends_on "go" => :build

  deny_network_access!

  def fetch
    system "go", "mod", "download"
  end

  def install
    ldflags = "-X github.com/timwehrle/gofee/cmd.version=#{version}"
    system "go", "build", *std_go_args(ldflags: ldflags)
  end

  test do
    assert_equal "gofee version #{version}\n", shell_output("#{bin}/gofee --version")
    assert_match(/\A[0-9]{6}\n\z/, shell_output("#{bin}/gofee --quiet --type pin --length 6"))
  end
end
