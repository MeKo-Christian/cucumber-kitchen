package state

import (
	"sync"
	"time"
)

// TimerType represents the type of timer
type TimerType int

const (
	GameTimer TimerType = iota
	DishTimer
)

// Timer represents a countdown timer
type Timer struct {
	mu              sync.RWMutex
	duration        time.Duration
	remaining       time.Duration
	startTime       time.Time
	pausedAt        time.Time
	paused          bool
	running         bool
	timerType       TimerType
	onExpire        func()
	stopChan        chan bool
}

// NewTimer creates a new timer with the given duration
func NewTimer(duration time.Duration, timerType TimerType) *Timer {
	return &Timer{
		duration:  duration,
		remaining: duration,
		timerType: timerType,
		stopChan:  make(chan bool, 1),
	}
}

// Start starts the timer countdown
func (t *Timer) Start() {
	t.mu.Lock()
	defer t.mu.Unlock()

	if t.running {
		return
	}

	t.startTime = time.Now()
	t.running = true
	t.paused = false

	// Start background ticker
	go t.tick()
}

// tick is the background goroutine that updates the timer
func (t *Timer) tick() {
	ticker := time.NewTicker(100 * time.Millisecond)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			t.mu.Lock()
			if !t.running || t.paused {
				t.mu.Unlock()
				continue
			}

			elapsed := time.Since(t.startTime)
			t.remaining = t.duration - elapsed

			if t.remaining <= 0 {
				t.remaining = 0
				t.running = false
				callback := t.onExpire
				t.mu.Unlock()

				// Call expiration callback if set
				if callback != nil {
					callback()
				}
				return
			}
			t.mu.Unlock()

		case <-t.stopChan:
			return
		}
	}
}

// Pause pauses the timer
func (t *Timer) Pause() {
	t.mu.Lock()
	defer t.mu.Unlock()

	if !t.running || t.paused {
		return
	}

	t.pausedAt = time.Now()
	elapsed := t.pausedAt.Sub(t.startTime)
	t.remaining = t.duration - elapsed
	t.paused = true
}

// Resume resumes a paused timer
func (t *Timer) Resume() {
	t.mu.Lock()
	defer t.mu.Unlock()

	if !t.running || !t.paused {
		return
	}

	// Adjust start time to account for paused period
	pausedDuration := time.Since(t.pausedAt)
	t.startTime = t.startTime.Add(pausedDuration)
	t.paused = false
}

// Stop stops the timer completely
func (t *Timer) Stop() {
	t.mu.Lock()
	defer t.mu.Unlock()

	if !t.running {
		return
	}

	t.running = false
	t.paused = false

	// Signal the ticker to stop
	select {
	case t.stopChan <- true:
	default:
	}
}

// Reset resets the timer to its initial duration
func (t *Timer) Reset() {
	t.mu.Lock()
	defer t.mu.Unlock()

	wasRunning := t.running

	// Stop the timer if running
	if t.running {
		t.running = false
		select {
		case t.stopChan <- true:
		default:
		}
	}

	t.remaining = t.duration
	t.paused = false

	// Restart if it was running before
	if wasRunning {
		t.mu.Unlock()
		t.Start()
		t.mu.Lock()
	}
}

// ResetWithDuration resets the timer with a new duration
func (t *Timer) ResetWithDuration(newDuration time.Duration) {
	t.mu.Lock()
	defer t.mu.Unlock()

	wasRunning := t.running

	// Stop the timer if running
	if t.running {
		t.running = false
		select {
		case t.stopChan <- true:
		default:
		}
	}

	t.duration = newDuration
	t.remaining = newDuration
	t.paused = false

	// Restart if it was running before
	if wasRunning {
		t.mu.Unlock()
		t.Start()
		t.mu.Lock()
	}
}

// Remaining returns the remaining time
func (t *Timer) Remaining() time.Duration {
	t.mu.RLock()
	defer t.mu.RUnlock()

	if !t.running {
		return t.remaining
	}

	if t.paused {
		return t.remaining
	}

	elapsed := time.Since(t.startTime)
	remaining := t.duration - elapsed
	if remaining < 0 {
		return 0
	}
	return remaining
}

// RemainingSeconds returns the remaining time in seconds (rounded)
func (t *Timer) RemainingSeconds() int {
	remaining := t.Remaining()
	seconds := int(remaining.Seconds())
	if seconds < 0 {
		return 0
	}
	return seconds
}

// Elapsed returns the elapsed time since the timer started
func (t *Timer) Elapsed() time.Duration {
	t.mu.RLock()
	defer t.mu.RUnlock()

	if !t.running {
		return t.duration - t.remaining
	}

	if t.paused {
		return t.duration - t.remaining
	}

	return time.Since(t.startTime)
}

// IsRunning returns whether the timer is currently running
func (t *Timer) IsRunning() bool {
	t.mu.RLock()
	defer t.mu.RUnlock()
	return t.running && !t.paused
}

// IsPaused returns whether the timer is paused
func (t *Timer) IsPaused() bool {
	t.mu.RLock()
	defer t.mu.RUnlock()
	return t.paused
}

// IsExpired returns whether the timer has expired
func (t *Timer) IsExpired() bool {
	return t.Remaining() <= 0
}

// SetOnExpire sets a callback function to be called when the timer expires
func (t *Timer) SetOnExpire(callback func()) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.onExpire = callback
}

// Duration returns the initial duration of the timer
func (t *Timer) Duration() time.Duration {
	t.mu.RLock()
	defer t.mu.RUnlock()
	return t.duration
}

// Type returns the timer type
func (t *Timer) Type() TimerType {
	return t.timerType
}

// PercentRemaining returns the percentage of time remaining (0-100)
func (t *Timer) PercentRemaining() float64 {
	t.mu.RLock()
	defer t.mu.RUnlock()

	if t.duration == 0 {
		return 0
	}

	remaining := t.Remaining()
	percent := (float64(remaining) / float64(t.duration)) * 100
	if percent < 0 {
		return 0
	}
	if percent > 100 {
		return 100
	}
	return percent
}

// GameTimerManager manages both game and dish timers
type GameTimerManager struct {
	gameTimer *Timer
	dishTimer *Timer
	mu        sync.RWMutex
}

// NewGameTimerManager creates a new timer manager with default durations
func NewGameTimerManager(gameDuration, dishDuration time.Duration) *GameTimerManager {
	return &GameTimerManager{
		gameTimer: NewTimer(gameDuration, GameTimer),
		dishTimer: NewTimer(dishDuration, DishTimer),
	}
}

// StartGame starts both timers
func (gtm *GameTimerManager) StartGame() {
	gtm.mu.Lock()
	defer gtm.mu.Unlock()

	gtm.gameTimer.Start()
	gtm.dishTimer.Start()
}

// ResetDishTimer resets the dish timer
func (gtm *GameTimerManager) ResetDishTimer() {
	gtm.mu.RLock()
	defer gtm.mu.RUnlock()

	gtm.dishTimer.Reset()
}

// PauseAll pauses both timers
func (gtm *GameTimerManager) PauseAll() {
	gtm.mu.RLock()
	defer gtm.mu.RUnlock()

	gtm.gameTimer.Pause()
	gtm.dishTimer.Pause()
}

// ResumeAll resumes both timers
func (gtm *GameTimerManager) ResumeAll() {
	gtm.mu.RLock()
	defer gtm.mu.RUnlock()

	gtm.gameTimer.Resume()
	gtm.dishTimer.Resume()
}

// StopAll stops both timers
func (gtm *GameTimerManager) StopAll() {
	gtm.mu.RLock()
	defer gtm.mu.RUnlock()

	gtm.gameTimer.Stop()
	gtm.dishTimer.Stop()
}

// GameTimer returns the game timer
func (gtm *GameTimerManager) GameTimer() *Timer {
	gtm.mu.RLock()
	defer gtm.mu.RUnlock()
	return gtm.gameTimer
}

// DishTimer returns the dish timer
func (gtm *GameTimerManager) DishTimer() *Timer {
	gtm.mu.RLock()
	defer gtm.mu.RUnlock()
	return gtm.dishTimer
}

// IsGameOver returns true if the game timer has expired
func (gtm *GameTimerManager) IsGameOver() bool {
	gtm.mu.RLock()
	defer gtm.mu.RUnlock()
	return gtm.gameTimer.IsExpired()
}

// IsDishTimeUp returns true if the dish timer has expired
func (gtm *GameTimerManager) IsDishTimeUp() bool {
	gtm.mu.RLock()
	defer gtm.mu.RUnlock()
	return gtm.dishTimer.IsExpired()
}
