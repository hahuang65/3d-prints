package printnext

import (
	"testing"
)

func TestActiveIdentityPreventsDuplicateModelsButAllowsDistinctProfiles(t *testing.T) {
	app := testApp(t)
	first, _, err := app.Planning.Add(Model{URL: "https://makerworld.com/en/models/12-bin#profileId-1"})
	if err != nil {
		t.Fatal(err)
	}
	duplicate, reused, err := app.Planning.Add(Model{URL: "https://makerworld.com/en/models/12-other#profileId-1"})
	if err != nil {
		t.Fatal(err)
	}
	if !reused || duplicate.ID != first.ID {
		t.Fatal("duplicate added")
	}
	_, reused, err = app.Planning.Add(Model{URL: "https://makerworld.com/en/models/12-bin#profileId-2"})
	if err != nil || reused {
		t.Fatal("distinct profile rejected")
	}
}

func TestEquivalentGenericLinksReuseTheActiveQueueEntry(t *testing.T) {
	for _, links := range [][]string{
		{"https://Models.Example/item#first", "https://models.example:443/item#second"},
		{"https://models.example/item#first", "https://models.example:0443/item#second"},
		{"http://Models.Example/item#first", "http://models.example:80/item#second"},
		{"http://models.example/item#first", "http://models.example:0080/item#second"},
		{"https://models.example", "https://models.example/"},
	} {
		app := testApp(t)
		first, _, err := app.Planning.Add(Model{URL: links[0]})
		if err != nil {
			t.Fatal(err)
		}
		duplicate, reused, err := app.Planning.Add(Model{URL: links[1]})
		if err != nil {
			t.Fatal(err)
		}
		if !reused || duplicate.ID != first.ID {
			t.Fatalf("equivalent links created separate entries: %q and %q", links[0], links[1])
		}
	}
}

func TestGenericIdentityDropsNumericDefaultPortWithoutChangingSourceLink(t *testing.T) {
	model, err := Normalize(Model{URL: "https://Models.Example:0443/item#profile"})
	if err != nil {
		t.Fatal(err)
	}
	if model.URL != "https://models.example:0443/item#profile" || model.Identity != "https://models.example/item" {
		t.Fatalf("normalized model: %+v", model)
	}
}

func TestRemovingUnfinishedEntryLeavesNoHistory(t *testing.T) {
	app := testApp(t)
	entry, _, _ := app.Planning.Add(Model{URL: "https://www.printables.com/model/34-clip"})
	if err := app.Planning.Remove(entry.ID); err != nil {
		t.Fatal(err)
	}
	queue, _ := app.Planning.Queue()
	history, _ := app.Planning.History()
	if len(queue) != 0 || len(history) != 0 {
		t.Fatal("removed entry survived")
	}
}

func TestReorderingPersistsTheSelectedPriority(t *testing.T) {
	app := testApp(t)
	first, _, _ := app.Planning.Add(Model{URL: "https://www.printables.com/model/1-a"})
	second, _, _ := app.Planning.Add(Model{URL: "https://www.printables.com/model/2-b"})
	if err := app.Planning.Reorder([]int64{second.ID, first.ID}); err != nil {
		t.Fatal(err)
	}
	entries, _ := app.Planning.Queue()
	if entries[0].ID != second.ID {
		t.Fatal("order not saved")
	}
}

func TestReorderRejectsIncompleteOrRepeatedEntries(t *testing.T) {
	app := testApp(t)
	first, _, _ := app.Planning.Add(Model{URL: "https://www.printables.com/model/1-a"})
	second, _, _ := app.Planning.Add(Model{URL: "https://www.printables.com/model/2-b"})
	for _, ids := range [][]int64{{first.ID}, {first.ID, first.ID}, {first.ID, 999}} {
		if app.Planning.Reorder(ids) == nil {
			t.Fatalf("accepted %v", ids)
		}
	}
	entries, _ := app.Planning.Queue()
	if entries[0].ID != first.ID || entries[1].ID != second.ID {
		t.Fatal("changed invalid order")
	}
}

func TestCompletedPrintLeavesQueueAndBecomesNewestHistory(t *testing.T) {
	app := testApp(t)
	first, _, _ := app.Planning.Add(Model{URL: "https://www.printables.com/model/1-a"})
	second, _, _ := app.Planning.Add(Model{URL: "https://www.printables.com/model/2-b"})
	if err := app.Planning.Complete(first.ID); err != nil {
		t.Fatal(err)
	}
	if err := app.Planning.Complete(second.ID); err != nil {
		t.Fatal(err)
	}
	queue, _ := app.Planning.Queue()
	history, _ := app.Planning.History()
	if len(queue) != 0 || len(history) != 2 || history[0].ID != second.ID || history[0].Completed == "" {
		t.Fatalf("history: %+v", history)
	}
}

func TestFailedCompletionKeepsQueueAndHistoryUnchanged(t *testing.T) {
	app := testApp(t)
	if _, _, err := app.Planning.Add(Model{URL: "https://www.printables.com/model/1-a"}); err != nil {
		t.Fatal(err)
	}
	if app.Planning.Complete(999) == nil {
		t.Fatal("missing entry accepted")
	}
	queue, _ := app.Planning.Queue()
	history, _ := app.Planning.History()
	if len(queue) != 1 || len(history) != 0 {
		t.Fatal("failed completion changed state")
	}
}

func TestCompletionRollsBackWhenCompactionFails(t *testing.T) {
	app := testApp(t)
	first, _, err := app.Planning.Add(Model{URL: "https://www.printables.com/model/1-a"})
	if err != nil {
		t.Fatal(err)
	}
	second, _, err := app.Planning.Add(Model{URL: "https://www.printables.com/model/2-b"})
	if err != nil {
		t.Fatal(err)
	}
	_, err = app.db.Exec(`CREATE TEMP TRIGGER fail_active_compaction
		BEFORE UPDATE OF position ON entries
		WHEN OLD.completed='' AND NEW.completed=''
		BEGIN
			SELECT RAISE(FAIL, 'controlled compaction failure');
		END`)
	if err != nil {
		t.Fatal(err)
	}

	if app.Planning.Complete(first.ID) == nil {
		t.Fatal("completion succeeded despite compaction failure")
	}
	queue, err := app.Planning.Queue()
	if err != nil {
		t.Fatal(err)
	}
	history, err := app.Planning.History()
	if err != nil {
		t.Fatal(err)
	}
	if len(queue) != 2 || queue[0].ID != first.ID || queue[1].ID != second.ID || len(history) != 0 {
		t.Fatalf("completion was not rolled back: queue=%+v history=%+v", queue, history)
	}
}

func TestRequeuePreservesCompletedHistory(t *testing.T) {
	app := testApp(t)
	entry, _, _ := app.Planning.Add(Model{URL: "https://www.printables.com/model/1-a"})
	if err := app.Planning.Complete(entry.ID); err != nil {
		t.Fatal(err)
	}
	requeued, _, err := app.Planning.Requeue(entry.ID)
	if err != nil {
		t.Fatal(err)
	}
	history, _ := app.Planning.History()
	if len(history) != 1 || requeued.ID == entry.ID {
		t.Fatal("history replaced")
	}
}

func TestDeletingHistoryDoesNotRemoveRequeuedPrint(t *testing.T) {
	app := testApp(t)
	entry, _, _ := app.Planning.Add(Model{URL: "https://www.printables.com/model/1-a"})
	if err := app.Planning.Complete(entry.ID); err != nil {
		t.Fatal(err)
	}
	if _, _, err := app.Planning.Requeue(entry.ID); err != nil {
		t.Fatal(err)
	}
	if err := app.Planning.Delete(entry.ID); err != nil {
		t.Fatal(err)
	}
	history, _ := app.Planning.History()
	queue, _ := app.Planning.Queue()
	if len(history) != 0 || len(queue) != 1 {
		t.Fatal("wrong record deleted")
	}
}

func TestModelLinksPersistAtQueueTail(t *testing.T) {
	app := testApp(t)
	first, _, err := app.Planning.Add(Model{URL: "https://makerworld.com/en/models/12-bin"})
	if err != nil {
		t.Fatal(err)
	}
	second, _, err := app.Planning.Add(Model{URL: "https://www.printables.com/model/34-clip"})
	if err != nil {
		t.Fatal(err)
	}
	entries, err := app.Planning.Queue()
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 2 || entries[0].ID != first.ID || entries[1].ID != second.ID {
		t.Fatalf("queue: %+v", entries)
	}
}
