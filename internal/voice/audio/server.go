package audio

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"sync"
	"time"

	"github.com/tech-arch1tect/brx/services/logging"
	"go.uber.org/zap"
)

type Server struct {
	port int
	host string
	url  string

	mu        sync.RWMutex
	audioData []byte

	server  *http.Server
	started bool
	logger  *logging.Service
}

func NewServer(port int, host string, logger *logging.Service) *Server {
	if host == "" {
		host = getLocalIP()
	}
	return &Server{
		port:   port,
		host:   host,
		url:    fmt.Sprintf("http://%s:%d/audio.flac", host, port),
		logger: logger,
	}
}

func (s *Server) URL() string {
	return s.url
}

func (s *Server) Start() error {
	s.mu.Lock()
	if s.started {
		s.mu.Unlock()
		return nil
	}
	s.started = true
	s.mu.Unlock()

	mux := http.NewServeMux()
	mux.HandleFunc("/audio.flac", s.handleAudioRequest)

	s.server = &http.Server{
		Addr:    fmt.Sprintf(":%d", s.port),
		Handler: mux,
	}

	go func() {
		if err := s.server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			if s.logger != nil {
				s.logger.Error("Audio server error", zap.Error(err))
			}
		}
	}()

	if s.logger != nil {
		s.logger.Info("Audio server started", zap.String("url", s.url))
	}

	return nil
}

func (s *Server) Stop() error {
	s.mu.Lock()
	if !s.started {
		s.mu.Unlock()
		return nil
	}
	s.started = false
	s.mu.Unlock()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	return s.server.Shutdown(ctx)
}

func (s *Server) SetAudio(data []byte) {
	s.mu.Lock()
	s.audioData = data
	s.mu.Unlock()
}

func (s *Server) handleAudioRequest(w http.ResponseWriter, r *http.Request) {
	s.mu.RLock()
	data := s.audioData
	s.mu.RUnlock()

	if len(data) == 0 {
		http.Error(w, "No audio available", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "audio/flac")
	w.Header().Set("Content-Length", fmt.Sprintf("%d", len(data)))
	w.Write(data)

	if s.logger != nil {
		s.logger.Debug("Served audio", zap.Int("bytes", len(data)))
	}
}

func getLocalIP() string {
	conn, err := net.Dial("udp", "8.8.8.8:80")
	if err != nil {
		return "127.0.0.1"
	}
	defer conn.Close()

	localAddr := conn.LocalAddr().(*net.UDPAddr)
	return localAddr.IP.String()
}
