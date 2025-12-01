package pipeline

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"sync"

	"brx-starter-kit/internal/voice/llm"
	"brx-starter-kit/internal/voice/stt"
	"brx-starter-kit/internal/voice/tools"
	"brx-starter-kit/internal/voice/tts"
	"brx-starter-kit/internal/voice/vad"

	"github.com/tech-arch1tect/brx/services/logging"
	"go.uber.org/zap"
)

var thinkTagsRegex = regexp.MustCompile(`(?s)<think>.*?</think>`)

func stripThinkTags(response string) string {
	result := thinkTagsRegex.ReplaceAllString(response, "")
	return strings.TrimSpace(result)
}

var (
	ErrPipelineNotRunning = errors.New("pipeline not running")
	ErrNoSTTProvider      = errors.New("no STT provider configured")
	ErrNoLLMProvider      = errors.New("no LLM provider configured")
	ErrNoTTSProvider      = errors.New("no TTS provider configured")
)

type Stage string

const (
	StageIdle         Stage = "idle"
	StageListening    Stage = "listening"
	StageTranscribing Stage = "transcribing"
	StageThinking     Stage = "thinking"
	StageSpeaking     Stage = "speaking"
	StageError        Stage = "error"
)

type Event struct {
	Stage Stage
	Data  map[string]string
}

type EventHandler func(event Event)
type SpeakFunc func(text string, startListening bool) error

type Config struct {
	SystemPrompt     string
	MaxToolCalls     int
	SampleRate       int
	AudioChannels    int
	AudioBitDepth    int
	MaxConversations int
	Logger           *logging.Service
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

type Pipeline struct {
	config Config

	vadDetector  vad.Detector
	sttProvider  stt.Provider
	llmProvider  llm.Provider
	ttsProvider  tts.Provider
	toolRegistry *tools.Registry

	mu           sync.Mutex
	stage        Stage
	audioBuffer  *bytes.Buffer
	conversation []llm.Message
	recording    bool

	waitingForFollowUp bool
	followUpChan       chan string

	onEvent EventHandler
	speak   SpeakFunc

	ctx context.Context
}

func New(config Config) *Pipeline {
	return &Pipeline{
		config:       config,
		audioBuffer:  &bytes.Buffer{},
		stage:        StageIdle,
		followUpChan: make(chan string, 1),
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

func (p *Pipeline) SetEventHandler(handler EventHandler) {
	p.onEvent = handler
}

func (p *Pipeline) SetSpeakFunc(speak SpeakFunc) {
	p.speak = speak
}

func (p *Pipeline) Stage() Stage {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.stage
}

func (p *Pipeline) StartSession(sessionID, wakeWord string) {
	p.mu.Lock()
	if p.sttProvider == nil || p.llmProvider == nil || p.ttsProvider == nil {
		p.mu.Unlock()
		if p.config.Logger != nil {
			p.config.Logger.Error("Cannot start session: missing providers",
				zap.Bool("hasSTT", p.sttProvider != nil),
				zap.Bool("hasLLM", p.llmProvider != nil),
				zap.Bool("hasTTS", p.ttsProvider != nil))
		}
		return
	}

	if !p.waitingForFollowUp {
		p.conversation = nil
		if p.config.Logger != nil {
			p.config.Logger.Debug("Cleared conversation history for new session")
		}
	}

	p.audioBuffer.Reset()
	p.recording = true
	p.stage = StageListening

	if p.vadDetector != nil {
		p.vadDetector.Reset()
	}
	p.mu.Unlock()

	p.emitEvent(StageListening, map[string]string{
		"session_id": sessionID,
		"wake_word":  wakeWord,
	})

	if p.config.Logger != nil {
		p.config.Logger.Info("Session started",
			zap.String("sessionID", sessionID),
			zap.String("wakeWord", wakeWord),
			zap.Bool("isFollowUp", p.waitingForFollowUp))
	}
}

func (p *Pipeline) StopSession(abort bool) {
	p.mu.Lock()
	wasRecording := p.recording
	p.recording = false
	p.stage = StageIdle
	p.mu.Unlock()

	if wasRecording && p.config.Logger != nil {
		p.config.Logger.Info("Session stopped", zap.Bool("abort", abort))
	}

	p.emitEvent(StageIdle, map[string]string{
		"abort": fmt.Sprintf("%v", abort),
	})
}

func (p *Pipeline) ProcessAudio(data []byte) bool {
	p.mu.Lock()
	if !p.recording {
		p.mu.Unlock()
		return false
	}
	p.audioBuffer.Write(data)
	p.mu.Unlock()

	if p.vadDetector != nil {
		if p.vadDetector.Process(data) {
			if p.config.Logger != nil {
				p.config.Logger.Info("VAD: Speech ended",
					zap.Float64("durationSeconds", p.vadDetector.SpeechDuration().Seconds()))
			}
			return true
		}
	}

	return false
}

func (p *Pipeline) ProcessPipeline(ctx context.Context) (string, error) {
	p.mu.Lock()
	if !p.recording {
		p.mu.Unlock()
		return "", fmt.Errorf("no active recording")
	}
	p.recording = false
	audioData := make([]byte, p.audioBuffer.Len())
	copy(audioData, p.audioBuffer.Bytes())
	p.audioBuffer.Reset()
	isFollowUp := p.waitingForFollowUp
	p.mu.Unlock()

	if isFollowUp {
		return p.handleFollowUp(ctx, audioData)
	}

	p.ctx = ctx

	return p.runFullPipeline(audioData)
}

func (p *Pipeline) handleFollowUp(ctx context.Context, audioData []byte) (string, error) {
	log := p.config.Logger

	if log != nil {
		log.Info("Processing follow-up audio", zap.Int("audioBytes", len(audioData)))
	}

	transcript, err := p.transcribeWithContext(ctx, audioData)
	if err != nil {
		if log != nil {
			log.Error("Follow-up transcription failed", zap.Error(err))
		}
		p.mu.Lock()
		p.waitingForFollowUp = false
		p.mu.Unlock()
		p.followUpChan <- "[transcription failed]"
		return "", fmt.Errorf("follow-up transcription failed: %w", err)
	}

	if log != nil {
		log.Info("Follow-up transcribed", zap.String("transcript", transcript))
	}

	p.mu.Lock()
	p.waitingForFollowUp = false
	p.mu.Unlock()

	p.followUpChan <- transcript

	return transcript, nil
}

func (p *Pipeline) runFullPipeline(audioData []byte) (string, error) {
	log := p.config.Logger
	var pipelineErr error
	var transcript, response string

	defer func() {
		if pipelineErr != nil {
			p.emitEvent(StageError, map[string]string{
				"error": pipelineErr.Error(),
			})
			if log != nil {
				log.Error("Pipeline failed, emitting error and idle",
					zap.Error(pipelineErr))
			}
		}
		p.emitEvent(StageIdle, map[string]string{
			"text":     transcript,
			"response": response,
			"error":    errorToString(pipelineErr),
		})
		if log != nil {
			log.Info("Pipeline finished",
				zap.String("transcript", transcript),
				zap.String("response", response),
				zap.Bool("hadError", pipelineErr != nil))
		}
	}()

	if len(audioData) == 0 {
		if log != nil {
			log.Info("No audio data to process")
		}
		return "", nil
	}

	p.emitEvent(StageTranscribing, nil)
	if log != nil {
		log.Info("Transcribing audio", zap.Int("audioBytes", len(audioData)))
	}

	transcript, pipelineErr = p.transcribe(audioData)
	if pipelineErr != nil {
		if log != nil {
			log.Error("STT error", zap.Error(pipelineErr))
		}
		return "", fmt.Errorf("transcription failed: %w", pipelineErr)
	}

	if transcript == "" {
		if log != nil {
			log.Info("Empty transcript")
		}
		return "", nil
	}

	if log != nil {
		log.Info("Transcript received", zap.String("transcript", transcript))
	}

	p.emitEvent(StageThinking, map[string]string{
		"text": transcript,
	})
	if log != nil {
		log.Info("Generating response...")
	}

	response, pipelineErr = p.generateResponse(transcript)
	if pipelineErr != nil {
		if log != nil {
			log.Error("LLM error", zap.Error(pipelineErr))
		}
		return "", fmt.Errorf("LLM generation failed: %w", pipelineErr)
	}

	if log != nil {
		log.Info("Response generated", zap.String("response", response))
	}

	p.emitEvent(StageSpeaking, map[string]string{
		"response": response,
	})

	if p.speak != nil {
		if log != nil {
			log.Info("Speaking response...")
		}
		if err := p.speak(response, false); err != nil {
			if log != nil {
				log.Error("Speak error", zap.Error(err))
			}
		}
	}

	return response, nil
}

func errorToString(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}

func (p *Pipeline) transcribe(audioData []byte) (string, error) {
	return p.transcribeWithContext(p.ctx, audioData)
}

func (p *Pipeline) transcribeWithContext(ctx context.Context, audioData []byte) (string, error) {
	p.mu.Lock()
	provider := p.sttProvider
	p.mu.Unlock()

	format := stt.AudioFormat{
		SampleRate:    p.config.SampleRate,
		Channels:      p.config.AudioChannels,
		BitsPerSample: p.config.AudioBitDepth,
		Encoding:      "pcm",
	}

	result, err := provider.Transcribe(ctx, audioData, format, stt.Options{})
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
			content := stripThinkTags(resp.Content)
			p.conversation = append(p.conversation, llm.Message{
				Role:    "assistant",
				Content: content,
			})
			return content, nil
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

	content := stripThinkTags(finalResp.Content)
	p.conversation = append(p.conversation, llm.Message{
		Role:    "assistant",
		Content: content,
	})

	return content, nil
}

func (p *Pipeline) executeTool(tc llm.ToolCall) string {
	log := p.config.Logger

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

	if log != nil {
		log.Info("Executing tool",
			zap.String("toolName", tc.Name),
			zap.String("arguments", tc.Arguments))
	}

	ctx := tools.NewContext(p.ctx)

	p.mu.Lock()
	ctx.ConversationHistory = make([]llm.Message, len(p.conversation))
	copy(ctx.ConversationHistory, p.conversation)
	p.mu.Unlock()

	ctx.Speak = func(text string, startListening bool) error {
		if p.speak != nil {
			return p.speak(text, startListening)
		}
		return nil
	}

	ctx.WaitForUserInput = func() (string, error) {
		p.mu.Lock()
		p.waitingForFollowUp = true
		p.mu.Unlock()

		if log != nil {
			log.Info("Tool waiting for user input...")
		}

		response := <-p.followUpChan

		if log != nil {
			log.Info("Tool received user input", zap.String("response", response))
		}

		return response, nil
	}

	result, err := tool.Execute(ctx, tc.Arguments)
	if err != nil {
		if log != nil {
			log.Error("Tool execution failed",
				zap.String("toolName", tc.Name),
				zap.Error(err))
		}
		return fmt.Sprintf("Tool error: %v", err)
	}

	if log != nil {
		log.Info("Tool execution complete",
			zap.String("toolName", tc.Name),
			zap.String("result", result))
	}

	return result
}

func (p *Pipeline) ClearConversation() {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.conversation = nil
}

func (p *Pipeline) emitEvent(stage Stage, data map[string]string) {
	p.mu.Lock()
	p.stage = stage
	p.mu.Unlock()

	if p.onEvent != nil {
		p.onEvent(Event{
			Stage: stage,
			Data:  data,
		})
	}
}
