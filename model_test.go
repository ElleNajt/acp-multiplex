package main

import (
	"bytes"
	"encoding/json"
	"testing"
)

func TestModelChangeRelay(t *testing.T) {
	for _, tc := range []struct{ method, response, want string }{
		{"session/set_config_option", `"result":{"configOptions":[{"id":"model","currentValue":"b"}]}`, `"currentValue":"b"`},
		{"session/set_model", `"result":{}`, `"currentModelId":"b"`},
		{"session/set_model", `"error":{"code":-32602,"message":"invalid"}`, ""},
	} {
		var sender, peer, replay bytes.Buffer
		p := &Proxy{cache: NewCache(), frontends: []*Frontend{{writer: &sender}, {writer: &peer}}}
		p.pending.Store(int64(1), &PendingRequest{method: tc.method, originalID: json.RawMessage("42"), frontend: p.frontends[0], params: json.RawMessage(`{"sessionId":"s","modelId":"b"}`)})
		line := []byte(`{"jsonrpc":"2.0","id":1,` + tc.response + "}")
		env, err := parseEnvelope(line)
		if err != nil {
			t.Fatal(err)
		}
		p.routeResponseToFrontend(env, line)
		p.cache.Replay(&Frontend{writer: &replay})
		if !json.Valid(sender.Bytes()) || peer.String() != replay.String() || (tc.want == "") != (peer.Len() == 0) || !bytes.Contains(peer.Bytes(), []byte(tc.want)) {
			t.Fatalf("%s: sender=%s peer=%s replay=%s", tc.method, &sender, &peer, &replay)
		}
	}
}
