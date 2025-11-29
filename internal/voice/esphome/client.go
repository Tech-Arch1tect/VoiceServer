package esphome

import (
	"fmt"
	"log"
	"net"
	"sync"
	"time"
)

const (
	clientInfo      = "VoiceServer"
	apiVersionMajor = 1
	apiVersionMinor = 10
)

type ClientConfig struct {
	Address string
	PSK     []byte
	Debug   bool
}

type VoiceStartHandler func(client *Client, conversationID string, flags uint32, wakeWordPhrase string) int

type VoiceStopHandler func(client *Client, abort bool)

type VoiceAudioHandler func(client *Client, data []byte)

type AnnounceFinishedHandler func(client *Client, success bool)

type Client struct {
	conn     *NoiseConnection
	mu       sync.Mutex
	stopChan chan struct{}
	debug    bool

	voiceStartHandler       VoiceStartHandler
	voiceStopHandler        VoiceStopHandler
	voiceAudioHandler       VoiceAudioHandler
	announceFinishedHandler AnnounceFinishedHandler
}

func (c *Client) debugLog(format string, args ...any) {
	if c.debug {
		log.Printf("[ESPHome] "+format, args...)
	}
}

func NewClient(config ClientConfig) (*Client, error) {
	conn, err := net.DialTimeout("tcp", config.Address, 10*time.Second)
	if err != nil {
		return nil, fmt.Errorf("failed to connect: %w", err)
	}

	noiseConn, err := NewNoiseConnection(conn, config.PSK, config.Debug)
	if err != nil {
		conn.Close()
		return nil, fmt.Errorf("noise handshake failed: %w", err)
	}

	client := &Client{
		conn:     noiseConn,
		stopChan: make(chan struct{}),
		debug:    config.Debug,
	}

	if err := client.hello(); err != nil {
		noiseConn.Close()
		return nil, fmt.Errorf("hello failed: %w", err)
	}

	if err := client.authenticate(); err != nil {
		noiseConn.Close()
		return nil, fmt.Errorf("authenticate failed: %w", err)
	}

	return client, nil
}

func (c *Client) hello() error {
	req := &HelloRequest{
		ClientInfo:      clientInfo,
		APIVersionMajor: apiVersionMajor,
		APIVersionMinor: apiVersionMinor,
	}

	c.debugLog("Sending HelloRequest")
	if err := c.conn.SendMessage(MsgHelloRequest, req.Encode()); err != nil {
		return fmt.Errorf("failed to send hello: %w", err)
	}

	c.debugLog("Waiting for HelloResponse")
	msgType, data, err := c.conn.ReadMessage()
	if err != nil {
		return fmt.Errorf("failed to read hello response: %w", err)
	}

	c.debugLog("Received message type %d", msgType)
	if msgType != MsgHelloResponse {
		return fmt.Errorf("unexpected message type: %d (expected %d)", msgType, MsgHelloResponse)
	}

	resp := &HelloResponse{}
	if err := resp.Decode(data); err != nil {
		return fmt.Errorf("failed to decode hello response: %w", err)
	}

	log.Printf("Hello response: %s (API v%d.%d)", resp.ServerInfo, resp.APIVersionMajor, resp.APIVersionMinor)
	return nil
}

func (c *Client) authenticate() error {
	req := &AuthenticationRequest{}
	encoded := req.Encode()

	c.debugLog("Sending AuthenticationRequest (type=%d, %d bytes payload)", MsgAuthenticationRequest, len(encoded))
	if err := c.conn.SendMessage(MsgAuthenticationRequest, encoded); err != nil {
		return fmt.Errorf("failed to send authentication: %w", err)
	}

	c.debugLog("Authentication sent (not waiting for response with encryption)")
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
	for {
		select {
		case <-c.stopChan:
			return
		default:
		}

		msgType, data, err := c.conn.ReadMessage()
		if err != nil {
			log.Printf("Error reading message: %v", err)
			return
		}

		c.handleMessage(msgType, data)
	}
}

func (c *Client) handleMessage(msgType uint16, data []byte) {
	c.debugLog("Received message type %d (%d bytes)", msgType, len(data))

	switch msgType {
	case MsgPingRequest:
		c.mu.Lock()
		c.conn.SendMessage(MsgPingResponse, nil)
		c.mu.Unlock()

	case MsgVoiceAssistantRequest:
		req := &VoiceAssistantRequest{}
		if err := req.Decode(data); err != nil {
			log.Printf("Failed to decode voice assistant request: %v", err)
			return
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
			log.Printf("Failed to decode voice assistant audio: %v", err)
			return
		}

		if c.voiceAudioHandler != nil && len(audio.Data) > 0 {
			c.voiceAudioHandler(c, audio.Data)
		}

	case MsgVoiceAssistantAnnounceFinished:
		finished := &VoiceAssistantAnnounceFinished{}
		if err := finished.Decode(data); err != nil {
			log.Printf("Failed to decode announce finished: %v", err)
			return
		}

		log.Printf("    [Announce] Finished (success=%v)", finished.Success)
		if c.announceFinishedHandler != nil {
			c.announceFinishedHandler(c, finished.Success)
		}

	case MsgDisconnectRequest:
		log.Println("Device requested disconnect")
		c.Close()

	default:
		c.debugLog("Unhandled message type %d (%d bytes)", msgType, len(data))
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
	c.debugLog("Sending announce request: mediaID=%s, text=%q, startConversation=%v, encoded=%d bytes",
		mediaID, text, startConversation, len(encoded))

	c.mu.Lock()
	defer c.mu.Unlock()

	return c.conn.SendMessage(MsgVoiceAssistantAnnounceRequest, encoded)
}

func (c *Client) Close() error {
	close(c.stopChan)
	return c.conn.Close()
}
