package repositories

import (
	"context"
	"testing"
)

func TestChatRepo_GetSetLang(t *testing.T) {
	cleanDB(t)
	ctx := context.Background()
	repo := NewChatRepo(testDatabase)

	lang, err := repo.GetLang(ctx, -100)
	if err != nil {
		t.Fatalf("GetLang error: %v", err)
	}
	if lang != "" {
		t.Fatalf("lang=%q for unknown chat, want empty", lang)
	}

	if err := repo.SetLang(ctx, -100, "ru"); err != nil {
		t.Fatalf("SetLang error: %v", err)
	}
	if err := repo.SetLang(ctx, -100, "en"); err != nil {
		t.Fatalf("SetLang (update) error: %v", err)
	}

	lang, err = repo.GetLang(ctx, -100)
	if err != nil {
		t.Fatalf("GetLang error: %v", err)
	}
	if lang != "en" {
		t.Fatalf("lang=%q, want en", lang)
	}
}
