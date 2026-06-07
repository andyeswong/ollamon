package discovery

import "testing"

func TestParseHexPort(t *testing.T) {
	cases := []struct {
		addr string
		want int
		ok   bool
	}{
		{"0100007F:2EAC", 11948, true},   // 127.0.0.1:11948
		{"00000000:2CAC", 11436, true},   // 0.0.0.0:11436
		{"00000000000000000000000001000000:2CB4", 11444, true}, // tcp6
		{"garbage", 0, false},
		{"0100007F:ZZZZ", 0, false},
	}
	for _, c := range cases {
		got, ok := parseHexPort(c.addr)
		if ok != c.ok || (ok && got != c.want) {
			t.Errorf("parseHexPort(%q) = (%d,%v), want (%d,%v)", c.addr, got, ok, c.want, c.ok)
		}
	}
}

func TestIsOllamaServe(t *testing.T) {
	cases := []struct {
		cmd  string
		want bool
	}{
		{"/usr/local/bin/ollama serve", true},
		{"ollama serve", true},
		{"/usr/local/bin/ollama runner --model /x/gguf serve", true},
		{"ollama run gemma3:27b", false},
		{"/usr/bin/python3 app.py", false},
		{"", false},
	}
	for _, c := range cases {
		if got := isOllamaServe(c.cmd); got != c.want {
			t.Errorf("isOllamaServe(%q) = %v, want %v", c.cmd, got, c.want)
		}
	}
}
