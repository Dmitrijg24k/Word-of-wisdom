package client

import (
	"bufio"
	"encoding/base64"
	"fmt"
	"log"
	"net"
	"time"

	"word-of-wisdom/internal/pkg/models"
	"word-of-wisdom/internal/pkg/pow"
	"word-of-wisdom/internal/proto"
)

type Client struct {
	address string
	timeout time.Duration
}

func NewClient(address string, timeout time.Duration) *Client {
	return &Client{
		address: address,
		timeout: timeout,
	}
}

func (c *Client) ConnectAndSolve() (string, error) {
	// Connect to server
	conn, err := net.DialTimeout("tcp", c.address, c.timeout)
	if err != nil {
		return "", fmt.Errorf("failed to connect to server: %w", err)
	}
	defer conn.Close()

	conn.SetReadDeadline(time.Now().Add(c.timeout))

	br := bufio.NewReader(conn)
	var challenge models.ChallengeMsg
	if err := proto.ReadJSONLine(br, &challenge); err != nil {
		return "", fmt.Errorf("failed to read challenge: %w", err)
	}

	if challenge.Type != "challenge" {
		return "", fmt.Errorf("unexpected message type: %s", challenge.Type)
	}

	log.Printf("Received challenge with difficulty %d and expires at %s",
		challenge.Difficulty, challenge.ExpiresAt)

	challengeBytes, err := base64.StdEncoding.DecodeString(challenge.Challenge)
	if err != nil {
		return "", fmt.Errorf("failed to decode challenge: %w", err)
	}

	log.Printf("Solving challenge with difficulty %d...", challenge.Difficulty)
	start := time.Now()

	nonce, err := pow.SolveChallenge(challengeBytes, challenge.Difficulty)
	if err != nil {
		return "", fmt.Errorf("failed to solve challenge: %w", err)
	}

	duration := time.Since(start)
	log.Printf("Challenge solved in %v with nonce: %s", duration, nonce)

	solution := models.SolutionMsg{
		Type:  "solution",
		Nonce: nonce,
	}
	if err := proto.WriteJSONLine(conn, solution); err != nil {
		return "", fmt.Errorf("failed to send solution: %w", err)
	}

	var response models.SuccessMsg
	if err := proto.ReadJSONLine(br, &response); err != nil {
		var errorMsg models.ErrorMsg
		if err2 := proto.ReadJSONLine(br, &errorMsg); err2 == nil {
			return "", fmt.Errorf("server error: %s", errorMsg.Error)
		}
		return "", fmt.Errorf("failed to read response: %w", err)
	}

	if response.Type != "success" {
		return "", fmt.Errorf("unexpected response type: %s", response.Type)
	}

	return response.Quote, nil
}
