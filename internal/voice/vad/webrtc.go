package vad

import (
	"fmt"
	"sync"
	"time"

	webrtcvad "github.com/maxhawkins/go-webrtcvad"
	"go.uber.org/zap"
)

type WebRTCConfig struct {
	Config

	Mode int
}

func DefaultWebRTCConfig() WebRTCConfig {
	return WebRTCConfig{
		Config: DefaultConfig(),
		Mode:   3,
	}
}

type WebRTCDetector struct {
	config WebRTCConfig
	vad    *webrtcvad.VAD

	mu               sync.Mutex
	state            State
	speechStartTime  time.Time
	silenceStartTime time.Time

	onSpeechStart func()
	onSpeechEnd   func()
	onStateChange func(State)
}

func NewWebRTCDetector(config WebRTCConfig) (*WebRTCDetector, error) {
	if config.Logger != nil {
		config.Logger.Info("Creating WebRTC VAD detector",
			zap.Int("mode", config.Mode),
			zap.Duration("silenceDuration", config.SilenceDuration),
			zap.Duration("minSpeechDuration", config.MinSpeechDuration),
			zap.Duration("maxSpeechDuration", config.MaxSpeechDuration))
	}

	vad, err := webrtcvad.New()
	if err != nil {
		return nil, fmt.Errorf("failed to create WebRTC VAD: %w", err)
	}

	if err := vad.SetMode(config.Mode); err != nil {
		return nil, fmt.Errorf("failed to set VAD mode: %w", err)
	}

	return &WebRTCDetector{
		config: config,
		vad:    vad,
		state:  StateWaiting,
	}, nil
}

func (d *WebRTCDetector) OnSpeechStart(fn func()) {
	d.onSpeechStart = fn
}

func (d *WebRTCDetector) OnSpeechEnd(fn func()) {
	d.onSpeechEnd = fn
}

func (d *WebRTCDetector) OnStateChange(fn func(State)) {
	d.onStateChange = fn
}

func (d *WebRTCDetector) Reset() {
	d.mu.Lock()
	defer d.mu.Unlock()

	d.state = StateWaiting
	d.speechStartTime = time.Time{}
	d.silenceStartTime = time.Time{}
}

func (d *WebRTCDetector) State() State {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.state
}

func (d *WebRTCDetector) Process(data []byte) bool {
	d.mu.Lock()
	defer d.mu.Unlock()

	if d.state == StateEnded {
		return true
	}

	now := time.Now()

	if !d.speechStartTime.IsZero() && now.Sub(d.speechStartTime) > d.config.MaxSpeechDuration {
		d.setState(StateEnded)
		if d.onSpeechEnd != nil {
			d.onSpeechEnd()
		}
		return true
	}

	frameSize := 640
	isSpeech := false

	for offset := 0; offset+frameSize <= len(data); offset += frameSize {
		frame := data[offset : offset+frameSize]
		active, err := d.vad.Process(d.config.SampleRate, frame)
		if err != nil {
			continue
		}
		if active {
			isSpeech = true
		}
	}

	switch d.state {
	case StateWaiting:
		if isSpeech {
			d.speechStartTime = now
			d.setState(StateSpeaking)
			if d.onSpeechStart != nil {
				d.onSpeechStart()
			}
		}

	case StateSpeaking:
		if !isSpeech {
			if now.Sub(d.speechStartTime) >= d.config.MinSpeechDuration {
				d.silenceStartTime = now
				d.setState(StateSilence)
			}
		}

	case StateSilence:
		if isSpeech {
			d.setState(StateSpeaking)
			d.silenceStartTime = time.Time{}
		} else if now.Sub(d.silenceStartTime) >= d.config.SilenceDuration {
			d.setState(StateEnded)
			if d.onSpeechEnd != nil {
				d.onSpeechEnd()
			}
			return true
		}
	}

	return false
}

func (d *WebRTCDetector) SpeechDuration() time.Duration {
	d.mu.Lock()
	defer d.mu.Unlock()

	if d.speechStartTime.IsZero() {
		return 0
	}
	return time.Since(d.speechStartTime)
}

func (d *WebRTCDetector) setState(state State) {
	if d.state != state {
		oldState := d.state
		d.state = state
		if d.config.Logger != nil {
			d.config.Logger.Debug("VAD state changed",
				zap.String("from", oldState.String()),
				zap.String("to", state.String()))
		}
		if d.onStateChange != nil {
			d.onStateChange(state)
		}
	}
}
