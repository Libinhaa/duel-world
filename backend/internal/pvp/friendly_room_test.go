package pvp

import "testing"

func TestResolveLiveQueueKey(t *testing.T) {
	m, k, priv := resolveLiveQueueKey("friendly", "abc-123")
	if m != "casual" || k != "friendly:abc-123" || !priv {
		t.Fatalf("expected friendly private room, got mode=%q key=%q priv=%v", m, k, priv)
	}
	m, k, priv = resolveLiveQueueKey("casual", "")
	if m != "casual" || k != "casual" || priv {
		t.Fatalf("expected casual public queue, got mode=%q key=%q priv=%v", m, k, priv)
	}
	m, k, priv = resolveLiveQueueKey("ranked", "")
	if m != "ranked" || k != "ranked" || priv {
		t.Fatalf("expected ranked public queue, got mode=%q key=%q priv=%v", m, k, priv)
	}
}
