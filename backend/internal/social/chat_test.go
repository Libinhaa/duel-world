package social

import "testing"

func TestNormalizeChatChannel(t *testing.T) {
	for _, valid := range []string{"global", "TRADE", " Guild ", "dm"} {
		if _, err := normalizeChatChannel(valid); err != nil {
			t.Fatalf("expected %q to be valid, got err: %v", valid, err)
		}
	}
	if _, err := normalizeChatChannel("whisper"); err == nil {
		t.Fatalf("expected invalid channel error")
	}
}

func TestNormalizeChatLang(t *testing.T) {
	if got := normalizeChatLang("pt-br"); got != "pt-BR" {
		t.Fatalf("expected pt-BR, got %q", got)
	}
	if got := normalizeChatLang("ES"); got != "es" {
		t.Fatalf("expected es, got %q", got)
	}
	if got := normalizeChatLang("fr"); got != "all" {
		t.Fatalf("expected all fallback, got %q", got)
	}
}
