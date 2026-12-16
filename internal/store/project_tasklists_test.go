package store

import (
	"context"
	"database/sql"
	"path/filepath"
	"testing"

	"github.com/xpier/xissue/internal/domain"
)

// 新项目默认关闭任务清单；显式开启后，完成的 issue 自动生成测试计划，关闭则不生成。
func TestProjectTaskListsGate(t *testing.T) {
	ctx := context.Background()
	st, err := Open(filepath.Join(t.TempDir(), "t.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()

	fresh, err := st.CreateProject(ctx, "Fresh", "")
	if err != nil {
		t.Fatal(err)
	}
	if fresh.TaskListsEnabled {
		t.Fatal("new project should start with task lists disabled")
	}

	issue, err := st.CreateLocalIssue(ctx, fresh.ID, "perf: slow render", "", nil)
	if err != nil {
		t.Fatal(err)
	}
	done := domain.IssueDone
	if _, err := st.UpdateIssue(ctx, issue.ID, IssuePatch{Status: &done}); err != nil {
		t.Fatal(err)
	}
	plans, err := st.ListProjectTestPlans(ctx, fresh.ID, "", "")
	if err != nil {
		t.Fatal(err)
	}
	if len(plans) != 0 {
		t.Fatalf("disabled project must not auto-create test plans, got %d", len(plans))
	}

	on := true
	if _, err := st.UpdateProject(ctx, fresh.ID, ProjectPatch{TaskListsEnabled: &on}); err != nil {
		t.Fatal(err)
	}
	got, err := st.GetProject(ctx, fresh.ID)
	if err != nil {
		t.Fatal(err)
	}
	if !got.TaskListsEnabled {
		t.Fatal("patch did not enable task lists")
	}
	if _, err := st.UpdateIssue(ctx, issue.ID, IssuePatch{Status: &done}); err != nil {
		t.Fatal(err)
	}
	// done→done 不重复触发；先 reopen 再 done 验证开关生效路径。
	todo := domain.IssueTodo
	if _, err := st.UpdateIssue(ctx, issue.ID, IssuePatch{Status: &todo}); err != nil {
		t.Fatal(err)
	}
	if _, err := st.UpdateIssue(ctx, issue.ID, IssuePatch{Status: &done}); err != nil {
		t.Fatal(err)
	}
	plans, err = st.ListProjectTestPlans(ctx, fresh.ID, "", "")
	if err != nil {
		t.Fatal(err)
	}
	if len(plans) != 1 {
		t.Fatalf("enabled project should auto-create one test plan, got %d", len(plans))
	}
}

// 旧库（无 task_lists_enabled 列）启动迁移后，存量项目保持任务清单开启。
func TestOpenMigratesTaskListsColumn(t *testing.T) {
	path := filepath.Join(t.TempDir(), "old.db")
	raw, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := raw.Exec(`CREATE TABLE projects (id INTEGER PRIMARY KEY AUTOINCREMENT, name TEXT NOT NULL, description TEXT NOT NULL DEFAULT '', created_at TEXT NOT NULL, updated_at TEXT NOT NULL)`); err != nil {
		t.Fatal(err)
	}
	if _, err := raw.Exec(`INSERT INTO projects(name, description, created_at, updated_at) VALUES('Legacy', '', '2026-01-01', '2026-01-01')`); err != nil {
		t.Fatal(err)
	}
	if err := raw.Close(); err != nil {
		t.Fatal(err)
	}
	st, err := Open(path)
	if err != nil {
		t.Fatalf("Open on old schema: %v", err)
	}
	defer st.Close()
	projs, err := st.ListProjects(ctx2())
	if err != nil {
		t.Fatal(err)
	}
	if len(projs) != 1 || !projs[0].TaskListsEnabled {
		t.Fatalf("legacy project must keep task lists enabled, got %+v", projs)
	}
}

func ctx2() context.Context { return context.Background() }
