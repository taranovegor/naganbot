package app

import (
	"log"
	"sync"
	"time"

	"github.com/taranovegor/naganbot/service"
)

type yearRecapSender interface {
	AfterGame(chatID int64, now time.Time) error
}

// recapAnnouncer announces the game and then sends the recap in the background if it is due.
type recapAnnouncer struct {
	resultAnnouncer
	recap yearRecapSender

	// sending lets one recap through at a time, because drawing the pictures is slow and takes a lot of memory.
	sending sync.Mutex

	// mu guards stopped and keeps running.Add from racing with running.Wait.
	mu      sync.Mutex
	stopped bool
	running sync.WaitGroup
}

func (a *recapAnnouncer) AnnounceResult(chatID int64, report *service.HitReport) {
	a.resultAnnouncer.AnnounceResult(chatID, report)

	a.mu.Lock()
	defer a.mu.Unlock()
	if a.stopped {
		return
	}

	now := time.Now()
	a.running.Add(1)
	go func() {
		defer a.running.Done()
		safeExecute(func() { a.sendRecap(chatID, now) })
	}()
}

func (a *recapAnnouncer) sendRecap(chatID int64, now time.Time) {
	a.sending.Lock()
	defer a.sending.Unlock()
	if a.isStopped() {
		return
	}

	if err := a.recap.AfterGame(chatID, now); err != nil {
		log.Printf("failed to send year recap to chat %d: %v", chatID, err)
	}
}

func (a *recapAnnouncer) isStopped() bool {
	a.mu.Lock()
	defer a.mu.Unlock()

	return a.stopped
}

// stop drops the recaps that are still waiting and gives the current one up to timeout to finish.
// A dropped recap is due again after the next game.
func (a *recapAnnouncer) stop(timeout time.Duration) {
	a.mu.Lock()
	a.stopped = true
	a.mu.Unlock()

	waitWithTimeout(&a.running, timeout, "year recaps")
}
