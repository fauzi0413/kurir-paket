package dispatcher

import (
	"math/rand"
	"sync"
	"time"
)

// Dispatcher mengelola penugasan rumah target secara thread-safe per akun pemain tanpa duplikasi beruntun
type Dispatcher struct {
	mu                    sync.Mutex
	lastDeliveredByPlayer map[string]int
	rng                   *rand.Rand
}

// NewDispatcher menginisialisasi dispatcher baru
func NewDispatcher() *Dispatcher {
	return &Dispatcher{
		lastDeliveredByPlayer: make(map[string]int),
		rng:                   rand.New(rand.NewSource(time.Now().UnixNano())),
	}
}

// NextTargetHouse memilih rumah berikutnya secara acak untuk playerID tertentu tanpa mengulang rumah terakhirnya
func (d *Dispatcher) NextTargetHouse(playerID string, houseIds []int) int {
	d.mu.Lock()
	defer d.mu.Unlock()

	if len(houseIds) == 0 {
		return -1
	}
	if len(houseIds) == 1 {
		d.lastDeliveredByPlayer[playerID] = houseIds[0]
		return houseIds[0]
	}

	lastID, hasLast := d.lastDeliveredByPlayer[playerID]
	candidates := make([]int, 0, len(houseIds))
	for _, id := range houseIds {
		if !hasLast || id != lastID {
			candidates = append(candidates, id)
		}
	}

	if len(candidates) == 0 {
		candidates = houseIds
	}

	picked := candidates[d.rng.Intn(len(candidates))]
	d.lastDeliveredByPlayer[playerID] = picked
	return picked
}

// Reset mereset riwayat pengantaran terakhir untuk playerID tertentu
func (d *Dispatcher) Reset(playerID string) {
	d.mu.Lock()
	defer d.mu.Unlock()
	delete(d.lastDeliveredByPlayer, playerID)
}
