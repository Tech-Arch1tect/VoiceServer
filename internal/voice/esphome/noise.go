package esphome

import (
	"encoding/binary"
	"fmt"
	"io"
	"net"
	"strings"
	"time"

	"github.com/flynn/noise"
	"github.com/tech-arch1tect/brx/services/logging"
	"go.uber.org/zap"
)

const (
	noisePrologue        = "NoiseAPIInit\x00\x00"
	frameMarkerEncrypted = 0x01
	frameMarkerPlaintext = 0x00
	noiseHello           = "\x01\x00\x00"
)

type NoiseConnection struct {
	conn          net.Conn
	encryptCipher *noise.CipherState
	decryptCipher *noise.CipherState
	serverName    string
	serverMAC     string
	logger        *logging.Service
}

func NewNoiseConnection(conn net.Conn, psk []byte, logger *logging.Service) (*NoiseConnection, error) {
	nc := &NoiseConnection{conn: conn, logger: logger}

	if err := nc.performHandshake(psk); err != nil {
		return nil, fmt.Errorf("handshake failed: %w", err)
	}

	return nc, nil
}

func (nc *NoiseConnection) performHandshake(psk []byte) error {
	cs := noise.NewCipherSuite(
		noise.DH25519,
		noise.CipherChaChaPoly,
		noise.HashSHA256,
	)

	hs, err := noise.NewHandshakeState(noise.Config{
		CipherSuite:           cs,
		Pattern:               noise.HandshakeNN,
		Initiator:             true,
		Prologue:              []byte(noisePrologue),
		PresharedKey:          psk,
		PresharedKeyPlacement: 0,
	})
	if err != nil {
		return fmt.Errorf("failed to create handshake state: %w", err)
	}

	if _, err := nc.conn.Write([]byte(noiseHello)); err != nil {
		return fmt.Errorf("failed to send noise hello: %w", err)
	}
	if nc.logger != nil {
		nc.logger.Debug("Sent noise hello marker")
	}

	clientHandshake, _, _, err := hs.WriteMessage(nil, nil)
	if err != nil {
		return fmt.Errorf("failed to write handshake message: %w", err)
	}
	if nc.logger != nil {
		nc.logger.Debug("Generated client handshake", zap.Int("bytes", len(clientHandshake)))
	}

	framePayload := append([]byte{0x00}, clientHandshake...)
	if err := nc.writeFrame(framePayload); err != nil {
		return fmt.Errorf("failed to send client handshake: %w", err)
	}
	if nc.logger != nil {
		nc.logger.Debug("Sent client handshake frame")
	}

	serverHello, err := nc.readFrame()
	if err != nil {
		return fmt.Errorf("failed to read server hello: %w", err)
	}
	if nc.logger != nil {
		nc.logger.Debug("Received server hello", zap.Int("bytes", len(serverHello)))
	}

	if len(serverHello) == 0 {
		return fmt.Errorf("empty server hello")
	}

	if serverHello[0] != 0x01 {
		return fmt.Errorf("unsupported protocol: %d", serverHello[0])
	}

	nc.parseServerHello(serverHello[1:])
	if nc.logger != nil {
		nc.logger.Debug("Parsed server hello",
			zap.String("serverName", nc.serverName),
			zap.String("serverMAC", nc.serverMAC))
	}

	serverHandshake, err := nc.readFrame()
	if err != nil {
		return fmt.Errorf("failed to read server handshake: %w", err)
	}
	if nc.logger != nil {
		nc.logger.Debug("Received server handshake", zap.Int("bytes", len(serverHandshake)))
	}

	if len(serverHandshake) == 0 {
		return fmt.Errorf("empty server handshake")
	}

	if serverHandshake[0] != 0x00 {
		return fmt.Errorf("handshake error: %s", string(serverHandshake[1:]))
	}

	_, nc.encryptCipher, nc.decryptCipher, err = hs.ReadMessage(nil, serverHandshake[1:])
	if err != nil {
		return fmt.Errorf("failed to process server handshake: %w", err)
	}
	if nc.logger != nil {
		nc.logger.Debug("Noise handshake complete")
	}

	return nil
}

func (nc *NoiseConnection) parseServerHello(data []byte) {
	parts := strings.Split(string(data), "\x00")
	if len(parts) > 0 {
		nc.serverName = parts[0]
	}
	if len(parts) > 1 {
		nc.serverMAC = parts[1]
	}
}

func (nc *NoiseConnection) writeFrame(payload []byte) error {
	frame := make([]byte, 3+len(payload))
	frame[0] = frameMarkerEncrypted
	frame[1] = byte(len(payload) >> 8)
	frame[2] = byte(len(payload) & 0xFF)
	copy(frame[3:], payload)

	_, err := nc.conn.Write(frame)
	return err
}

func (nc *NoiseConnection) readFrame() ([]byte, error) {
	header := make([]byte, 3)
	if _, err := io.ReadFull(nc.conn, header); err != nil {
		return nil, fmt.Errorf("failed to read frame header: %w", err)
	}

	if header[0] != frameMarkerEncrypted {
		if header[0] == frameMarkerPlaintext {
			return nil, fmt.Errorf("device using plaintext mode, encryption required")
		}
		return nil, fmt.Errorf("invalid frame marker: %d", header[0])
	}

	length := (int(header[1]) << 8) | int(header[2])
	if length == 0 {
		return []byte{}, nil
	}

	payload := make([]byte, length)
	if _, err := io.ReadFull(nc.conn, payload); err != nil {
		return nil, fmt.Errorf("failed to read frame payload: %w", err)
	}

	return payload, nil
}

func (nc *NoiseConnection) SendMessage(msgType uint16, data []byte) error {
	payload := make([]byte, 4+len(data))
	payload[0] = byte(msgType >> 8)
	payload[1] = byte(msgType & 0xFF)
	payload[2] = byte(len(data) >> 8)
	payload[3] = byte(len(data) & 0xFF)
	copy(payload[4:], data)

	encrypted, err := nc.encryptCipher.Encrypt(nil, nil, payload)
	if err != nil {
		return fmt.Errorf("encryption failed: %w", err)
	}

	return nc.writeFrame(encrypted)
}

func (nc *NoiseConnection) ReadMessage() (uint16, []byte, error) {
	encrypted, err := nc.readFrame()
	if err != nil {
		return 0, nil, err
	}

	payload, err := nc.decryptCipher.Decrypt(nil, nil, encrypted)
	if err != nil {
		return 0, nil, fmt.Errorf("decryption failed: %w", err)
	}

	if len(payload) < 4 {
		return 0, nil, fmt.Errorf("payload too short: %d bytes", len(payload))
	}

	msgType := binary.BigEndian.Uint16(payload[0:2])
	data := payload[4:]

	return msgType, data, nil
}

func (nc *NoiseConnection) ServerName() string {
	return nc.serverName
}

func (nc *NoiseConnection) ServerMAC() string {
	return nc.serverMAC
}

func (nc *NoiseConnection) SetReadDeadline(t time.Time) error {
	return nc.conn.SetReadDeadline(t)
}

func (nc *NoiseConnection) Close() error {
	return nc.conn.Close()
}
