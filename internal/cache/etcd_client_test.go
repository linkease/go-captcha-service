package cache

import (
	"testing"
	"time"
)

func TestEtcdClientDoesNotRequireRunningServerAtConstruction(t *testing.T) {
	client, err := NewEtcdClient("127.0.0.1:1, 127.0.0.1:2", "TEST_KEY:", 60*time.Second, "", "")
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()

	endpoints := client.client.Endpoints()
	if len(endpoints) != 2 || endpoints[0] != "127.0.0.1:1" || endpoints[1] != "127.0.0.1:2" {
		t.Fatalf("unexpected endpoints: %v", endpoints)
	}
}
