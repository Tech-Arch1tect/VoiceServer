package stt

import (
	"bytes"
	"context"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"time"
)

type OpenAIConfig struct {
	BaseURL        string        `json:"base_url"`
	APIKey         string        `json:"api_key,omitempty"`
	Model          string        `json:"model"`
	ResponseFormat string        `json:"response_format"`
	Language       string        `json:"language,omitempty"`
	Timeout        time.Duration `json:"timeout"`
}

func DefaultOpenAIConfig() OpenAIConfig {
	return OpenAIConfig{
		BaseURL:        "http://localhost:8080",
		Model:          "whisper-1",
		ResponseFormat: "verbose_json",
		Timeout:        30 * time.Second,
	}
}

func (c OpenAIConfig) Validate() error {
	if c.BaseURL == "" {
		return errors.New("stt: base_url is required")
	}
	if c.Timeout < 0 {
		return errors.New("stt: timeout cannot be negative")
	}
	validFormats := map[string]bool{
		"json": true, "verbose_json": true, "text": true, "srt": true, "vtt": true, "": true,
	}
	if !validFormats[c.ResponseFormat] {
		return fmt.Errorf("stt: invalid response_format %q", c.ResponseFormat)
	}
	return nil
}

func (c OpenAIConfig) WithDefaults() OpenAIConfig {
	if c.BaseURL == "" {
		c.BaseURL = "http://localhost:8080"
	}
	if c.Model == "" {
		c.Model = "whisper-1"
	}
	if c.ResponseFormat == "" {
		c.ResponseFormat = "verbose_json"
	}
	if c.Timeout == 0 {
		c.Timeout = 30 * time.Second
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
	return "openai-stt"
}

func (p *OpenAIProvider) Transcribe(ctx context.Context, audio []byte, format AudioFormat, opts Options) (*Result, error) {
	wavData, err := pcmToWAV(audio, format)
	if err != nil {
		return nil, fmt.Errorf("stt: failed to convert audio: %w", err)
	}

	var body bytes.Buffer
	writer := multipart.NewWriter(&body)

	part, err := writer.CreateFormFile("file", "audio.wav")
	if err != nil {
		return nil, fmt.Errorf("stt: failed to create form file: %w", err)
	}
	if _, err := part.Write(wavData); err != nil {
		return nil, fmt.Errorf("stt: failed to write audio data: %w", err)
	}

	if p.config.Model != "" {
		if err := writer.WriteField("model", p.config.Model); err != nil {
			return nil, fmt.Errorf("stt: failed to write model field: %w", err)
		}
	}

	if p.config.ResponseFormat != "" {
		if err := writer.WriteField("response_format", p.config.ResponseFormat); err != nil {
			return nil, fmt.Errorf("stt: failed to write response_format field: %w", err)
		}
	}

	language := opts.Language
	if language == "" {
		language = p.config.Language
	}
	if language != "" && language != "auto" {
		if err := writer.WriteField("language", language); err != nil {
			return nil, fmt.Errorf("stt: failed to write language field: %w", err)
		}
	}

	if opts.Prompt != "" {
		if err := writer.WriteField("prompt", opts.Prompt); err != nil {
			return nil, fmt.Errorf("stt: failed to write prompt field: %w", err)
		}
	}

	if opts.Temperature > 0 {
		if err := writer.WriteField("temperature", fmt.Sprintf("%.2f", opts.Temperature)); err != nil {
			return nil, fmt.Errorf("stt: failed to write temperature field: %w", err)
		}
	}

	if err := writer.Close(); err != nil {
		return nil, fmt.Errorf("stt: failed to close multipart writer: %w", err)
	}

	url := fmt.Sprintf("%s/v1/audio/transcriptions", p.config.BaseURL)
	req, err := http.NewRequestWithContext(ctx, "POST", url, &body)
	if err != nil {
		return nil, fmt.Errorf("stt: failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", writer.FormDataContentType())
	if p.config.APIKey != "" {
		req.Header.Set("Authorization", "Bearer "+p.config.APIKey)
	}

	resp, err := p.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("stt: request failed: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("stt: failed to read response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("stt: API error (status %d): %s", resp.StatusCode, string(respBody))
	}

	return p.parseResponse(respBody)
}

func (p *OpenAIProvider) parseResponse(body []byte) (*Result, error) {
	var verboseResp struct {
		Text     string  `json:"text"`
		Language string  `json:"language"`
		Duration float64 `json:"duration"`
		Segments []struct {
			ID    int     `json:"id"`
			Start float64 `json:"start"`
			End   float64 `json:"end"`
			Text  string  `json:"text"`
		} `json:"segments"`
	}

	if err := json.Unmarshal(body, &verboseResp); err == nil && verboseResp.Text != "" {
		result := &Result{
			Text:     verboseResp.Text,
			Language: verboseResp.Language,
			Duration: verboseResp.Duration,
		}
		for _, seg := range verboseResp.Segments {
			result.Segments = append(result.Segments, Segment{
				Text:  seg.Text,
				Start: seg.Start,
				End:   seg.End,
			})
		}
		return result, nil
	}

	var simpleResp struct {
		Text string `json:"text"`
	}
	if err := json.Unmarshal(body, &simpleResp); err == nil && simpleResp.Text != "" {
		return &Result{Text: simpleResp.Text}, nil
	}

	text := string(body)
	if text != "" {
		return &Result{Text: text}, nil
	}

	return nil, ErrNoSpeechDetected
}

func (p *OpenAIProvider) TranscribeStream(ctx context.Context, audio io.Reader, format AudioFormat, opts Options) (*Result, error) {
	data, err := io.ReadAll(audio)
	if err != nil {
		return nil, fmt.Errorf("stt: failed to read audio stream: %w", err)
	}
	return p.Transcribe(ctx, data, format, opts)
}

func (p *OpenAIProvider) Close() error {
	p.client.CloseIdleConnections()
	return nil
}

func pcmToWAV(pcm []byte, format AudioFormat) ([]byte, error) {
	buf := new(bytes.Buffer)

	buf.WriteString("RIFF")
	binary.Write(buf, binary.LittleEndian, uint32(36+len(pcm)))
	buf.WriteString("WAVE")

	buf.WriteString("fmt ")
	binary.Write(buf, binary.LittleEndian, uint32(16))
	binary.Write(buf, binary.LittleEndian, uint16(1))
	binary.Write(buf, binary.LittleEndian, uint16(format.Channels))
	binary.Write(buf, binary.LittleEndian, uint32(format.SampleRate))
	byteRate := format.SampleRate * format.Channels * (format.BitsPerSample / 8)
	binary.Write(buf, binary.LittleEndian, uint32(byteRate))
	blockAlign := format.Channels * (format.BitsPerSample / 8)
	binary.Write(buf, binary.LittleEndian, uint16(blockAlign))
	binary.Write(buf, binary.LittleEndian, uint16(format.BitsPerSample))

	buf.WriteString("data")
	binary.Write(buf, binary.LittleEndian, uint32(len(pcm)))
	buf.Write(pcm)

	return buf.Bytes(), nil
}
