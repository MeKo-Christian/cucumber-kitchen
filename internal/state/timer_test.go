package state

import (
	"testing"
	"time"
)

func TestNewTimer(t *testing.T) {
	duration := 30 * time.Second
	timer := NewTimer(duration, DishTimer)

	if timer.Duration() != duration {
		t.Errorf("Expected duration %v, got %v", duration, timer.Duration())
	}

	if timer.Remaining() != duration {
		t.Errorf("Expected remaining %v, got %v", duration, timer.Remaining())
	}

	if timer.IsRunning() {
		t.Error("Timer should not be running after creation")
	}

	if timer.Type() != DishTimer {
		t.Errorf("Expected timer type DishTimer, got %v", timer.Type())
	}
}

func TestTimerStartAndRemaining(t *testing.T) {
	duration := 1 * time.Second
	timer := NewTimer(duration, GameTimer)

	timer.Start()

	if !timer.IsRunning() {
		t.Error("Timer should be running after Start()")
	}

	// Wait a bit and check remaining time
	time.Sleep(300 * time.Millisecond)
	remaining := timer.Remaining()

	if remaining >= duration {
		t.Errorf("Expected remaining < %v, got %v", duration, remaining)
	}

	if remaining <= 0 {
		t.Error("Timer should still have time remaining")
	}

	timer.Stop()
}

func TestTimerExpiration(t *testing.T) {
	duration := 200 * time.Millisecond
	timer := NewTimer(duration, DishTimer)

	expired := false
	timer.SetOnExpire(func() {
		expired = true
	})

	timer.Start()

	// Wait for timer to expire
	time.Sleep(400 * time.Millisecond)

	if !expired {
		t.Error("Timer should have expired and called onExpire callback")
	}

	if timer.IsRunning() {
		t.Error("Timer should not be running after expiration")
	}

	if !timer.IsExpired() {
		t.Error("IsExpired() should return true")
	}

	if timer.Remaining() != 0 {
		t.Errorf("Expected remaining 0, got %v", timer.Remaining())
	}
}

func TestTimerPauseAndResume(t *testing.T) {
	duration := 2 * time.Second
	timer := NewTimer(duration, GameTimer)

	timer.Start()
	time.Sleep(300 * time.Millisecond)

	timer.Pause()

	if !timer.IsPaused() {
		t.Error("Timer should be paused")
	}

	remainingWhenPaused := timer.Remaining()

	// Wait while paused - remaining should not change
	time.Sleep(300 * time.Millisecond)

	if timer.Remaining() != remainingWhenPaused {
		t.Errorf("Remaining should not change while paused. Expected %v, got %v",
			remainingWhenPaused, timer.Remaining())
	}

	timer.Resume()

	if timer.IsPaused() {
		t.Error("Timer should not be paused after Resume()")
	}

	if !timer.IsRunning() {
		t.Error("Timer should be running after Resume()")
	}

	timer.Stop()
}

func TestTimerReset(t *testing.T) {
	duration := 1 * time.Second
	timer := NewTimer(duration, DishTimer)

	timer.Start()
	time.Sleep(300 * time.Millisecond)

	timer.Reset()

	// After reset, timer should be reset to original duration (allow small delta for timing)
	remaining := timer.Remaining()
	delta := duration - remaining
	if delta < 0 {
		delta = -delta
	}
	if delta > 50*time.Millisecond {
		t.Errorf("Expected remaining close to %v after reset, got %v (delta: %v)", duration, remaining, delta)
	}

	// Reset should restart if it was running
	if !timer.IsRunning() {
		t.Error("Timer should be running after Reset() on a running timer")
	}

	timer.Stop()
}

func TestTimerResetWithDuration(t *testing.T) {
	oldDuration := 1 * time.Second
	newDuration := 2 * time.Second
	timer := NewTimer(oldDuration, GameTimer)

	timer.Start()
	time.Sleep(300 * time.Millisecond)

	timer.ResetWithDuration(newDuration)

	if timer.Duration() != newDuration {
		t.Errorf("Expected duration %v, got %v", newDuration, timer.Duration())
	}

	remaining := timer.Remaining()
	delta := newDuration - remaining
	if delta < 0 {
		delta = -delta
	}
	if delta > 50*time.Millisecond {
		t.Errorf("Expected remaining close to %v, got %v (delta: %v)", newDuration, remaining, delta)
	}

	timer.Stop()
}

func TestTimerStop(t *testing.T) {
	duration := 2 * time.Second
	timer := NewTimer(duration, GameTimer)

	timer.Start()
	time.Sleep(300 * time.Millisecond)

	remainingBeforeStop := timer.Remaining()

	timer.Stop()

	if timer.IsRunning() {
		t.Error("Timer should not be running after Stop()")
	}

	// Remaining should be frozen at the time of stop (allow small delta)
	time.Sleep(200 * time.Millisecond)
	remainingAfterStop := timer.Remaining()
	delta := remainingBeforeStop - remainingAfterStop
	if delta < 0 {
		delta = -delta
	}
	if delta > 10*time.Millisecond {
		t.Errorf("Remaining should be frozen after Stop(). Expected %v, got %v (delta: %v)",
			remainingBeforeStop, remainingAfterStop, delta)
	}
}

func TestTimerElapsed(t *testing.T) {
	duration := 2 * time.Second
	timer := NewTimer(duration, DishTimer)

	timer.Start()
	time.Sleep(300 * time.Millisecond)

	elapsed := timer.Elapsed()

	if elapsed < 250*time.Millisecond || elapsed > 400*time.Millisecond {
		t.Errorf("Expected elapsed around 300ms, got %v", elapsed)
	}

	timer.Stop()
}

func TestTimerRemainingSeconds(t *testing.T) {
	duration := 5 * time.Second
	timer := NewTimer(duration, GameTimer)

	seconds := timer.RemainingSeconds()
	if seconds != 5 {
		t.Errorf("Expected 5 seconds, got %d", seconds)
	}

	timer.Start()
	time.Sleep(1500 * time.Millisecond)

	seconds = timer.RemainingSeconds()
	if seconds < 3 || seconds > 4 {
		t.Errorf("Expected around 3-4 seconds, got %d", seconds)
	}

	timer.Stop()
}

func TestTimerPercentRemaining(t *testing.T) {
	duration := 10 * time.Second
	timer := NewTimer(duration, DishTimer)

	percent := timer.PercentRemaining()
	if percent != 100 {
		t.Errorf("Expected 100%%, got %.2f%%", percent)
	}

	timer.Start()
	time.Sleep(5 * time.Second)

	percent = timer.PercentRemaining()
	if percent < 40 || percent > 60 {
		t.Errorf("Expected around 50%%, got %.2f%%", percent)
	}

	timer.Stop()
}

func TestGameTimerManager(t *testing.T) {
	gameDuration := 5 * time.Minute
	dishDuration := 30 * time.Second

	manager := NewGameTimerManager(gameDuration, dishDuration)

	if manager.GameTimer().Duration() != gameDuration {
		t.Errorf("Expected game timer duration %v, got %v",
			gameDuration, manager.GameTimer().Duration())
	}

	if manager.DishTimer().Duration() != dishDuration {
		t.Errorf("Expected dish timer duration %v, got %v",
			dishDuration, manager.DishTimer().Duration())
	}

	manager.StartGame()

	if !manager.GameTimer().IsRunning() {
		t.Error("Game timer should be running after StartGame()")
	}

	if !manager.DishTimer().IsRunning() {
		t.Error("Dish timer should be running after StartGame()")
	}

	manager.PauseAll()

	if !manager.GameTimer().IsPaused() {
		t.Error("Game timer should be paused")
	}

	if !manager.DishTimer().IsPaused() {
		t.Error("Dish timer should be paused")
	}

	manager.ResumeAll()

	if manager.GameTimer().IsPaused() {
		t.Error("Game timer should not be paused after ResumeAll()")
	}

	if manager.DishTimer().IsPaused() {
		t.Error("Dish timer should not be paused after ResumeAll()")
	}

	manager.StopAll()

	if manager.GameTimer().IsRunning() {
		t.Error("Game timer should not be running after StopAll()")
	}

	if manager.DishTimer().IsRunning() {
		t.Error("Dish timer should not be running after StopAll()")
	}
}

func TestGameTimerManagerResetDishTimer(t *testing.T) {
	gameDuration := 5 * time.Minute
	dishDuration := 30 * time.Second

	manager := NewGameTimerManager(gameDuration, dishDuration)
	manager.StartGame()

	time.Sleep(300 * time.Millisecond)

	// Dish timer should have counted down
	if manager.DishTimer().Remaining() >= dishDuration {
		t.Error("Dish timer should have counted down")
	}

	manager.ResetDishTimer()

	// Dish timer should be reset to original duration (allow small delta)
	remaining := manager.DishTimer().Remaining()
	delta := dishDuration - remaining
	if delta < 0 {
		delta = -delta
	}
	if delta > 50*time.Millisecond {
		t.Errorf("Expected dish timer remaining close to %v after reset, got %v (delta: %v)",
			dishDuration, remaining, delta)
	}

	manager.StopAll()
}

func TestGameTimerManagerIsGameOver(t *testing.T) {
	gameDuration := 200 * time.Millisecond
	dishDuration := 30 * time.Second

	manager := NewGameTimerManager(gameDuration, dishDuration)
	manager.StartGame()

	if manager.IsGameOver() {
		t.Error("Game should not be over immediately after start")
	}

	time.Sleep(400 * time.Millisecond)

	if !manager.IsGameOver() {
		t.Error("Game should be over after game timer expires")
	}
}

func TestGameTimerManagerIsDishTimeUp(t *testing.T) {
	gameDuration := 5 * time.Minute
	dishDuration := 200 * time.Millisecond

	manager := NewGameTimerManager(gameDuration, dishDuration)
	manager.StartGame()

	if manager.IsDishTimeUp() {
		t.Error("Dish time should not be up immediately after start")
	}

	time.Sleep(400 * time.Millisecond)

	if !manager.IsDishTimeUp() {
		t.Error("Dish time should be up after dish timer expires")
	}

	manager.StopAll()
}
