package models

// Challenge message sent to client
type ChallengeMsg struct {
	Type       string `json:"type"`
	Algo       string `json:"algo"`
	Difficulty int    `json:"difficulty"`
	Challenge  string `json:"challenge"`
	ExpiresAt  string `json:"expires_at"`
}

// Solution message from client
type SolutionMsg struct {
	Type  string `json:"type"`
	Nonce string `json:"nonce"`
}

// Success response with quote
type SuccessMsg struct {
	Type  string `json:"type"`
	Quote string `json:"quote"`
}

// Error response
type ErrorMsg struct {
	Type  string `json:"type"`
	Error string `json:"error"`
}
