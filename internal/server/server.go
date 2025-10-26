package server

import (
	"bufio"
	"context"
	"io"
	"log"
	"net"
	"sync"
	"time"

	"word-of-wisdom/internal/pkg/config"
	"word-of-wisdom/internal/pkg/models"
	"word-of-wisdom/internal/pkg/pow"
	"word-of-wisdom/internal/proto"
	"word-of-wisdom/internal/quotes"
)

type Server struct {
	config *config.Config

	activeChallenges sync.Map
	connectionLimit  chan struct{}
	ctx              context.Context
	cancel           context.CancelFunc
}

func NewServer(config *config.Config, maxConcurrent int) *Server {
	if maxConcurrent <= 0 {
		maxConcurrent = 10000
	}

	ctx, cancel := context.WithCancel(context.Background())

	return &Server{
		config:          config,
		connectionLimit: make(chan struct{}, maxConcurrent),
		ctx:             ctx,
		cancel:          cancel,
	}
}

func (s *Server) Shutdown() {
	log.Println("Server shutdown initiated...")
	s.cancel()
}

func (s *Server) ListenAndServe() error {
	ln, err := net.Listen("tcp", s.config.Address)
	if err != nil {
		return err
	}
	defer ln.Close()

	log.Printf("Listening on %s address with difficulty=%d, ttl=%s", s.config.Address, s.config.Difficulty, s.config.TTL)

	go s.cleanupExpiredChallenges()

	connChan := make(chan net.Conn, 1)
	errChan := make(chan error, 1)

	go func() {
		for {
			conn, err := ln.Accept()
			if err != nil {
				errChan <- err
				return
			}
			connChan <- conn
		}
	}()

	for {
		select {
		case <-s.ctx.Done():
			log.Println("Server stopping, closing listener...")
			return nil
		case conn := <-connChan:
			select {
			case s.connectionLimit <- struct{}{}:
				go func() {
					defer func() { <-s.connectionLimit }()
					s.handleConn(conn)
				}()
			default:
				log.Printf("Connection limit reached, rejecting: %s", conn.RemoteAddr())
				conn.Close()
			}
		case err := <-errChan:
			if err != nil {
				log.Printf("accept: %v", err)
			}
		}
	}
}

func (s *Server) handleConn(conn net.Conn) {
	defer conn.Close()

	// Check context cancellation
	select {
	case <-s.ctx.Done():
		log.Printf("Connection cancelled due to shutdown: %s", conn.RemoteAddr())
		return
	default:
	}

	if s.config.WriteTimeout > 0 {
		conn.SetWriteDeadline(time.Now().Add(s.config.WriteTimeout))
	}

	// 1) Generate challenge and send to client
	raw, b64, err := pow.NewChallenge(32)
	if err != nil {
		proto.WriteJSONLine(conn, models.ErrorMsg{Type: "error", Error: "server error"})
		return
	}

	exp := time.Now().Add(s.config.TTL)
	s.activeChallenges.Store(b64, exp)

	challenge := models.ChallengeMsg{
		Type:       "challenge",
		Algo:       "sha256-leading-zeros",
		Difficulty: s.config.Difficulty,
		Challenge:  b64,
		ExpiresAt:  exp.UTC().Format(time.RFC3339),
	}

	if err := proto.WriteJSONLine(conn, challenge); err != nil {
		log.Printf("failed to send challenge: %v", err)
		return
	}

	// 2) Receive solution from client
	if s.config.ReadTimeout > 0 {
		conn.SetReadDeadline(time.Now().Add(s.config.ReadTimeout))
	}

	lr := io.LimitReader(conn, proto.MaxLineBytes)
	br := bufio.NewReader(lr)

	var solution models.SolutionMsg
	if err := proto.ReadJSONLine(br, &solution); err != nil {
		proto.WriteJSONLine(conn, models.ErrorMsg{Type: "error", Error: "invalid solution"})
		return
	}

	if solution.Type != "solution" || solution.Nonce == "" {
		proto.WriteJSONLine(conn, models.ErrorMsg{Type: "error", Error: "bad message"})
		return
	}

	// 3) Verify solution
	value, exists := s.activeChallenges.LoadAndDelete(b64)

	if !exists {
		proto.WriteJSONLine(conn, models.ErrorMsg{Type: "error", Error: "challenge expired or already used"})
		return
	}

	expTime, ok := value.(time.Time)
	if !ok || time.Now().After(expTime) {
		proto.WriteJSONLine(conn, models.ErrorMsg{Type: "error", Error: "challenge expired"})
		return
	}

	if !pow.VerifySolution(raw, solution.Nonce, s.config.Difficulty) {
		proto.WriteJSONLine(conn, models.ErrorMsg{Type: "error", Error: "invalid proof of work"})
		return
	}

	// 4) Send success response with quote
	quote := quotes.GetRandomQuote()
	success := models.SuccessMsg{
		Type:  "success",
		Quote: quote,
	}

	if err := proto.WriteJSONLine(conn, success); err != nil {
		log.Printf("failed to send success response: %v", err)
		return
	}

	log.Printf("Successfully served quote to client: %s", conn.RemoteAddr())
}

func (s *Server) cleanupExpiredChallenges() {
	ticker := time.NewTicker(s.config.TTL)
	defer ticker.Stop()

	for {
		select {
		case <-s.ctx.Done():
			log.Println("Cleanup goroutine stopped")
			return
		case <-ticker.C:
			deletedCount := 0
			now := time.Now()

			s.activeChallenges.Range(func(key, value interface{}) bool {
				if exp, ok := value.(time.Time); ok && now.After(exp) {
					s.activeChallenges.Delete(key)
					deletedCount++
				}
				return true
			})

			if deletedCount > 0 {
				log.Printf("Cleaned up %d expired challenges", deletedCount)
			}
		}
	}
}
