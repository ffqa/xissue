class Xissue < Formula
  desc "Personal AI Agent Issue & Multi-Repo Orchestrator"
  homepage "https://github.com/ffqa/xissue"
  version "0.8.17"
  license "MIT"

  on_macos do
    if Hardware::CPU.arm?
      url "https://github.com/ffqa/xissue/releases/download/v0.8.17/xissue-v0.8.17-darwin-arm64.tar.gz"
      sha256 "0291e2416b1a1b26e1f2a235eb087039cff76a0650fb22e00b9f7ec5e573a74f"
    else
      url "https://github.com/ffqa/xissue/releases/download/v0.8.17/xissue-v0.8.17-darwin-amd64.tar.gz"
      sha256 "387884d769f2474fda4d4d30ffe1f133ba8f59ad29c2160a765824f237dcee01"
    end
  end

  on_linux do
    if Hardware::CPU.arm?
      url "https://github.com/ffqa/xissue/releases/download/v0.8.17/xissue-v0.8.17-linux-arm64.tar.gz"
      sha256 "de833664f2d459f505cf91b81424761ebae622bcd628140b0f4a6355317b9e8b"
    else
      url "https://github.com/ffqa/xissue/releases/download/v0.8.17/xissue-v0.8.17-linux-amd64.tar.gz"
      sha256 "b336569271ca93cb81c2149cc5bc8c6777ba05582d05b90a0cf00aea036ecc4e"
    end
  end

  def install
    bin.install "xissue"
    (pkgshare/"scripts").install Dir["scripts/*"] if Dir.exist?("scripts")
    (pkgshare/"deploy").install Dir["deploy/*"] if Dir.exist?("deploy")
  end

  service do
    run [opt_bin/"xissue"]
    keep_alive true
    working_dir Dir.home
    environment_variables XISSUE_SERVICE: "1"
    log_path var/"log/xissue.log"
    error_log_path var/"log/xissue.log"
  end

  def caveats
    <<~EOS
      启动后台常驻服务方式（二选一）：
      1. Homebrew 服务管理:
         brew services start ffqa/tap/xissue
      2. xIssue 自管服务 (推荐，开机自启):
         xissue service install
    EOS
  end

  test do
    assert_match "xissue", shell_output("#{bin}/xissue version")
  end
end
