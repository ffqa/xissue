package runner

import (
	"testing"
)

func TestClassifyIssueAppliesLessons(t *testing.T) {
	issue := domainIssue("登录页面崩溃了", "", nil)

	// The heuristic alone reads the crash keyword as a bug.
	if got := ClassifyIssue(issue, nil); got.Kind != IssueKindBug || got.Reason != "keyword:崩溃" {
		t.Fatalf("baseline = %+v", got)
	}

	// A human correction moves that keyword to feature, and the reason
	// names the lesson so the audit trail stays honest.
	learned := map[string]IssueKind{"崩溃": IssueKindFeature}
	got := ClassifyIssue(issue, learned)
	if got.Kind != IssueKindFeature || got.Reason != "lesson:崩溃" {
		t.Fatalf("lessoned = %+v", got)
	}
	if got.Label != "enhancement" || !got.Actionable {
		t.Fatalf("lessoned result = %+v", got)
	}

	// Keywords without a lesson keep their heuristic kind.
	if got := ClassifyIssue(domainIssue("报错了", "", nil), learned); got.Kind != IssueKindBug {
		t.Fatalf("unlessoned = %+v", got)
	}

	// Explicit canonical labels still beat lessons.
	if got := ClassifyIssue(domainIssue("登录页面崩溃了", "", []string{"bug"}), learned); got.Kind != IssueKindBug || got.Reason != "label:bug" {
		t.Fatalf("label path = %+v", got)
	}
}

func TestCorrectionLessonLearnsOnlyFromDisagreement(t *testing.T) {
	old := domainIssue("登录页面崩溃了", "", nil)

	// Human says feature: the crash keyword learns feature.
	keyword, kind, ok := CorrectionLesson(old, []string{"enhancement"})
	if !ok || keyword != "崩溃" || kind != IssueKindFeature {
		t.Fatalf("lesson = %q %s %v", keyword, kind, ok)
	}

	// The edit agrees with the heuristic: nothing to learn.
	if _, _, ok := CorrectionLesson(old, []string{"bug"}); ok {
		t.Fatal("agreeing edit must not learn")
	}

	// The edit drops every canonical label: no kind to learn.
	if _, _, ok := CorrectionLesson(old, []string{"frontend"}); ok {
		t.Fatal("label-free edit must not learn")
	}

	// The old classification came from a label, not a keyword.
	labeled := domainIssue("登录页面崩溃了", "", []string{"bug"})
	if _, _, ok := CorrectionLesson(labeled, []string{"enhancement"}); ok {
		t.Fatal("label-driven edits must not learn")
	}

	// The old text carries no keyword at all.
	if _, _, ok := CorrectionLesson(domainIssue("hello", "", nil), []string{"bug"}); ok {
		t.Fatal("unknown old classification must not learn")
	}
}
