package pipeline

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"log"
	"sync"
	"time"

	"brx-starter-kit/internal/voice/llm"
	"brx-starter-kit/internal/voice/stt"
	"brx-starter-kit/internal/voice/tools"
	"brx-starter-kit/internal/voice/tts"
	"brx-starter-kit/internal/voice/vad"
)

var (
	ErrPipelineNotRunning = errors.New("pipeline not running")
	ErrNoSTTProvider      = errors.New("no STT provider configured")
	ErrNoLLMProvider      = errors.New("no LLM provider configured")
	ErrNoTTSProvider      = errors.New("no TTS provider configured")
)

type State int

const (
	StateIdle State = iota
	StateListening
	StateProcessing
	StateSpeaking
)

func (s State) String() string {
	switch s {
	case StateIdle:
		return "idle"
	case StateListening:
		return "listening"
	case StateProcessing:
		return "processing"
	case StateSpeaking:
		return "speaking"
	default:
		return "unknown"
	}
}

type Config struct {
	SystemPrompt     string
	MaxToolCalls     int
	SampleRate       int
	AudioChannels    int
	AudioBitDepth    int
	MaxConversations int
	Debug            bool
}

func DefaultConfig() Config {
	return Config{
		SystemPrompt:     "You are a helpful voice assistant. Keep responses brief and conversational.",
		MaxToolCalls:     5,
		SampleRate:       16000,
		AudioChannels:    1,
		AudioBitDepth:    16,
		MaxConversations: 10,
	}
}

type AudioHandler func(data []byte, end bool) error

type Pipeline struct {
	config Config

	vadDetector vad.Detector
	sttProvider stt.Provider
	llmProvider llm.Provider
	ttsProvider tts.Provider
	toolRegistry *tools.Registry

	mu            sync.Mutex
	state         State
	audioBuffer   *bytes.Buffer
	conversation  []llm.Message
	audioHandler  AudioHandler
	ctx           context.Context
	cancel        context.CancelFunc
}

func New(config Config) *Pipeline {
	return &Pipeline{
		config:      config,
		audioBuffer: &bytes.Buffer{},
	}
}

func (p *Pipeline) SetVAD(detector vad.Detector) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.vadDetector = detector
}

func (p *Pipeline) SetSTT(provider stt.Provider) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.sttProvider = provider
}

func (p *Pipeline) SetLLM(provider llm.Provider) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.llmProvider = provider
}

func (p *Pipeline) SetTTS(provider tts.Provider) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.ttsProvider = provider
}

func (p *Pipeline) SetTools(registry *tools.Registry) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.toolRegistry = registry
}

func (p *Pipeline) SetAudioHandler(handler AudioHandler) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.audioHandler = handler
}

func (p *Pipeline) State() State {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.state
}

func (p *Pipeline) Start(ctx context.Context) error {
	p.mu.Lock()
	if p.sttProvider == nil {
		p.mu.Unlock()
		return ErrNoSTTProvider
	}
	if p.llmProvider == nil {
		p.mu.Unlock()
		return ErrNoLLMProvider
	}
	if p.ttsProvider == nil {
		p.mu.Unlock()
		return ErrNoTTSProvider
	}

	p.ctx, p.cancel = context.WithCancel(ctx)
	p.state = StateListening
	p.audioBuffer.Reset()

	if p.vadDetector != nil {
		p.vadDetector.Reset()
		p.vadDetector.OnSpeechStart(p.onSpeechStart)
		p.vadDetector.OnSpeechEnd(p.onSpeechEnd)
	}

	p.mu.Unlock()

	p.debugLog("Pipeline started, listening for speech")
	return nil
}

func (p *Pipeline) Stop() {
	p.mu.Lock()
	defer p.mu.Unlock()

	if p.cancel != nil {
		p.cancel()
	}
	p.state = StateIdle
	p.audioBuffer.Reset()

	p.debugLog("Pipeline stopped")
}

func (p *Pipeline) ProcessAudio(data []byte) error {
	p.mu.Lock()
	state := p.state
	p.mu.Unlock()

	if state != StateListening {
		return nil
	}

	if p.vadDetector != nil {
		p.audioBuffer.Write(data)
		p.vadDetector.Process(data)
	} else {
		p.audioBuffer.Write(data)
	}

	return nil
}

func (p *Pipeline) onSpeechStart() {
	p.debugLog("Speech started")
}

func (p *Pipeline) onSpeechEnd() {
	p.debugLog("Speech ended, processing")
	go p.processConversation()
}

func (p *Pipeline) processConversation() {
	p.mu.Lock()
	if p.state != StateListening {
		p.mu.Unlock()
		return
	}
	p.state = StateProcessing
	audioData := p.audioBuffer.Bytes()
	p.audioBuffer.Reset()
	p.mu.Unlock()

	if len(audioData) == 0 {
		p.debugLog("No audio data to process")
		p.mu.Lock()
		p.state = StateListening
		p.mu.Unlock()
		return
	}

	transcript, err := p.transcribe(audioData)
	if err != nil {
		log.Printf("[Pipeline] STT error: %v", err)
		p.mu.Lock()
		p.state = StateListening
		p.vadDetector.Reset()
		p.mu.Unlock()
		return
	}

	if transcript == "" {
		p.debugLog("Empty transcript, resuming listening")
		p.mu.Lock()
		p.state = StateListening
		p.vadDetector.Reset()
		p.mu.Unlock()
		return
	}

	p.debugLog("Transcript: %s", transcript)

	response, err := p.generateResponse(transcript)
	if err != nil {
		log.Printf("[Pipeline] LLM error: %v", err)
		p.mu.Lock()
		p.state = StateListening
		p.vadDetector.Reset()
		p.mu.Unlock()
		return
	}

	p.debugLog("Response: %s", response)

	if err := p.speak(response); err != nil {
		log.Printf("[Pipeline] TTS error: %v", err)
	}

	p.mu.Lock()
	p.state = StateListening
	if p.vadDetector != nil {
		p.vadDetector.Reset()
	}
	p.mu.Unlock()
}

func (p *Pipeline) transcribe(audioData []byte) (string, error) {
	p.mu.Lock()
	provider := p.sttProvider
	p.mu.Unlock()

	format := stt.AudioFormat{
		SampleRate:    p.config.SampleRate,
		Channels:      p.config.AudioChannels,
		BitsPerSample: p.config.AudioBitDepth,
		Encoding:      "pcm",
	}

	result, err := provider.Transcribe(p.ctx, audioData, format, stt.Options{})
	if err != nil {
		return "", err
	}

	return result.Text, nil
}

func (p *Pipeline) generateResponse(userInput string) (string, error) {
	p.mu.Lock()
	provider := p.llmProvider
	registry := p.toolRegistry
	p.mu.Unlock()

	p.conversation = append(p.conversation, llm.Message{
		Role:    "user",
		Content: userInput,
	})

	if len(p.conversation) > p.config.MaxConversations*2 {
		p.conversation = p.conversation[2:]
	}

	opts := llm.Options{
		SystemPrompt: p.config.SystemPrompt,
	}

	if registry != nil {
		opts.Tools = registry.Definitions()
	}

	for i := 0; i < p.config.MaxToolCalls; i++ {
		resp, err := provider.Generate(p.ctx, p.conversation, opts)
		if err != nil {
			return "", err
		}

		if len(resp.ToolCalls) == 0 {
			p.conversation = append(p.conversation, llm.Message{
				Role:    "assistant",
				Content: resp.Content,
			})
			return resp.Content, nil
		}

		p.conversation = append(p.conversation, llm.Message{
			Role:      "assistant",
			ToolCalls: resp.ToolCalls,
		})

		for _, tc := range resp.ToolCalls {
			result := p.executeTool(tc)
			p.conversation = append(p.conversation, llm.Message{
				Role:       "tool",
				Content:    result,
				ToolCallID: tc.ID,
			})
		}
	}

	finalResp, err := provider.Generate(p.ctx, p.conversation, opts)
	if err != nil {
		return "", err
	}

	p.conversation = append(p.conversation, llm.Message{
		Role:    "assistant",
		Content: finalResp.Content,
	})

	return finalResp.Content, nil
}

func (p *Pipeline) executeTool(tc llm.ToolCall) string {
	p.mu.Lock()
	registry := p.toolRegistry
	p.mu.Unlock()

	if registry == nil {
		return fmt.Sprintf("Tool %s not available", tc.Name)
	}

	tool, ok := registry.Get(tc.Name)
	if !ok {
		return fmt.Sprintf("Tool %s not found", tc.Name)
	}

	ctx := tools.NewContext(p.ctx)
	ctx.Speak = func(text string, startListening bool) error {
		return p.speak(text)
	}

	result, err := tool.Execute(ctx, tc.Arguments)
	if err != nil {
		return fmt.Sprintf("Tool error: %v", err)
	}

	return result
}

func (p *Pipeline) speak(text string) error {
	p.mu.Lock()
	provider := p.ttsProvider
	handler := p.audioHandler
	prevState := p.state
	p.state = StateSpeaking
	p.mu.Unlock()

	defer func() {
		p.mu.Lock()
		p.state = prevState
		p.mu.Unlock()
	}()

	if handler == nil {
		p.debugLog("No audio handler, skipping TTS")
		return nil
	}

	result, err := provider.Synthesize(p.ctx, text, tts.Options{})
	if err != nil {
		return err
	}

	chunkSize := 4096
	for i := 0; i < len(result.Audio); i += chunkSize {
		end := i + chunkSize
		isLast := false
		if end >= len(result.Audio) {
			end = len(result.Audio)
			isLast = true
		}

		if err := handler(result.Audio[i:end], isLast); err != nil {
			return err
		}

		time.Sleep(10 * time.Millisecond)
	}

	return nil
}

func (p *Pipeline) Speak(text string) error {
	return p.speak(text)
}

func (p *Pipeline) ClearConversation() {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.conversation = nil
}

func (p *Pipeline) debugLog(format string, args ...any) {
	if p.config.Debug {
		log.Printf("[Pipeline] "+format, args...)
	}
}
