package tts

import (
	"context"
	"errors"
	"io"
)

var (
	ErrSynthesisFailed = errors.New("speech synthesis failed")
	ErrInvalidVoice    = errors.New("invalid or unavailable voice")
)

type Result struct {
	Audio      []byte
	Format     string
	SampleRate int
	Duration   float64
}

type Options struct {
	Voice  string
	Speed  float64
	Format string
}

func DefaultOptions() Options {
	return Options{
		Voice:  "",
		Speed:  1.0,
		Format: "wav",
	}
}

type Provider interface {
	Name() string
	Synthesize(ctx context.Context, text string, opts Options) (*Result, error)
	SynthesizeStream(ctx context.Context, text string, opts Options) (io.ReadCloser, error)
	Voices(ctx context.Context) ([]Voice, error)
	Close() error
}

type Voice struct {
	ID       string
	Name     string
	Language string
	Gender   string
}
