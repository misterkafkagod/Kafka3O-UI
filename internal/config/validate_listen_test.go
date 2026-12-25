package config

import "testing"

func TestValidateListenAllowsPlainHTTPOnlyOnLoopback(t *testing.T) {
	accepted := []Listener{
		{Address: "127.0.0.1:5173"}, {Address: "[::1]:5173"}, {Address: "localhost:5173"},
		{Address: ":5443", CertFile: "tls.crt", KeyFile: "tls.key"},
		{Address: "0.0.0.0:5443", CertFile: "tls.crt", KeyFile: "tls.key"},
	}
	for _, listener := range accepted {
		if err := ValidateListen(listener); err != nil {
			t.Fatalf("%+v refused: %v", listener, err)
		}
	}
	refused := []Listener{
		{Address: ":5173"}, {Address: "0.0.0.0:5173"}, {Address: "10.0.0.5:5173"}, {Address: "kafka.example.org:80"},
		{Address: "[::]:5173"}, {Address: ":5443", CertFile: "tls.crt"}, {Address: ":5443", KeyFile: "tls.key"},
		{Address: "bad"}, {Address: "127.0.0.1:0"}, {Address: "127.0.0.1:http"}, {Address: "127.0.0.1:70000"},
	}
	for _, listener := range refused {
		if err := ValidateListen(listener); err == nil {
			t.Fatalf("%+v accepted", listener)
		}
	}
}
