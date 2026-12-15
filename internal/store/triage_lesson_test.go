package store_test

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/xpier/xissue/internal/store"
)

func TestTriageLessonsUpsertAndList(t *testing.T) {
	ctx := context.Background()
	st, err := store.Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer st.Close()

	if err := st.LearnTriageLesson(ctx, "崩溃", "feature"); err != nil {
		t.Fatalf("learn 1: %v", err)
	}
	if err := st.LearnTriageLesson(ctx, "崩溃", "suggestion"); err != nil {
		t.Fatalf("learn 2: %v", err)
	}
	if err := st.LearnTriageLesson(ctx, "报错", "bug"); err != nil {
		t.Fatalf("learn 3: %v", err)
	}

	lessons, err := st.ListTriageLessons(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(lessons) != 2 {
		t.Fatalf("lessons = %+v", lessons)
	}
	// The latest human decision wins; the keyword stays one row.
	if lessons["崩溃"] != "suggestion" || lessons["报错"] != "bug" {
		t.Fatalf("lesson kinds = %+v", lessons)
	}
}
