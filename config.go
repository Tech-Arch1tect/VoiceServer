package main

import (
	"github.com/tech-arch1tect/brx/config"
)

type StarterKitConfig struct {
	config.Config
	Custom AppCustomConfig `envPrefix:"CUSTOM_"`
	Voice  VoiceConfig     `envPrefix:"VOICE_"`
}

type AppCustomConfig struct {
	ExampleSetting string `env:"EXAMPLE_SETTING" envDefault:"hello world"`
}

type VoiceConfig struct {
	Debug             bool `env:"DEBUG" envDefault:"false"`
	AutoConnect       bool `env:"AUTO_CONNECT" envDefault:"true"`
	ReconnectInterval int  `env:"RECONNECT_INTERVAL" envDefault:"30"`
	MaxReconnectTries int  `env:"MAX_RECONNECT_TRIES" envDefault:"0"`
}
