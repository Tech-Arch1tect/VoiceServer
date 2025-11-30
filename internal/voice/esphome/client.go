package esphome

import (
	"fmt"
	"net"
	"sync"
	"time"

	"github.com/tech-arch1tect/brx/services/logging"
	"go.uber.org/zap"
)

const (
	clientInfo      = "VoiceServer"
	apiVersionMajor = 1
	apiVersionMinor = 10
)

type ClientConfig struct {
	Address string
	PSK     []byte
	Logger  *logging.Service
}

type VoiceStartHandler func(client *Client, conversationID string, flags uint32, wakeWordPhrase string) int

type VoiceStopHandler func(client *Client, abort bool)

type VoiceAudioHandler func(client *Client, data []byte)

type AnnounceFinishedHandler func(client *Client, success bool)

type DisconnectHandler func(client *Client, err error)

type Client struct {
	conn     *NoiseConnection
	mu       sync.Mutex
	stopChan chan struct{}
	logger   *logging.Service

	voiceStartHandler       VoiceStartHandler
	voiceStopHandler        VoiceStopHandler
	voiceAudioHandler       VoiceAudioHandler
	announceFinishedHandler AnnounceFinishedHandler
	disconnectHandler       DisconnectHandler
}

func NewClient(config ClientConfig) (*Client, error) {
	if config.Logger != nil {
		config.Logger.Info("Connecting to ESPHome device", zap.String("address", config.Address))
	}

	conn, err := net.DialTimeout("tcp", config.Address, 10*time.Second)
	if err != nil {
		return nil, fmt.Errorf("failed to connect: %w", err)
	}

	if config.Logger != nil {
		config.Logger.Info("TCP connection established, performing noise handshake")
	}

	noiseConn, err := NewNoiseConnection(conn, config.PSK, config.Logger)
	if err != nil {
		conn.Close()
		return nil, fmt.Errorf("noise handshake failed: %w", err)
	}

	client := &Client{
		conn:     noiseConn,
		stopChan: make(chan struct{}),
		logger:   config.Logger,
	}

	if config.Logger != nil {
		config.Logger.Info("Noise handshake complete, sending hello")
	}

	if err := client.hello(); err != nil {
		noiseConn.Close()
		return nil, fmt.Errorf("hello failed: %w", err)
	}

	if err := client.authenticate(); err != nil {
		noiseConn.Close()
		return nil, fmt.Errorf("authenticate failed: %w", err)
	}

	if config.Logger != nil {
		config.Logger.Info("ESPHome client connected successfully")
	}

	return client, nil
}

func (c *Client) hello() error {
	req := &HelloRequest{
		ClientInfo:      clientInfo,
		APIVersionMajor: apiVersionMajor,
		APIVersionMinor: apiVersionMinor,
	}

	if c.logger != nil {
		c.logger.Debug("Sending HelloRequest")
	}
	if err := c.conn.SendMessage(MsgHelloRequest, req.Encode()); err != nil {
		return fmt.Errorf("failed to send hello: %w", err)
	}

	if c.logger != nil {
		c.logger.Debug("Waiting for HelloResponse")
	}
	msgType, data, err := c.conn.ReadMessage()
	if err != nil {
		return fmt.Errorf("failed to read hello response: %w", err)
	}

	if c.logger != nil {
		c.logger.Debug("Received message", zap.Uint16("msgType", msgType))
	}
	if msgType != MsgHelloResponse {
		return fmt.Errorf("unexpected message type: %d (expected %d)", msgType, MsgHelloResponse)
	}

	resp := &HelloResponse{}
	if err := resp.Decode(data); err != nil {
		return fmt.Errorf("failed to decode hello response: %w", err)
	}

	if c.logger != nil {
		c.logger.Info("Hello response received",
			zap.String("serverInfo", resp.ServerInfo),
			zap.Uint32("apiVersionMajor", resp.APIVersionMajor),
			zap.Uint32("apiVersionMinor", resp.APIVersionMinor))
	}
	return nil
}

func (c *Client) authenticate() error {
	req := &AuthenticationRequest{}
	encoded := req.Encode()

	if c.logger != nil {
		c.logger.Debug("Sending AuthenticationRequest",
			zap.Uint16("msgType", MsgAuthenticationRequest),
			zap.Int("payloadBytes", len(encoded)))
	}
	if err := c.conn.SendMessage(MsgAuthenticationRequest, encoded); err != nil {
		return fmt.Errorf("failed to send authentication: %w", err)
	}

	if c.logger != nil {
		c.logger.Debug("Authentication sent (not waiting for response with encryption)")
	}
	return nil
}

func (c *Client) DeviceInfo() (*DeviceInfoResponse, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	req := &DeviceInfoRequest{}
	if err := c.conn.SendMessage(MsgDeviceInfoRequest, req.Encode()); err != nil {
		return nil, fmt.Errorf("failed to send device info request: %w", err)
	}

	msgType, data, err := c.conn.ReadMessage()
	if err != nil {
		return nil, fmt.Errorf("failed to read device info response: %w", err)
	}

	if msgType != MsgDeviceInfoResponse {
		return nil, fmt.Errorf("unexpected message type: %d (expected %d)", msgType, MsgDeviceInfoResponse)
	}

	resp := &DeviceInfoResponse{}
	if err := resp.Decode(data); err != nil {
		return nil, fmt.Errorf("failed to decode device info response: %w", err)
	}

	return resp, nil
}

func (c *Client) SubscribeVoiceAssistant(
	startHandler VoiceStartHandler,
	stopHandler VoiceStopHandler,
	audioHandler VoiceAudioHandler,
) error {
	c.voiceStartHandler = startHandler
	c.voiceStopHandler = stopHandler
	c.voiceAudioHandler = audioHandler

	req := &SubscribeVoiceAssistantRequest{
		Subscribe: true,
		Flags:     VoiceAssistantSubscribeFlagAPIAudio,
	}

	c.mu.Lock()
	if err := c.conn.SendMessage(MsgSubscribeVoiceAssistant, req.Encode()); err != nil {
		c.mu.Unlock()
		return fmt.Errorf("failed to send subscribe request: %w", err)
	}
	c.mu.Unlock()

	go c.messageLoop()

	return nil
}

func (c *Client) messageLoop() {
	var disconnectErr error

	defer func() {
		if c.disconnectHandler != nil {
			c.disconnectHandler(c, disconnectErr)
		}
	}()

	for {
		select {
		case <-c.stopChan:
			return
		default:
		}

		msgType, data, err := c.conn.ReadMessage()
		if err != nil {
			if c.logger != nil {
				c.logger.Error("Error reading message, connection lost", zap.Error(err))
			}
			disconnectErr = err
			return
		}

		c.handleMessage(msgType, data)
	}
}

func (c *Client) OnDisconnect(handler DisconnectHandler) {
	c.disconnectHandler = handler
}

func (c *Client) handleMessage(msgType uint16, data []byte) {
	if c.logger != nil {
		c.logger.Debug("Received message",
			zap.Uint16("msgType", msgType),
			zap.Int("dataBytes", len(data)))
	}

	switch msgType {
	case MsgPingRequest:
		c.mu.Lock()
		c.conn.SendMessage(MsgPingResponse, nil)
		c.mu.Unlock()

	case MsgVoiceAssistantRequest:
		req := &VoiceAssistantRequest{}
		if err := req.Decode(data); err != nil {
			if c.logger != nil {
				c.logger.Error("Failed to decode voice assistant request", zap.Error(err))
			}
			return
		}

		if c.logger != nil {
			c.logger.Info("Voice assistant request",
				zap.Bool("start", req.Start),
				zap.String("conversationID", req.ConversationID),
				zap.String("wakeWordPhrase", req.WakeWordPhrase),
				zap.Uint32("flags", req.Flags))
		}

		if req.Start {
			if c.voiceStartHandler != nil {
				port := c.voiceStartHandler(c, req.ConversationID, req.Flags, req.WakeWordPhrase)

				resp := &VoiceAssistantResponse{
					Port:  uint32(port),
					Error: false,
				}
				c.mu.Lock()
				c.conn.SendMessage(MsgVoiceAssistantResponse, resp.Encode())
				c.mu.Unlock()
			}
		} else {
			if c.voiceStopHandler != nil {
				abort := req.Flags&1 != 0
				c.voiceStopHandler(c, abort)
			}
		}

	case MsgVoiceAssistantAudio:
		audio := &VoiceAssistantAudio{}
		if err := audio.Decode(data); err != nil {
			if c.logger != nil {
				c.logger.Error("Failed to decode voice assistant audio", zap.Error(err))
			}
			return
		}

		if c.voiceAudioHandler != nil && len(audio.Data) > 0 {
			c.voiceAudioHandler(c, audio.Data)
		}

	case MsgVoiceAssistantAnnounceFinished:
		finished := &VoiceAssistantAnnounceFinished{}
		if err := finished.Decode(data); err != nil {
			if c.logger != nil {
				c.logger.Error("Failed to decode announce finished", zap.Error(err))
			}
			return
		}

		if c.logger != nil {
			c.logger.Info("Announce finished", zap.Bool("success", finished.Success))
		}
		if c.announceFinishedHandler != nil {
			c.announceFinishedHandler(c, finished.Success)
		}

	case MsgDisconnectRequest:
		if c.logger != nil {
			c.logger.Info("Device requested disconnect")
		}
		c.Close()

	default:
		if c.logger != nil {
			c.logger.Debug("Unhandled message type",
				zap.Uint16("msgType", msgType),
				zap.Int("dataBytes", len(data)))
		}
	}
}

func (c *Client) SendVoiceAssistantEvent(eventType uint32, eventData map[string]string) error {
	resp := &VoiceAssistantEventResponse{
		EventType: eventType,
	}

	for name, value := range eventData {
		resp.Data = append(resp.Data, VoiceAssistantEventData{
			Name:  name,
			Value: value,
		})
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	return c.conn.SendMessage(MsgVoiceAssistantEventResponse, resp.Encode())
}

func (c *Client) SendVoiceAssistantAudio(data []byte, end bool) error {
	audio := &VoiceAssistantAudio{
		Data: data,
		End:  end,
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	return c.conn.SendMessage(MsgVoiceAssistantAudio, audio.Encode())
}

func (c *Client) SetAnnounceFinishedHandler(handler AnnounceFinishedHandler) {
	c.announceFinishedHandler = handler
}

func (c *Client) SendAnnounce(mediaID string, text string, startConversation bool) error {
	req := &VoiceAssistantAnnounceRequest{
		MediaID:           mediaID,
		Text:              text,
		StartConversation: startConversation,
	}

	encoded := req.Encode()
	if c.logger != nil {
		c.logger.Info("Sending announce request",
			zap.String("mediaID", mediaID),
			zap.String("text", text),
			zap.Bool("startConversation", startConversation),
			zap.Int("encodedBytes", len(encoded)))
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	return c.conn.SendMessage(MsgVoiceAssistantAnnounceRequest, encoded)
}

func (c *Client) Close() error {
	close(c.stopChan)
	return c.conn.Close()
}
