class Xissue < Formula
  desc "Personal AI Agent Issue & Multi-Repo Orchestrator"
  homepage "https://github.com/ffqa/xissue"
  version "0.8.16"
  license "MIT"

  on_macos do
    if Hardware::CPU.arm?
      url "https://github.com/ffqa/xissue/releases/download/v0.8.16/xissue-v0.8.16-darwin-arm64.tar.gz"
      sha256 "ed6aa4ed0a513ad17aa5ca9ecdc46605650b1937c39f5f804b57e02222180ee2"
    else
      url "https://github.com/ffqa/xissue/releases/download/v0.8.16/xissue-v0.8.16-darwin-amd64.tar.gz"
      sha256 "af5f50b97400ce22eba6e17d118e49ad5c5b5385de67fca73375991fe856b632"
    end
  end

  on_linux do
    if Hardware::CPU.arm?
      url "https://github.com/ffqa/xissue/releases/download/v0.8.16/xissue-v0.8.16-linux-arm64.tar.gz"
      sha256 "4e1aee5f0c06ef616cae3b0543615b8bf7af24b49c95ee142e940539a5811afd"
    else
      url "https://github.com/ffqa/xissue/releases/download/v0.8.16/xissue-v0.8.16-linux-amd64.tar.gz"
      sha256 "07bcd3568a40ffba583b0c2407e11b932eea405d77e6eb12e983c4a93e3db1cf"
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
