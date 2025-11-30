package vad

import (
	"time"

	"github.com/tech-arch1tect/brx/services/logging"
)

type State int

const (
	StateWaiting State = iota
	StateSpeaking
	StateSilence
	StateEnded
)

func (s State) String() string {
	switch s {
	case StateWaiting:
		return "waiting"
	case StateSpeaking:
		return "speaking"
	case StateSilence:
		return "silence"
	case StateEnded:
		return "ended"
	default:
		return "unknown"
	}
}

type Detector interface {
	Process(data []byte) bool

	Reset()

	State() State

	SpeechDuration() time.Duration

	OnSpeechStart(fn func())

	OnSpeechEnd(fn func())

	OnStateChange(fn func(State))
}

type Config struct {
	SilenceDuration   time.Duration
	MinSpeechDuration time.Duration
	MaxSpeechDuration time.Duration
	SampleRate        int
	Logger            *logging.Service
}

func DefaultConfig() Config {
	return Config{
		SilenceDuration:   800 * time.Millisecond,
		MinSpeechDuration: 300 * time.Millisecond,
		MaxSpeechDuration: 30 * time.Second,
		SampleRate:        16000,
	}
}
