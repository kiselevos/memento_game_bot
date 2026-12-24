package feedback

import (
	"testing"
	"time"
)

func newManager() (*FeedbackManager, *time.Time) {
	now := time.Now()
	fm := NewFeedbackManager(10 * time.Minute)
	fm.now = func() time.Time { return now }
	return fm, &now
}

func TestFeedback_StartTwiceStillAccepted(t *testing.T) {
	fm, _ := newManager()
	fm.StartFeedback(1)
	fm.StartFeedback(1)
	if !fm.AcceptFeedback(1) {
		t.Fatal("feedback lost after pressing /feedback twice")
	}
	if fm.AcceptFeedback(1) {
		t.Fatal("one /feedback must accept one message")
	}
}

func TestFeedback_CancelAndTimeout(t *testing.T) {
	fm, now := newManager()
	fm.StartFeedback(1)
	fm.CancelFeedback(1)
	if fm.AcceptFeedback(1) {
		t.Fatal("cancelled feedback accepted")
	}
	fm.StartFeedback(1)
	*now = now.Add(11 * time.Minute)
	if fm.AcceptFeedback(1) {
		t.Fatal("expired feedback accepted")
	}
}

func TestFeedback_LimitPerHour(t *testing.T) {
	fm, now := newManager()
	for i := 0; i < maxPerWindow; i++ {
		if !fm.StartFeedback(1) || !fm.AcceptFeedback(1) {
			t.Fatalf("feedback %d must pass", i+1)
		}
	}
	if fm.StartFeedback(1) {
		t.Fatal("limit not applied")
	}
	if !fm.StartFeedback(2) {
		t.Fatal("other user must not suffer")
	}
	*now = now.Add(window)
	if !fm.StartFeedback(1) {
		t.Fatal("limit must expire")
	}
}
