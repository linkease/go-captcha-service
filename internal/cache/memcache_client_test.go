package cache

import (
	"testing"
	"time"
)

func TestMemcacheClientDoesNotRequireRunningServerAtConstruction(t *testing.T) {
	client, err := NewMemcacheClient("127.0.0.1:1", "TEST_KEY:", 60*time.Second, "", "")
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()
	if client.client == nil {
		t.Fatal("memcache client was not initialized")
	}
}
