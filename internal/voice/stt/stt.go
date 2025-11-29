package stt

import (
	"context"
	"errors"
	"io"
)

var (
	ErrNoSpeechDetected    = errors.New("no speech detected in audio")
	ErrTranscriptionFailed = errors.New("transcription failed")
)

type Result struct {
	Text       string
	Language   string
	Confidence float64
	Duration   float64
	Segments   []Segment
}

type Segment struct {
	Text  string
	Start float64
	End   float64
}

type AudioFormat struct {
	SampleRate    int
	Channels      int
	BitsPerSample int
	Encoding      string
}

type Options struct {
	Language    string
	Prompt      string
	Temperature float64
}

type Provider interface {
	Name() string
	Transcribe(ctx context.Context, audio []byte, format AudioFormat, opts Options) (*Result, error)
	TranscribeStream(ctx context.Context, audio io.Reader, format AudioFormat, opts Options) (*Result, error)
	Close() error
}

func DefaultAudioFormat() AudioFormat {
	return AudioFormat{
		SampleRate:    16000,
		Channels:      1,
		BitsPerSample: 16,
		Encoding:      "pcm",
	}
}
