package configs

import (
	"github.com/spf13/viper"
)

type Config struct {
	// DISCORD
	Token   string `mapstructure:"BA_DISCORD_TOKEN"`
	AppId   string `mapstructure:"BA_DISCORD_APP_ID"`
	GuildId string `mapstructure:"BA_DISCORD_GUILD_ID"`
	// WARERA API KEY
	ApiKey string `mapstructure:"API_KEY"`
	// HARDCODED MU ID
	MuId string `mapstructure:"MU_ID"`
	// HARDCODED MU ID
	CountryId string `mapstructure:"COUNTRY_ID"`
	//DATABASE
	DbDriver  string `mapstructure:"DB_DRIVER"`
	DbHost    string `mapstructure:"DB_HOST"`
	DbPort    int    `mapstructure:"DB_PORT"`
	DbName    string `mapstructure:"DB_NAME"`
	DbUser    string `mapstructure:"DB_USER"`
	DbPass    string `mapstructure:"DB_PASS"`
	DbSslMode string `mapstructure:"DB_SSL_MODE"`

	// WORKER POOL
	WorkerCount int `mapstructure:"WORKER_COUNT"`
	QueueSize   int `mapstructure:"QUEUE_SIZE"`
}

func LoadConfig() (config Config, err error) {
	viper.AddConfigPath(".")
	viper.SetConfigType("env")
	viper.SetConfigName("warera-bot")

	viper.AutomaticEnv()

	err = viper.ReadInConfig()
	if err != nil {
		return
	}

	err = viper.Unmarshal(&config)
	return
}
