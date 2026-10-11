package printnext

import (
	"testing"
)

func TestQueueAndHistorySurviveServiceRestart(t *testing.T) {
	config := Config{Password: "test-password", SigningKey: "test-key", Database: t.TempDir() + "/persistent.db"}
	app, err := New(config)
	if err != nil {
		t.Fatal(err)
	}
	completed, _, _ := app.Planning.Add(Model{URL: "https://www.printables.com/model/1-a"})
	if err := app.Planning.Complete(completed.ID); err != nil {
		t.Fatal(err)
	}
	active, _, _ := app.Planning.Add(Model{URL: "https://www.printables.com/model/2-b"})
	if err := app.Close(); err != nil {
		t.Fatal(err)
	}
	reopened, err := New(config)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = reopened.Close() }()
	queue, _ := reopened.Planning.Queue()
	history, _ := reopened.Planning.History()
	if len(queue) != 1 || queue[0].ID != active.ID || len(history) != 1 || history[0].ID != completed.ID {
		t.Fatal("persistent state lost")
	}
}
