package app

import (
	"testing"
	"time"

	"github.com/taranovegor/naganbot/service"
)

type fakeRecapSender struct {
	started chan int64
	release chan struct{}
}

func (s *fakeRecapSender) AfterGame(chatID int64, _ time.Time) error {
	s.started <- chatID
	<-s.release
	if chatID < 0 {
		panic("broken recap")
	}
	return nil
}

func newTestRecapAnnouncer() (*recapAnnouncer, *fakeAnnouncer, *fakeRecapSender) {
	announcer := &fakeAnnouncer{}
	sender := &fakeRecapSender{started: make(chan int64, 10), release: make(chan struct{})}
	return &recapAnnouncer{resultAnnouncer: announcer, recap: sender}, announcer, sender
}

func waitForRecap(t *testing.T, sender *fakeRecapSender) int64 {
	t.Helper()
	select {
	case chatID := <-sender.started:
		return chatID
	case <-time.After(2 * time.Second):
		t.Fatal("expected a recap to start")
		return 0
	}
}

func TestRecapAnnouncerDoesNotHoldBackOtherGames(t *testing.T) {
	a, announcer, sender := newTestRecapAnnouncer()

	a.AnnounceResult(1, &service.HitReport{})
	waitForRecap(t, sender)
	a.AnnounceResult(2, &service.HitReport{})

	if len(announcer.chatID) != 2 {
		t.Fatalf("expected both results while the first recap is being sent, got %v", announcer.chatID)
	}
	select {
	case chatID := <-sender.started:
		t.Fatalf("expected one recap at a time, but the recap of chat %d started", chatID)
	case <-time.After(50 * time.Millisecond):
	}

	close(sender.release)
	if chatID := waitForRecap(t, sender); chatID != 2 {
		t.Fatalf("expected the recap of chat 2, got %d", chatID)
	}
	a.stop(2 * time.Second)
}

func TestRecapAnnouncerSurvivesAPanic(t *testing.T) {
	a, _, sender := newTestRecapAnnouncer()
	close(sender.release)

	a.AnnounceResult(-1, &service.HitReport{})
	waitForRecap(t, sender)
	a.AnnounceResult(2, &service.HitReport{})
	if chatID := waitForRecap(t, sender); chatID != 2 {
		t.Fatalf("expected the recap of chat 2, got %d", chatID)
	}
	a.stop(2 * time.Second)
}

func TestRecapAnnouncerStopDropsWaitingRecaps(t *testing.T) {
	a, _, sender := newTestRecapAnnouncer()

	a.AnnounceResult(1, &service.HitReport{})
	waitForRecap(t, sender)
	a.AnnounceResult(2, &service.HitReport{})

	a.stop(10 * time.Millisecond)
	a.AnnounceResult(3, &service.HitReport{})
	close(sender.release)
	a.running.Wait()

	if len(sender.started) != 0 {
		t.Fatalf("expected no recap after the stop, got one for chat %d", <-sender.started)
	}
}
