//go:build nofirebase
// +build nofirebase

// Package fcm is a minimal client for the FCM HTTP v1 API.
//
// It is used by the "nofirebase" build in place of the Firebase Admin SDK.
// The Admin SDK cannot be used piecemeal: messaging.NewClient requires a
// *internal.MessagingConfig from an internal package, so importing the
// messaging subpackage forces a dependency on the whole SDK (firestore,
// storage, auth, db, gRPC, ...), which adds tens of megabytes to the binary.
//
// The wire format implemented here is the public, versioned REST API:
// POST https://fcm.googleapis.com/v1/projects/{project}/messages:send
package fcm

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/rand/v2"
	"net/http"
	"os"
	"sync"
	"time"

	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"
)

const (
	// Scope is the OAuth2 scope required to send messages through FCM.
	Scope = "https://www.googleapis.com/auth/firebase.messaging"

	// endpointTemplate is the v1 send endpoint. FCM is a versioned module
	// ("fcm:v1"), so this contract is not expected to change incompatibly.
	endpointTemplate = "https://fcm.googleapis.com/v1/projects/%s/messages:send"

	// maxTokensPerMessage mirrors the Admin SDK limit per multicast send.
	maxTokensPerMessage = 500

	// sendConcurrency mirrors the Admin SDK worker pool size.
	sendConcurrency = 50

	// maxRetries bounds the exponential back-off for retryable failures.
	maxRetries = 3
)

// ErrorCode is an FCM error code taken from the "FcmError" detail of an
// error response. CodeUnspecified means no FcmError detail was present.
type ErrorCode string

const (
	CodeUnspecified       ErrorCode = ""
	CodeUnregistered      ErrorCode = "UNREGISTERED"
	CodeSenderIDMismatch  ErrorCode = "SENDER_ID_MISMATCH"
	CodeQuotaExceeded     ErrorCode = "QUOTA_EXCEEDED"
	CodeUnavailable       ErrorCode = "UNAVAILABLE"
	CodeInternal          ErrorCode = "INTERNAL"
	CodeInvalidArgument   ErrorCode = "INVALID_ARGUMENT"
	CodeAuthenticationErr ErrorCode = "UNAUTHENTICATED"
)

// IsUnregistered reports whether the token is no longer valid and should be
// deleted from the database.
func (c ErrorCode) IsUnregistered() bool { return c == CodeUnregistered }

// IsRetryable reports whether the failure is transient, so the same message
// may be retried later.
//
// See https://firebase.google.com/docs/cloud-messaging/error-codes
func (c ErrorCode) IsRetryable() bool {
	switch c {
	case CodeUnavailable, CodeInternal, CodeQuotaExceeded:
		return true
	default:
		return false
	}
}

// Notification is a transport-agnostic push payload. The domain type
// (enums.PushNotification) is converted into this before sending.
type Notification struct {
	Title string
	Body  string
}

// Message is a single message addressed to one registration token.
type Message struct {
	Token        string
	Notification Notification
	// Link is sent as the webpush FCM option so that clicking the
	// notification in the browser navigates to it.
	Link string
}

// Client sends messages through the FCM HTTP v1 API.
type Client struct {
	projectID  string
	tokenSrc   oauth2.TokenSource
	httpClient *http.Client
}

// NewClient builds a Client from a service account JSON file. The project ID
// is read from the credentials, so it does not need separate configuration.
func NewClient(credentialsFile string) (*Client, error) {
	raw, err := os.ReadFile(credentialsFile)
	if err != nil {
		return nil, fmt.Errorf("failed to read firebase credentials: %w", err)
	}

	creds, err := google.CredentialsFromJSON(context.Background(), raw, Scope)
	if err != nil {
		return nil, fmt.Errorf("failed to parse firebase credentials: %w", err)
	}

	if creds.ProjectID == "" {
		return nil, errors.New("firebase credentials contain no project id")
	}

	return &Client{
		projectID:  creds.ProjectID,
		tokenSrc:   creds.TokenSource,
		httpClient: &http.Client{Timeout: 30 * time.Second},
	}, nil
}

// request is the FCM v1 send request envelope.
type request struct {
	Message message `json:"message"`
}

type message struct {
	Token        string            `json:"token,omitempty"`
	Notification *notification     `json:"notification,omitempty"`
	Webpush      *webpushConfig    `json:"webpush,omitempty"`
	Data         map[string]string `json:"data,omitempty"`
}

type notification struct {
	Title string `json:"title,omitempty"`
	Body  string `json:"body,omitempty"`
}

type webpushConfig struct {
	FCMOptions *webpushFCMOptions `json:"fcm_options,omitempty"`
}

type webpushFCMOptions struct {
	Link string `json:"link,omitempty"`
}

// errorResponse mirrors the Google API error envelope.
type errorResponse struct {
	Error struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
		Status  string `json:"status"`
		Details []struct {
			Type      string `json:"@type"`
			ErrorCode string `json:"errorCode"`
		} `json:"details"`
	} `json:"error"`
}

// Send sends the message to a single registration token, retrying transient
// failures with exponential back-off.
func (c *Client) Send(ctx context.Context, m Message) SendResponse {
	payload, err := json.Marshal(&request{Message: message{
		Token: m.Token,
		Notification: &notification{
			Title: m.Notification.Title,
			Body:  m.Notification.Body,
		},
		Webpush: &webpushConfig{
			FCMOptions: &webpushFCMOptions{Link: m.Link},
		},
	}})
	if err != nil {
		return SendResponse{Err: fmt.Errorf("failed to encode message: %w", err)}
	}

	var last SendResponse
	for attempt := 0; attempt <= maxRetries; attempt++ {
		if attempt > 0 {
			if err := sleepCtx(ctx, backoff(attempt)); err != nil {
				return SendResponse{Err: err}
			}
		}

		last = c.sendOnce(ctx, payload)
		if last.Success || !last.Code.IsRetryable() {
			return last
		}
	}

	return last
}

func (c *Client) sendOnce(ctx context.Context, payload []byte) SendResponse {
	token, err := c.tokenSrc.Token()
	if err != nil {
		return SendResponse{Err: fmt.Errorf("failed to obtain access token: %w", err)}
	}

	url := fmt.Sprintf(endpointTemplate, c.projectID)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(payload))
	if err != nil {
		return SendResponse{Err: fmt.Errorf("failed to build request: %w", err)}
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token.AccessToken)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		// Transport failures are transient by nature.
		return SendResponse{Code: CodeUnavailable, Err: err}
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return SendResponse{Code: CodeUnavailable, Err: err}
	}

	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return SendResponse{
			Code: parseErrorCode(body),
			Err:  fmt.Errorf("fcm request failed with status %d", resp.StatusCode),
		}
	}

	return SendResponse{Success: true}
}

// SendEachForMulticast sends one message per token concurrently and returns
// the responses in the same order as the input tokens. This mirrors the
// Admin SDK's SendEachForMulticast, which is also a client-side fan-out
// because HTTP v1 has no multicast endpoint.
func (c *Client) SendEachForMulticast(ctx context.Context, msg Message, tokens []string) []SendResponse {
	if len(tokens) > maxTokensPerMessage {
		tokens = tokens[:maxTokensPerMessage]
	}

	responses := make([]SendResponse, len(tokens))
	if len(tokens) == 0 {
		return responses
	}

	type job struct {
		index int
		token string
	}

	jobs := make(chan job, len(tokens))
	var wg sync.WaitGroup

	workers := sendConcurrency
	if workers > len(tokens) {
		workers = len(tokens)
	}

	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := range jobs {
				single := msg
				single.Token = j.token
				responses[j.index] = c.Send(ctx, single)
			}
		}()
	}

	for i, t := range tokens {
		jobs <- job{index: i, token: t}
	}
	close(jobs)

	wg.Wait()

	return responses
}

// parseErrorCode extracts the FcmError code from a Google API error body,
// falling back to the canonical status when no FcmError detail is present.
func parseErrorCode(body []byte) ErrorCode {
	var e errorResponse
	if err := json.Unmarshal(body, &e); err != nil {
		return CodeUnspecified
	}

	for _, d := range e.Error.Details {
		if d.ErrorCode != "" {
			return ErrorCode(d.ErrorCode)
		}
	}

	return ErrorCode(e.Error.Status)
}

// backoff returns the delay before the given 1-based retry attempt, with
// jitter so that many recipients do not retry in lock-step.
func backoff(attempt int) time.Duration {
	d := time.Second << (attempt - 1)
	if d <= 0 {
		d = time.Second
	}
	return d + time.Duration(rand.Int64N(int64(time.Second)))
}

// sleepCtx waits for d, or returns early if ctx is done.
func sleepCtx(ctx context.Context, d time.Duration) error {
	timer := time.NewTimer(d)
	defer timer.Stop()

	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}

// SendResponse is the result of sending to a single token.
type SendResponse struct {
	// Success reports whether FCM accepted the message.
	Success bool
	// Code carries the FCM error code when Success is false.
	Code ErrorCode
	// Err holds the transport/parse error when Success is false.
	Err error
}

// IsUnregistered reports whether the token should be removed from storage.
func (r SendResponse) IsUnregistered() bool {
	return !r.Success && r.Code.IsUnregistered()
}
