package config

import (
	"log"
	"os"
	"strings"

	"github.com/spf13/viper"
)

type Config struct {
	Meta struct {
		Version int `mapstructure:"version"`
	} `mapstructure:"meta"`
	Notifications struct {
		SendOK bool `mapstructure:"send_ok"`
		Mail   struct {
			SMTPHost      string   `mapstructure:"smtp_host"`
			SMTPPort      int      `mapstructure:"smtp_port"`
			SMTPUsername  string   `mapstructure:"smtp_username"`
			SMTPPassword  string   `mapstructure:"smtp_password"`
			SMTPEmailFrom string   `mapstructure:"smtp_email_from"`
			EmailsTo      []string `mapstructure:"emails_to"`
		} `mapstructure:"mail"`
		Telegram struct {
			Token   string  `mapstructure:"token"`
			ChatIDs []int64 `mapstructure:"chat_ids"`
		} `mapstructure:"telegram"`
	} `mapstructure:"notifications"`
	HTTPChecks []struct {
		URL string `mapstructure:"url"`
	} `mapstructure:"http_checks"`
	LegacyLimits struct {
		RootDiskFreeGB      int `mapstructure:"root_disk_free_gb"`
		RootDiskFreePercent int `mapstructure:"root_disk_free_percent"`
	} `mapstructure:"legacy_limits"`
	Tailscale struct {
		Enabled bool `mapstructure:"enabled"`
	} `mapstructure:"tailscale"`
}

// ConfigFile is an explicit path to the config file (set by --config flag).
// If empty, MON_CONFIG env var is used, then ./mon.yaml and /etc/mon/mon.yaml.
var ConfigFile string

func LoadConfig() Config {
	configFile := ConfigFile
	if configFile == "" {
		configFile = os.Getenv("MON_CONFIG")
	}

	viper.SetConfigType("yaml")
	if configFile != "" {
		viper.SetConfigFile(configFile)
		if err := viper.ReadInConfig(); err != nil {
			log.Fatalf("Failed to read config file %s: %s", configFile, err)
		}
	} else {
		viper.AddConfigPath(".")
		viper.AddConfigPath("/etc/mon")
		viper.SetConfigName("mon")
		viper.ReadInConfig()
	}

	viper.SetEnvPrefix("mon")
	viper.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	viper.AutomaticEnv()

	viper.SetDefault("legacy_limits.root_disk_free_gb", 5)
	viper.SetDefault("legacy_limits.root_disk_free_percent", 10)

	var c Config
	viper.Unmarshal(&c)

	return c
}
