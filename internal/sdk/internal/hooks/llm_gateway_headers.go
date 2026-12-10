package hooks

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

// llmGatewayHeadersHook makes updateLlmIntegration send `"headers": []` when
// the gateway has no headers in config. The SDK drops empty slices from the
// body, and the API reads a missing `headers` as "leave unchanged", so without
// this, removing every header from HCL would leave them on the gateway.
type llmGatewayHeadersHook struct{}

func (h *llmGatewayHeadersHook) BeforeRequest(
	hookCtx BeforeRequestContext,
	req *http.Request,
) (*http.Request, error) {
	if hookCtx.OperationID != "updateLlmIntegration" || req.Body == nil {
		return req, nil
	}
	body, err := io.ReadAll(req.Body)
	if err != nil {
		return req, fmt.Errorf("read LLM integration update request: %w", err)
	}
	if err := req.Body.Close(); err != nil {
		return req, fmt.Errorf("close LLM integration update request: %w", err)
	}
	out, changed, err := addEmptyGatewayHeaders(body)
	if err != nil {
		return req, err
	}
	if !changed {
		req.Body = io.NopCloser(bytes.NewReader(body))
		return req, nil
	}
	return replaceRequestBody(req, out)
}

func addEmptyGatewayHeaders(body []byte) ([]byte, bool, error) {
	var payload map[string]json.RawMessage
	if err := json.Unmarshal(body, &payload); err != nil {
		return nil, false, fmt.Errorf("decode LLM integration update request: %w", err)
	}
	rawGateway, ok := payload["gateway"]
	if !ok {
		return body, false, nil
	}
	var gateway map[string]json.RawMessage
	if err := json.Unmarshal(rawGateway, &gateway); err != nil || gateway == nil {
		return body, false, nil
	}
	if _, ok := gateway["headers"]; ok {
		return body, false, nil
	}
	gateway["headers"] = json.RawMessage("[]")
	encodedGateway, err := json.Marshal(gateway)
	if err != nil {
		return nil, false, fmt.Errorf("encode LLM integration gateway: %w", err)
	}
	payload["gateway"] = encodedGateway
	out, err := json.Marshal(payload)
	if err != nil {
		return nil, false, fmt.Errorf("encode LLM integration update request: %w", err)
	}
	return out, true, nil
}
