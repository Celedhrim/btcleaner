package server

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/Celedhrim/btcleaner/internal/logger"
	"github.com/gorilla/websocket"
)

func TestWebSocketLogsBacklogAndConcurrentBroadcast(t *testing.T) {
	log, err := logger.New("info")
	if err != nil {
		t.Fatal(err)
	}
	s := New(0, "/", "test", nil, nil, log)
	log.SetCallback(s.BroadcastLog)

	const backlog, live, writers = 20, 50, 4
	for i := 0; i < backlog; i++ {
		log.Infof("backlog-%d", i)
	}

	ts := httptest.NewServer(http.HandlerFunc(s.handleWebSocketLogs))
	defer ts.Close()

	conn, _, err := websocket.DefaultDialer.Dial("ws"+strings.TrimPrefix(ts.URL, "http"), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()

	// Concurrent producers exercise the single-writer guarantee (run with -race)
	var wg sync.WaitGroup
	for w := 0; w < writers; w++ {
		wg.Add(1)
		go func(w int) {
			defer wg.Done()
			for i := 0; i < live; i++ {
				log.Infof("live-%d-%d", w, i)
			}
		}(w)
	}
	wg.Wait()

	seen := map[string]int{}
	want := backlog + live*writers
	conn.SetReadDeadline(time.Now().Add(5 * time.Second))
	for count := 0; count < want; {
		var entry logger.LogEntry
		if err := conn.ReadJSON(&entry); err != nil {
			t.Fatalf("read after %d/%d entries: %v", count, want, err)
		}
		if strings.HasPrefix(entry.Message, "backlog-") || strings.HasPrefix(entry.Message, "live-") {
			seen[entry.Message]++
			count++
		}
	}

	for i := 0; i < backlog; i++ {
		if n := seen[fmt.Sprintf("backlog-%d", i)]; n != 1 {
			t.Errorf("backlog-%d received %d times", i, n)
		}
	}
	for w := 0; w < writers; w++ {
		for i := 0; i < live; i++ {
			if n := seen[fmt.Sprintf("live-%d-%d", w, i)]; n != 1 {
				t.Errorf("live-%d-%d received %d times", w, i, n)
			}
		}
	}
}
