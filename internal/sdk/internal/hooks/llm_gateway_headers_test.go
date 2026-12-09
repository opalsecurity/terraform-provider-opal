package hooks

import "testing"

func TestAddEmptyGatewayHeaders(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		in      string
		want    string
		changed bool
	}{
		{
			name:    "gateway without headers clears them",
			in:      `{"api_key":"k","gateway":{"base_url":"https://gw.example.com"}}`,
			want:    `{"api_key":"k","gateway":{"base_url":"https://gw.example.com","headers":[]}}`,
			changed: true,
		},
		{
			name: "gateway with headers is left alone",
			in:   `{"gateway":{"base_url":"https://gw.example.com","headers":[{"name":"X-A","value":"v"}]}}`,
			want: `{"gateway":{"base_url":"https://gw.example.com","headers":[{"name":"X-A","value":"v"}]}}`,
		},
		{
			name: "no gateway is left alone",
			in:   `{"api_key":"k"}`,
			want: `{"api_key":"k"}`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			out, changed, err := addEmptyGatewayHeaders([]byte(tt.in))
			if err != nil {
				t.Fatalf("addEmptyGatewayHeaders: %v", err)
			}
			if changed != tt.changed {
				t.Fatalf("changed = %v, want %v", changed, tt.changed)
			}
			if !bytesEqualJSON(out, []byte(tt.want)) {
				t.Fatalf("got %s, want %s", out, tt.want)
			}
		})
	}
}
