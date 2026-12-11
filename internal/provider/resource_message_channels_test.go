package provider

import (
	"encoding/json"
	"slices"
	"testing"

	"github.com/opalsecurity/terraform-provider-opal/v3/internal/sdk/models/shared"
)

func TestResourceMessageChannelListUnmarshal(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		body string
		want []string
	}{
		{
			name: "channels",
			body: `{"channels":[{"message_channel_id":"c1","name":"a","remote_id":"A","third_party_provider":"SLACK","is_private":false},{"message_channel_id":"c2"}]}`,
			want: []string{"c1", "c2"},
		},
		{name: "empty channels", body: `{"channels":[]}`, want: []string{}},
		{name: "null channels", body: `{"channels":null}`, want: []string{}},
		{name: "missing channels", body: `{}`, want: []string{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			var got shared.ResourceMessageChannelList
			if err := json.Unmarshal([]byte(tt.body), &got); err != nil {
				t.Fatalf("unmarshal: %v", err)
			}
			if !slices.Equal(got.MessageChannelIds, tt.want) {
				t.Fatalf("got %v, want %v", got.MessageChannelIds, tt.want)
			}
		})
	}
}
