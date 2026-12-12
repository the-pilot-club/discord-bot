package leveling

import (
	"runtime"
	"sync"
	"testing"

	controllers "tpc-discord-bot/controllers/levels"
)

// Each storage operation is atomic, but reads and writes are separate requests.
type concurrentStore struct {
	fakeLeaderboardXpStore
	mu    sync.Mutex
	total int
}

func (s *concurrentStore) FindUserStats(_, _ string) (*controllers.UserStats, bool, error) {
	s.mu.Lock()
	total := s.total
	s.mu.Unlock()
	runtime.Gosched()
	return &controllers.UserStats{TotalXp: total}, true, nil
}
func (s *concurrentStore) UpdateUserXpState(_ string, _, _, total, _ int, _ string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.total = total
	return nil
}
func TestConcurrentAwards(t *testing.T) {
	store := new(concurrentStore)
	var wg sync.WaitGroup
	for range 100 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, err := awardXp(store, "guild", "member", 1, nil); err != nil {
				t.Error(err)
			}
		}()
	}
	wg.Wait()
	if store.total != 100 {
		t.Fatalf("100 awards of 1 XP produced %d XP", store.total)
	}
}

func TestLevelBoundaries(t *testing.T) {
	for level := 1; level <= 500; level++ {
		total := TotalXpForLevel(level)
		up := ApplyXpDelta(total-1, 1)
		down := ApplyXpDelta(total, -1)
		if up.After.Level != level || up.After.CurrentXp != 0 || down.After != up.Before || down.Before != up.After {
			t.Fatalf("level %d: %+v %+v", level, up, down)
		}
	}
}
