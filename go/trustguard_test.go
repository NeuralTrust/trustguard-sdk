package trustguard

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"
)

func TestNew_Validation(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name    string
		baseURL string
		apiKey  string
		wantErr bool
	}{
		{name: "valid", baseURL: "https://guard.neuraltrust.ai", apiKey: "key", wantErr: false},
		{name: "trailing slash trimmed", baseURL: "https://guard.neuraltrust.ai/", apiKey: "key", wantErr: false},
		{name: "missing base url", baseURL: "  ", apiKey: "key", wantErr: true},
		{name: "missing api key", baseURL: "https://guard.neuraltrust.ai", apiKey: "", wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			c, err := New(tt.baseURL, tt.apiKey)
			if tt.wantErr {
				if err == nil {
					t.Fatal("expected error, got nil")
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if c.baseURL != "https://guard.neuraltrust.ai" {
				t.Fatalf("baseURL not normalized: %q", c.baseURL)
			}
		})
	}
}

func TestGuard_SendsExpectedRequest(t *testing.T) {
	t.Parallel()
	var got struct {
		path    string
		auth    string
		ct      string
		payload map[string]any
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got.path = r.URL.Path
		got.auth = r.Header.Get("Authorization")
		got.ct = r.Header.Get("Content-Type")
		if err := json.NewDecoder(r.Body).Decode(&got.payload); err != nil {
			t.Errorf("decoding request body: %v", err)
		}
		_ = json.NewEncoder(w).Encode(GuardResponse{Status: "allow"})
	}))
	defer srv.Close()

	c, err := New(srv.URL, "secret-key")
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	req := GuardRequest{
		Payload:    map[string]any{"input": "hello"},
		Direction:  DirectionOutput,
		Protocol:   ProtocolLLM,
		SessionID:  "s-1",
		ConsumerID: "u-1",
		Attributes: map[string]any{"content_type": "text/plain"},
	}
	if _, err := c.Guard(context.Background(), req); err != nil {
		t.Fatalf("Guard: %v", err)
	}

	if got.path != "/v1/evaluate" {
		t.Errorf("path = %q, want /v1/evaluate", got.path)
	}
	if got.auth != "Bearer secret-key" {
		t.Errorf("auth header = %q", got.auth)
	}
	if got.ct != "application/json" {
		t.Errorf("content type = %q", got.ct)
	}
	want := map[string]any{
		"payload":     map[string]any{"input": "hello"},
		"direction":   "output",
		"protocol":    "llm",
		"session_id":  "s-1",
		"consumer_id": "u-1",
		"attributes":  map[string]any{"content_type": "text/plain"},
	}
	if !reflect.DeepEqual(got.payload, want) {
		t.Errorf("payload = %#v, want %#v", got.payload, want)
	}
}

func TestGuard_OmitsEmptyOptionalFields(t *testing.T) {
	t.Parallel()
	var payload map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			t.Errorf("decoding request body: %v", err)
		}
		_ = json.NewEncoder(w).Encode(GuardResponse{Status: "allow"})
	}))
	defer srv.Close()

	c, _ := New(srv.URL, "key")
	if _, err := c.Guard(context.Background(), GuardRequest{Payload: map[string]any{"input": "hi"}}); err != nil {
		t.Fatalf("Guard: %v", err)
	}

	// The server rejects unknown top-level fields, so empty optionals must be absent.
	for _, field := range []string{"direction", "protocol", "session_id", "consumer_id", "attributes"} {
		if _, ok := payload[field]; ok {
			t.Errorf("field %q should be omitted when empty", field)
		}
	}
}

func TestGuard_DecodesResponse(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		body string
		want GuardResponse
	}{
		{
			name: "blocked with findings",
			body: `{"status":"block","transformed_payload":null,"findings":[{"source":{"kind":"detector","plugin":"prompt_guard","detector_id":"d-1","detector_name":"rt-prompt-guard","policy_id":"p-1"},"signal":{"type":"jailbreak","confidence":0.97},"outcome":{"action":"block"},"evidence":{"max_score":0.97,"threshold":0.85,"exceeded_threshold":true}}],"trace_id":"t-1","request_id":"r-1"}`,
			want: GuardResponse{
				Status: "block",
				Findings: []Finding{{
					Source: FindingSource{
						Kind:         "detector",
						Plugin:       "prompt_guard",
						DetectorID:   "d-1",
						DetectorName: "rt-prompt-guard",
						PolicyID:     "p-1",
					},
					Signal:   &FindingSignal{Type: "jailbreak", Confidence: 0.97},
					Outcome:  &FindingOutcome{Action: "block"},
					Evidence: map[string]any{"max_score": 0.97, "threshold": 0.85, "exceeded_threshold": true},
				}},
				TraceID:   "t-1",
				RequestID: "r-1",
			},
		},
		{
			name: "clean with transformed payload",
			body: `{"status":"transform","transformed_payload":{"prompt":"[MASKED]"},"findings":[],"trace_id":"t-2","request_id":"r-2"}`,
			want: GuardResponse{
				Status:             "transform",
				TransformedPayload: map[string]any{"prompt": "[MASKED]"},
				Findings:           []Finding{},
				TraceID:            "t-2",
				RequestID:          "r-2",
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				_, _ = w.Write([]byte(tt.body))
			}))
			defer srv.Close()

			c, _ := New(srv.URL, "key")
			got, err := c.Guard(context.Background(), GuardRequest{Payload: map[string]any{"input": "hi"}})
			if err != nil {
				t.Fatalf("Guard: %v", err)
			}
			if !reflect.DeepEqual(*got, tt.want) {
				t.Errorf("response = %#v, want %#v", *got, tt.want)
			}
			if got.IsBlocked() != (tt.want.Status == StatusBlock) {
				t.Errorf("IsBlocked() = %v for status %q", got.IsBlocked(), got.Status)
			}
		})
	}
}

func TestGuard_APIErrors(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name        string
		status      int
		body        string
		wantMessage string
	}{
		{name: "unauthorized", status: 401, body: `{"error":"invalid API key","trace_id":"t","request_id":"r"}`, wantMessage: "invalid API key"},
		{name: "forbidden", status: 403, body: `{"error":"policy not allowed for this api key","trace_id":"t","request_id":"r"}`, wantMessage: "policy not allowed for this api key"},
		{name: "non-json body", status: 502, body: "bad gateway", wantMessage: "bad gateway"},
		{name: "empty body", status: 500, body: "", wantMessage: "Internal Server Error"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(tt.status)
				_, _ = w.Write([]byte(tt.body))
			}))
			defer srv.Close()

			c, _ := New(srv.URL, "key")
			_, err := c.Guard(context.Background(), GuardRequest{Payload: map[string]any{"input": "hi"}})

			var apiErr *APIError
			if !errors.As(err, &apiErr) {
				t.Fatalf("expected *APIError, got %v", err)
			}
			if apiErr.StatusCode != tt.status {
				t.Errorf("status = %d, want %d", apiErr.StatusCode, tt.status)
			}
			if apiErr.Message != tt.wantMessage {
				t.Errorf("message = %q, want %q", apiErr.Message, tt.wantMessage)
			}
		})
	}
}

func TestGuard_NoVerdict(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		body string
		want APIError
	}{
		{name: "html", body: "<!doctype html><title>Console</title>"},
		{name: "empty body", body: ""},
		{name: "empty object", body: "{}"},
		{name: "null", body: "null"},
		{name: "array", body: "[]"},
		{name: "json from another api", body: `{"message":"ok"}`},
		{name: "empty status", body: `{"status":""}`},
		{name: "status that is not text", body: `{"status":200}`},
		{name: "keeps correlation ids", body: `{"trace_id":"t-4","request_id":"r-4"}`, want: APIError{TraceID: "t-4", RequestID: "r-4"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				_, _ = w.Write([]byte(tt.body))
			}))
			defer srv.Close()

			c, _ := New(srv.URL, "key")
			resp, err := c.Guard(context.Background(), GuardRequest{Payload: map[string]any{"input": "hi"}})

			var apiErr *APIError
			if !errors.As(err, &apiErr) {
				t.Fatalf("expected *APIError, got response %v and error %v", resp, err)
			}
			tt.want.StatusCode = http.StatusOK
			tt.want.Message = noVerdict
			if *apiErr != tt.want {
				t.Errorf("error = %+v, want %+v", *apiErr, tt.want)
			}
		})
	}
}

func TestGuard_UndecodableVerdict(t *testing.T) {
	t.Parallel()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"status":"allow","findings":"x"}`))
	}))
	defer srv.Close()

	c, _ := New(srv.URL, "key")
	if resp, err := c.Guard(context.Background(), GuardRequest{Payload: map[string]any{"input": "hi"}}); err == nil {
		t.Fatalf("expected a decoding error, got response %v", resp)
	}
}

func TestGuard_ReturnsEveryVerdict(t *testing.T) {
	t.Parallel()
	for _, status := range []string{"allow", "report", "skip", "transform", "ask", "block"} {
		t.Run(status, func(t *testing.T) {
			t.Parallel()
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				_, _ = w.Write([]byte(`{"status":"` + status + `","findings":[]}`))
			}))
			defer srv.Close()

			c, _ := New(srv.URL, "key")
			resp, err := c.Guard(context.Background(), GuardRequest{Payload: map[string]any{"input": "hi"}})
			if err != nil {
				t.Fatalf("Guard: %v", err)
			}
			if resp.Status != status {
				t.Errorf("status = %q, want %q", resp.Status, status)
			}
			if resp.IsBlocked() != (status == StatusBlock) {
				t.Errorf("IsBlocked() = %v for %q", resp.IsBlocked(), status)
			}
		})
	}
}

func TestGuard_MissingPayload(t *testing.T) {
	t.Parallel()
	c, _ := New("https://guard.neuraltrust.ai", "key")
	if _, err := c.Guard(context.Background(), GuardRequest{}); err == nil {
		t.Fatal("expected error for missing payload")
	}
}

func TestAddAttachment_EncodesBase64(t *testing.T) {
	t.Parallel()
	req := GuardRequest{Payload: map[string]any{"input": "hi"}}
	req.AddAttachment(Attachment{Filename: "doc.pdf", ContentType: "application/pdf", Data: []byte("hello")})
	req.AddAttachment(Attachment{Filename: "report.txt", ContentType: "text/plain", URL: "https://example.com/report.txt"})

	atts, ok := req.Payload[PayloadAttachments].([]map[string]string)
	if !ok {
		t.Fatalf("payload.attachments has wrong type: %T", req.Payload[PayloadAttachments])
	}
	if len(atts) != 2 {
		t.Fatalf("len = %d, want 2", len(atts))
	}
	wantData := map[string]string{"filename": "doc.pdf", "content_type": "application/pdf", "data": "aGVsbG8="}
	if !reflect.DeepEqual(atts[0], wantData) {
		t.Errorf("attachment[0] = %#v, want %#v", atts[0], wantData)
	}
	wantURL := map[string]string{"filename": "report.txt", "content_type": "text/plain", "url": "https://example.com/report.txt"}
	if !reflect.DeepEqual(atts[1], wantURL) {
		t.Errorf("attachment[1] = %#v, want %#v", atts[1], wantURL)
	}
}
