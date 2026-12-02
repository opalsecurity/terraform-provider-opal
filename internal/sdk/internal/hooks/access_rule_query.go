package hooks

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
)

// accessRuleQueryHook bridges the Terraform string attribute and the REST object.
//
// Terraform exposes `query` as a JSON-encoded string (jsonencode(...)) so the
// recursive OpalNodeQueryBody schema does not explode Speakeasy's terraform
// generator. The public API still expects/returns a JSON object. This hook
// expands the string on write and collapses the object on read so the SDK's
// *string model round-trips cleanly.
//
// Write semantics match REST: at least one of ruleClauses / query; both AND.
// REST PUT omits a side to clear it; query / rule_clauses are optional-only in
// TF so omit plans null and matches that. Empty GET ruleClauses
// ({"when":{"clauses":[]}}) are left alone — the API returns that shell for
// OQ-only rules and treats an empty shell next to query as absent on PUT.
// Refresh still nil-guards RuleClauses because the SDK field is a nullable
// pointer. Drops an explicit null query. Real tag selectors next to a TF query
// string are kept (hybrid AND).
type accessRuleQueryHook struct{}

var (
	_ beforeRequestHook = (*accessRuleQueryHook)(nil)
	_ afterSuccessHook  = (*accessRuleQueryHook)(nil)
)

var accessRuleQueryWriteOps = map[string]struct{}{
	"create_access_rule": {},
	"update_access_rule": {},
}

var accessRuleQueryReadOps = map[string]struct{}{
	"create_access_rule": {},
	"update_access_rule": {},
	"get_access_rule":    {},
	"get_access_rules":   {},
}

func (h *accessRuleQueryHook) BeforeRequest(
	hookCtx BeforeRequestContext,
	req *http.Request,
) (*http.Request, error) {
	if _, ok := accessRuleQueryWriteOps[hookCtx.OperationID]; !ok || req.Body == nil {
		return req, nil
	}

	body, err := io.ReadAll(req.Body)
	if err != nil {
		return req, fmt.Errorf("read access-rule request: %w", err)
	}
	if err := req.Body.Close(); err != nil {
		return req, fmt.Errorf("close access-rule request: %w", err)
	}

	rewritten, changed, err := prepareAccessRuleWriteBody(body)
	if err != nil {
		return req, err
	}
	if !changed {
		req.Body = io.NopCloser(bytes.NewReader(body))
		return req, nil
	}

	req.Body = io.NopCloser(bytes.NewReader(rewritten))
	req.ContentLength = int64(len(rewritten))
	req.GetBody = func() (io.ReadCloser, error) {
		return io.NopCloser(bytes.NewReader(rewritten)), nil
	}
	return req, nil
}

func (h *accessRuleQueryHook) AfterSuccess(
	hookCtx AfterSuccessContext,
	res *http.Response,
) (*http.Response, error) {
	if _, ok := accessRuleQueryReadOps[hookCtx.OperationID]; !ok {
		return res, nil
	}
	if res == nil || res.Body == nil || res.Body == http.NoBody {
		return res, nil
	}
	if !strings.Contains(res.Header.Get("Content-Type"), "json") {
		return res, nil
	}

	body, err := io.ReadAll(res.Body)
	_ = res.Body.Close()
	res.Body = io.NopCloser(bytes.NewReader(body))
	if err != nil {
		return res, fmt.Errorf("read access-rule response: %w", err)
	}
	if !bytes.Contains(body, []byte(`"query"`)) && !bytes.Contains(body, []byte(`"ruleClauses"`)) {
		return res, nil
	}

	rewritten, changed, err := normalizeAccessRuleReadBody(body)
	if err != nil || !changed {
		return res, nil
	}

	res.Body = io.NopCloser(bytes.NewReader(rewritten))
	res.ContentLength = int64(len(rewritten))
	if res.Header.Get("Content-Length") != "" {
		res.Header.Set("Content-Length", strconv.Itoa(len(rewritten)))
	}
	return res, nil
}

// prepareAccessRuleWriteBody expands a TF query string into a REST object and
// aligns the body with REST at-least-one / AND / PUT-omit semantics.
func prepareAccessRuleWriteBody(body []byte) ([]byte, bool, error) {
	var payload map[string]json.RawMessage
	if err := json.Unmarshal(body, &payload); err != nil {
		return nil, false, fmt.Errorf("decode access-rule request: %w", err)
	}

	changed := false

	raw, hasQuery := payload["query"]

	if hasQuery && len(raw) > 0 {
		switch {
		case bytes.Equal(raw, []byte("null")):
			// Optional-only TF may serialize explicit null; omit so PUT clears OQ.
			delete(payload, "query")
			changed = true
		case raw[0] == '"':
			// Expand TF jsonencode(...) string into a REST object.
			var encoded string
			if err := json.Unmarshal(raw, &encoded); err != nil {
				return nil, false, fmt.Errorf("decode access-rule query string: %w", err)
			}
			if !json.Valid([]byte(encoded)) {
				return nil, false, fmt.Errorf("access-rule query is not valid JSON")
			}
			// jsonencode(null) → the string "null"; treat like omit, not {"query":null}.
			if encoded == "null" {
				delete(payload, "query")
				changed = true
			} else {
				payload["query"] = json.RawMessage(encoded)
				changed = true
			}
		}
	}

	if !changed {
		return body, false, nil
	}
	out, err := json.Marshal(payload)
	if err != nil {
		return nil, false, fmt.Errorf("encode access-rule request: %w", err)
	}
	return out, true, nil
}

// normalizeAccessRuleReadBody collapses query objects to strings. Empty GET
// ruleClauses are kept so TF state matches the API's required shell.
func normalizeAccessRuleReadBody(body []byte) ([]byte, bool, error) {
	decoder := json.NewDecoder(bytes.NewReader(body))
	decoder.UseNumber()

	var payload any
	if err := decoder.Decode(&payload); err != nil {
		return nil, false, nil
	}

	changed := collapseQueryObjects(payload)
	if !changed {
		return body, false, nil
	}

	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(payload); err != nil {
		return nil, false, nil
	}
	return bytes.TrimSuffix(buf.Bytes(), []byte("\n")), true, nil
}

// collapseAccessRuleQueryObjects is kept for unit tests that only exercise
// query object→string collapsing.
func collapseAccessRuleQueryObjects(body []byte) ([]byte, bool, error) {
	return normalizeAccessRuleReadBody(body)
}

func collapseQueryObjects(node any) bool {
	changed := false
	switch value := node.(type) {
	case map[string]any:
		if raw, ok := value["query"]; ok {
			if obj, isObj := raw.(map[string]any); isObj {
				encoded, err := json.Marshal(obj)
				if err == nil {
					value["query"] = string(encoded)
					changed = true
				}
			}
		}
		for _, child := range value {
			if collapseQueryObjects(child) {
				changed = true
			}
		}
	case []any:
		for _, child := range value {
			if collapseQueryObjects(child) {
				changed = true
			}
		}
	}
	return changed
}
