package actions

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/Inflowenger/inflow-app-gateway/internal/flomorphic"
	"github.com/Inflowenger/inflow-app-gateway/internal/models"
)

// Result is returned to the embed guest after an action runs.
type Result struct {
	OK     bool            `json:"ok"`
	Kind   string          `json:"kind"`
	Data   json.RawMessage `json:"data,omitempty"`
	Status int             `json:"status,omitempty"`
	Error  string          `json:"error,omitempty"`
}

// Dispatcher runs app actions against FloMorphic or outbound HTTP.
type Dispatcher struct {
	Flo     *flomorphic.Client
	HTTP    *http.Client
	Timeout time.Duration
}

// New builds a dispatcher. Flo may be nil when FloMorphic is not configured.
func New(flo *flomorphic.Client, timeoutSec int) *Dispatcher {
	if timeoutSec <= 0 {
		timeoutSec = 20
	}
	return &Dispatcher{
		Flo:     flo,
		HTTP:    &http.Client{Timeout: time.Duration(timeoutSec) * time.Second},
		Timeout: time.Duration(timeoutSec) * time.Second,
	}
}

// Invoke runs one action definition with the guest payload.
func (d *Dispatcher) Invoke(ctx context.Context, action models.Action, body models.ActionInvokeBody) Result {
	switch action.Kind {
	case models.ActionKindFlow:
		return d.invokeFlow(ctx, action, body)
	case models.ActionKindHTTP:
		return d.invokeHTTP(ctx, action, body)
	default:
		return Result{OK: false, Kind: action.Kind, Error: "unknown action kind"}
	}
}

func (d *Dispatcher) invokeFlow(ctx context.Context, action models.Action, body models.ActionInvokeBody) Result {
	if d.Flo == nil || !d.Flo.Configured() {
		return Result{OK: false, Kind: models.ActionKindFlow, Error: "flomorphic is not configured (set FLOMORPHIC_URL)"}
	}
	if action.Flow == nil {
		return Result{OK: false, Kind: models.ActionKindFlow, Error: "action has no flow binding"}
	}
	data, err := d.Flo.StartProcess(ctx, flomorphic.StartProcessBody{
		FlowID:    action.Flow.FlowID,
		ContextID: action.Flow.ContextID,
		Entry:     body.Entry,
		Meta: map[string]any{
			"source": "inflow-app-gateway",
		},
	})
	if err != nil {
		return Result{OK: false, Kind: models.ActionKindFlow, Error: err.Error()}
	}
	return Result{OK: true, Kind: models.ActionKindFlow, Data: data}
}

func (d *Dispatcher) invokeHTTP(ctx context.Context, action models.Action, body models.ActionInvokeBody) Result {
	if action.HTTP == nil {
		return Result{OK: false, Kind: models.ActionKindHTTP, Error: "action has no http binding"}
	}
	method := strings.ToUpper(strings.TrimSpace(action.HTTP.Method))
	if method == "" {
		method = http.MethodPost
	}

	var rdr io.Reader
	payload := body.Body
	if len(payload) == 0 && body.Entry != nil {
		b, err := json.Marshal(body.Entry)
		if err != nil {
			return Result{OK: false, Kind: models.ActionKindHTTP, Error: err.Error()}
		}
		payload = b
	}
	if len(payload) > 0 {
		rdr = bytes.NewReader(payload)
	}

	req, err := http.NewRequestWithContext(ctx, method, action.HTTP.URL, rdr)
	if err != nil {
		return Result{OK: false, Kind: models.ActionKindHTTP, Error: err.Error()}
	}
	if rdr != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	for k, v := range action.HTTP.Headers {
		req.Header.Set(k, v)
	}
	for k, v := range body.Headers {
		req.Header.Set(k, v)
	}

	res, err := d.HTTP.Do(req)
	if err != nil {
		return Result{OK: false, Kind: models.ActionKindHTTP, Error: err.Error()}
	}
	defer res.Body.Close()

	raw, err := io.ReadAll(io.LimitReader(res.Body, 8<<20))
	if err != nil {
		return Result{OK: false, Kind: models.ActionKindHTTP, Status: res.StatusCode, Error: err.Error()}
	}

	if res.StatusCode >= 300 {
		return Result{
			OK:     false,
			Kind:   models.ActionKindHTTP,
			Status: res.StatusCode,
			Error:  fmt.Sprintf("upstream %s", res.Status),
			Data:   json.RawMessage(rawOrNull(raw)),
		}
	}
	return Result{
		OK:     true,
		Kind:   models.ActionKindHTTP,
		Status: res.StatusCode,
		Data:   json.RawMessage(rawOrNull(raw)),
	}
}

func rawOrNull(b []byte) []byte {
	if len(b) == 0 {
		return []byte("null")
	}
	if !json.Valid(b) {
		enc, _ := json.Marshal(string(b))
		return enc
	}
	return b
}
