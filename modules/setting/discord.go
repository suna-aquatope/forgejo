//Discord Webhook Configuration

package setting

var (
	EnableDiscordNotify    bool
	DiscordWebhookURL    string
	ShowIP    bool
)

func LoadDiscordFrom(rootCfg ConfigProvider) {
	sec := rootCfg.Section("discord")
	EnableDiscordNotify = sec.Key("ENABLE_NOTIFY").MustBool(true)
	DiscordWebhookURL = sec.Key("WEBHOOK_URL").String()
	ShowIP = sec.Key("SHOW_IP").MustBool(true)
}