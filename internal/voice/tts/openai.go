package tts

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"
)

type OpenAIConfig struct {
	BaseURL        string        `json:"base_url"`
	APIKey         string        `json:"api_key,omitempty"`
	Model          string        `json:"model"`
	Voice          string        `json:"voice"`
	Speed          float64       `json:"speed"`
	ResponseFormat string        `json:"response_format"`
	SampleRate     int           `json:"sample_rate"`
	Timeout        time.Duration `json:"timeout"`
}

func DefaultOpenAIConfig() OpenAIConfig {
	return OpenAIConfig{
		BaseURL:        "http://localhost:8880",
		Model:          "tts-1",
		Voice:          "alloy",
		Speed:          1.0,
		ResponseFormat: "wav",
		SampleRate:     24000,
		Timeout:        60 * time.Second,
	}
}

func (c OpenAIConfig) Validate() error {
	if c.BaseURL == "" {
		return errors.New("tts: base_url is required")
	}
	if c.Speed < 0 {
		return errors.New("tts: speed cannot be negative")
	}
	if c.Speed > 4.0 {
		return errors.New("tts: speed cannot exceed 4.0")
	}
	if c.Timeout < 0 {
		return errors.New("tts: timeout cannot be negative")
	}
	validFormats := map[string]bool{
		"mp3": true, "opus": true, "aac": true, "flac": true, "wav": true, "pcm": true, "": true,
	}
	if !validFormats[c.ResponseFormat] {
		return fmt.Errorf("tts: invalid response_format %q", c.ResponseFormat)
	}
	return nil
}

func (c OpenAIConfig) WithDefaults() OpenAIConfig {
	if c.BaseURL == "" {
		c.BaseURL = "http://localhost:8880"
	}
	if c.Model == "" {
		c.Model = "tts-1"
	}
	if c.Voice == "" {
		c.Voice = "alloy"
	}
	if c.Speed == 0 {
		c.Speed = 1.0
	}
	if c.ResponseFormat == "" {
		c.ResponseFormat = "wav"
	}
	if c.SampleRate == 0 {
		c.SampleRate = 24000
	}
	if c.Timeout == 0 {
		c.Timeout = 60 * time.Second
	}
	return c
}

type OpenAIProvider struct {
	config OpenAIConfig
	client *http.Client
}

func NewOpenAIProvider(config OpenAIConfig) (*OpenAIProvider, error) {
	config = config.WithDefaults()
	if err := config.Validate(); err != nil {
		return nil, err
	}
	return &OpenAIProvider{
		config: config,
		client: &http.Client{Timeout: config.Timeout},
	}, nil
}

func (p *OpenAIProvider) Name() string {
	return "openai-tts"
}

func (p *OpenAIProvider) Synthesize(ctx context.Context, text string, opts Options) (*Result, error) {
	voice := opts.Voice
	if voice == "" {
		voice = p.config.Voice
	}

	speed := opts.Speed
	if speed == 0 {
		speed = p.config.Speed
	}

	format := opts.Format
	if format == "" {
		format = p.config.ResponseFormat
	}

	reqBody := speechRequest{
		Model:          p.config.Model,
		Input:          text,
		Voice:          voice,
		ResponseFormat: format,
		Speed:          speed,
	}

	bodyBytes, err := json.Marshal(reqBody)
	if err != nil {
		return nil, fmt.Errorf("tts: failed to marshal request: %w", err)
	}

	url := fmt.Sprintf("%s/v1/audio/speech", p.config.BaseURL)
	req, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewReader(bodyBytes))
	if err != nil {
		return nil, fmt.Errorf("tts: failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	if p.config.APIKey != "" {
		req.Header.Set("Authorization", "Bearer "+p.config.APIKey)
	}

	resp, err := p.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("tts: request failed: %w", err)
	}
	defer resp.Body.Close()

	audioData, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("tts: failed to read response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("tts: API error (status %d): %s", resp.StatusCode, string(audioData))
	}

	return &Result{
		Audio:      audioData,
		Format:     format,
		SampleRate: p.config.SampleRate,
	}, nil
}

func (p *OpenAIProvider) SynthesizeStream(ctx context.Context, text string, opts Options) (io.ReadCloser, error) {
	voice := opts.Voice
	if voice == "" {
		voice = p.config.Voice
	}

	speed := opts.Speed
	if speed == 0 {
		speed = p.config.Speed
	}

	format := opts.Format
	if format == "" {
		format = p.config.ResponseFormat
	}

	reqBody := speechRequest{
		Model:          p.config.Model,
		Input:          text,
		Voice:          voice,
		ResponseFormat: format,
		Speed:          speed,
	}

	bodyBytes, err := json.Marshal(reqBody)
	if err != nil {
		return nil, fmt.Errorf("tts: failed to marshal request: %w", err)
	}

	url := fmt.Sprintf("%s/v1/audio/speech", p.config.BaseURL)
	req, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewReader(bodyBytes))
	if err != nil {
		return nil, fmt.Errorf("tts: failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	if p.config.APIKey != "" {
		req.Header.Set("Authorization", "Bearer "+p.config.APIKey)
	}

	resp, err := p.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("tts: request failed: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		return nil, fmt.Errorf("tts: API error (status %d): %s", resp.StatusCode, string(body))
	}

	return resp.Body, nil
}

func (p *OpenAIProvider) Voices(ctx context.Context) ([]Voice, error) {
	url := fmt.Sprintf("%s/v1/audio/voices", p.config.BaseURL)
	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("tts: failed to create request: %w", err)
	}

	if p.config.APIKey != "" {
		req.Header.Set("Authorization", "Bearer "+p.config.APIKey)
	}

	resp, err := p.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("tts: request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("tts: API error (status %d): %s", resp.StatusCode, string(body))
	}

	var voices []Voice
	bodyBytes, _ := io.ReadAll(resp.Body)

	var stringArrayResp struct {
		Voices []string `json:"voices"`
	}
	if err := json.Unmarshal(bodyBytes, &stringArrayResp); err == nil && len(stringArrayResp.Voices) > 0 {
		for _, v := range stringArrayResp.Voices {
			voices = append(voices, Voice{ID: v, Name: v})
		}
		return voices, nil
	}

	var openaiResp struct {
		Data []struct {
			ID   string `json:"id"`
			Name string `json:"name"`
		} `json:"data"`
	}
	if err := json.Unmarshal(bodyBytes, &openaiResp); err == nil && len(openaiResp.Data) > 0 {
		for _, v := range openaiResp.Data {
			voices = append(voices, Voice{ID: v.ID, Name: v.Name})
		}
		return voices, nil
	}

	return nil, errors.New("tts: could not parse voices response")
}

func (p *OpenAIProvider) Close() error {
	p.client.CloseIdleConnections()
	return nil
}

type speechRequest struct {
	Model          string  `json:"model"`
	Input          string  `json:"input"`
	Voice          string  `json:"voice"`
	ResponseFormat string  `json:"response_format,omitempty"`
	Speed          float64 `json:"speed,omitempty"`
}
