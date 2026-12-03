package doctor

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/c/just-talk-go/config"
)

func asrConfigCheck(cfg *config.Config) Check {
	var missing []string
	require := func(key, value string) {
		if strings.TrimSpace(value) == "" {
			missing = append(missing, key)
		}
	}
	detail := "provider=azure region=" + cfg.Voice.AzureRegion
	switch cfg.Voice.Provider {
	case "aliyun":
		require("aliyun_appkey", cfg.Voice.AliyunAppKey)
		require("aliyun_access_key_id", cfg.Voice.AliyunAccessKeyID)
		require("aliyun_access_key_secret", cfg.Voice.AliyunAccessKeySecret)
		detail = "provider=aliyun"
	case "sherpa":
		dir := cfg.Voice.SherpaModelPath()
		if _, err := os.Stat(filepath.Join(dir, "tokens.txt")); err != nil {
			return Check{
				Name: "ASR 配置", OK: false, Severity: Warning,
				Detail: "本地模型不存在: " + dir,
				Fix:    "启动后会自动下载（约 240 MB）；网络不通时按 README「本地识别」一节手动下载到该目录。",
			}
		}
		detail = "provider=sherpa model=" + dir
	case "volcengine":
		require("app_key", cfg.Voice.AppKey)
		require("access_key", cfg.Voice.AccessKey)
		resourceID := strings.TrimSpace(cfg.Voice.ResourceID)
		if resourceID == "" {
			resourceID = "volc.bigasr.sauc.duration"
		}
		detail = "provider=volcengine resource_id=" + resourceID
	default:
		require("azure_key", cfg.Voice.AzureKey)
		require("azure_region", cfg.Voice.AzureRegion)
	}
	if len(missing) > 0 {
		return Check{
			Name: "ASR 配置", OK: false, Severity: Warning,
			Detail: "缺少 " + strings.Join(missing, ", "),
			Fix:    "在 ~/.config/just-talk/config.toml 的 [voice] 中填写 " + strings.Join(missing, ", ") + "。",
		}
	}
	return Check{Name: "ASR 配置", OK: true, Severity: Warning, Detail: detail}
}
