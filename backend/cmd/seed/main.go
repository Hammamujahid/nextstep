package main

// Seeder ala Laravel untuk development: 5 akun, masing-masing pemilik
// 3 workspace (15 workspace), plus relasi silang antar akun di dalamnya
// (role + kombinasi permission bervariasi, termasuk satu `none` untuk
// latihan gating). Idempotent: jika seed sudah ada, lewati.
//
// Jalankan dari folder backend: go run ./cmd/seed
// Login pakai password "password123" untuk semua akun seed.

import (
	"context"
	"errors"
	"fmt"
	"log"
	"time"

	"backend/internal/config"
	"backend/internal/database"
	"backend/internal/model"
	"backend/internal/repository"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/bcrypt"
)

const seedPassword = "password123"

type seedUser struct {
	Username string
	Email    string
}

var users = []seedUser{
	{Username: "tila", Email: "tila@nextstep.test"},
	{Username: "budi", Email: "budi@nextstep.test"},
	{Username: "sari", Email: "sari@nextstep.test"},
	{Username: "agus", Email: "agus@nextstep.test"},
	{Username: "dewi", Email: "dewi@nextstep.test"},
}

type permSet map[string]string

var (
	fullEditor = permSet{"project": "editor", "task": "editor", "goal": "editor", "job_application": "editor"}
	allViewer  = permSet{"project": "viewer", "task": "viewer", "goal": "viewer", "job_application": "viewer"}
)

type seedMember struct {
	Email string
	Role  string  // admin | member
	Perms permSet // diabaikan bila Role == "admin" (admin selalu full akses)
}

type seedWorkspace struct {
	Name        string
	Description string
	OwnerEmail  string
	Members     []seedMember
}

var workspaces = []seedWorkspace{
	{
		Name: "Karier Tila", Description: "Roadmap karier utama Tila", OwnerEmail: "tila@nextstep.test",
		Members: []seedMember{
			{Email: "budi@nextstep.test", Role: "member", Perms: permSet{"project": "viewer", "task": "editor", "goal": "editor", "job_application": "viewer"}},
			{Email: "sari@nextstep.test", Role: "member", Perms: allViewer},
		},
	},
	{
		Name: "Freelance Tila", Description: "Proyek freelance Tila", OwnerEmail: "tila@nextstep.test",
		Members: []seedMember{
			{Email: "agus@nextstep.test", Role: "member", Perms: permSet{"project": "editor", "task": "editor", "goal": "viewer", "job_application": "none"}},
		},
	},
	{
		Name: "Job Hunt 2026", Description: "Berburu kerja 2026", OwnerEmail: "tila@nextstep.test",
		Members: []seedMember{
			{Email: "dewi@nextstep.test", Role: "member", Perms: allViewer},
			{Email: "budi@nextstep.test", Role: "member", Perms: permSet{"project": "viewer", "task": "viewer", "goal": "viewer", "job_application": "editor"}},
		},
	},
	{
		Name: "Karier Budi", Description: "Roadmap karier Budi", OwnerEmail: "budi@nextstep.test",
		Members: []seedMember{
			{Email: "tila@nextstep.test", Role: "member", Perms: permSet{"project": "viewer", "task": "editor", "goal": "viewer", "job_application": "viewer"}},
			{Email: "agus@nextstep.test", Role: "member", Perms: allViewer},
		},
	},
	{
		Name: "Startup Budi", Description: "Ide startup Budi", OwnerEmail: "budi@nextstep.test",
		Members: []seedMember{
			{Email: "sari@nextstep.test", Role: "member", Perms: permSet{"project": "editor", "task": "viewer", "goal": "viewer", "job_application": "viewer"}},
			{Email: "dewi@nextstep.test", Role: "member", Perms: permSet{"project": "viewer", "task": "none", "goal": "viewer", "job_application": "viewer"}},
		},
	},
	{
		Name: "Belajar Budi", Description: "Belajar hal baru", OwnerEmail: "budi@nextstep.test",
		Members: []seedMember{
			{Email: "tila@nextstep.test", Role: "member", Perms: allViewer},
		},
	},
	{
		Name: "Karier Sari", Description: "Roadmap karier Sari", OwnerEmail: "sari@nextstep.test",
		Members: []seedMember{
			{Email: "tila@nextstep.test", Role: "member", Perms: permSet{"project": "viewer", "task": "viewer", "goal": "editor", "job_application": "viewer"}},
			{Email: "dewi@nextstep.test", Role: "member", Perms: permSet{"project": "viewer", "task": "editor", "goal": "viewer", "job_application": "viewer"}},
		},
	},
	{
		Name: "Portofolio Sari", Description: "Koleksi karya Sari", OwnerEmail: "sari@nextstep.test",
		Members: []seedMember{
			{Email: "budi@nextstep.test", Role: "member", Perms: allViewer},
			{Email: "agus@nextstep.test", Role: "member", Perms: permSet{"project": "editor", "task": "viewer", "goal": "viewer", "job_application": "viewer"}},
		},
	},
	{
		Name: "Job Hunt Sari", Description: "Berburu kerja Sari", OwnerEmail: "sari@nextstep.test",
		Members: []seedMember{
			{Email: "dewi@nextstep.test", Role: "member", Perms: allViewer},
		},
	},
	{
		Name: "Karier Agus", Description: "Roadmap karier Agus", OwnerEmail: "agus@nextstep.test",
		Members: []seedMember{
			{Email: "tila@nextstep.test", Role: "member", Perms: permSet{"project": "viewer", "task": "editor", "goal": "viewer", "job_application": "viewer"}},
			{Email: "budi@nextstep.test", Role: "member", Perms: allViewer},
		},
	},
	{
		Name: "Riset Agus", Description: "Riset teknologi Agus", OwnerEmail: "agus@nextstep.test",
		Members: []seedMember{
			{Email: "sari@nextstep.test", Role: "member", Perms: permSet{"project": "viewer", "task": "viewer", "goal": "editor", "job_application": "viewer"}},
			{Email: "dewi@nextstep.test", Role: "member", Perms: allViewer},
		},
	},
	{
		Name: "Freelance Agus", Description: "Proyek freelance Agus", OwnerEmail: "agus@nextstep.test",
		Members: []seedMember{
			{Email: "tila@nextstep.test", Role: "member", Perms: allViewer},
		},
	},
	{
		Name: "Karier Dewi", Description: "Roadmap karier Dewi", OwnerEmail: "dewi@nextstep.test",
		Members: []seedMember{
			{Email: "tila@nextstep.test", Role: "member", Perms: permSet{"project": "viewer", "task": "editor", "goal": "editor", "job_application": "viewer"}},
			{Email: "sari@nextstep.test", Role: "member", Perms: allViewer},
		},
	},
	{
		Name: "Bisnis Dewi", Description: "Usaha sampingan Dewi", OwnerEmail: "dewi@nextstep.test",
		Members: []seedMember{
			{Email: "budi@nextstep.test", Role: "member", Perms: permSet{"project": "editor", "task": "viewer", "goal": "viewer", "job_application": "viewer"}},
			{Email: "agus@nextstep.test", Role: "member", Perms: allViewer},
		},
	},
	{
		Name: "Job Hunt Dewi", Description: "Berburu kerja Dewi", OwnerEmail: "dewi@nextstep.test",
		Members: []seedMember{
			{Email: "sari@nextstep.test", Role: "member", Perms: permSet{"project": "viewer", "task": "viewer", "goal": "viewer", "job_application": "editor"}},
			{Email: "tila@nextstep.test", Role: "member", Perms: allViewer},
		},
	},
}

func main() {
	cfg := config.Load()
	pool := database.NewPostgresPool(cfg)
	defer pool.Close()
	ctx := context.Background()

	hash, err := bcrypt.GenerateFromPassword([]byte(seedPassword), bcrypt.DefaultCost)
	if err != nil {
		log.Fatal("hash error:", err)
	}

	userIDs := make(map[string]int, len(users))
	userNames := make(map[string]string, len(users))
	for _, u := range users {
		id, name, err := ensureUser(ctx, pool, u.Username, u.Email, string(hash))
		if err != nil {
			log.Fatal("seed user error:", err)
		}
		userIDs[u.Email] = id
		userNames[u.Email] = name
	}

	wsRepo := repository.NewWorkspaceRepository(pool)
	firstWS := make(map[string]int)
	firstWSName := make(map[string]string)
	var wsIDs []int
	for _, w := range workspaces {
		ownerID := userIDs[w.OwnerEmail]
		wsID, isNew := ensureWorkspace(ctx, pool, wsRepo, ownerID, w.Name, w.Description)
		if isNew {
			for _, m := range w.Members {
				if err := insertMemberTx(ctx, pool, wsID, userIDs[m.Email], m.Role, m.Perms); err != nil {
					log.Fatal("seed member error:", err)
				}
			}
		}
		wsIDs = append(wsIDs, wsID)
		if _, ok := firstWS[w.OwnerEmail]; !ok {
			firstWS[w.OwnerEmail] = wsID
			firstWSName[w.OwnerEmail] = w.Name
		}
	}

	// active_workspace tiap akun = workspace pertamanya
	for email, wsID := range firstWS {
		if _, err := pool.Exec(ctx,
			`UPDATE users SET active_workspace_id = $2 WHERE id = $1`,
			userIDs[email], wsID,
		); err != nil {
			log.Fatal("seed active workspace error:", err)
		}
	}

	fmt.Println("seed selesai: 5 akun × 3 workspace + konten (goals, projects, tasks, lamaran)")
	fmt.Println("login pakai password: password123")
	for _, u := range users {
		fmt.Printf("  - %-22s %-8s (workspace aktif: %s)\n", u.Email, userNames[u.Email], firstWSName[u.Email])
	}

	seeded := seedContent(ctx, pool, wsIDs)
	fmt.Printf("konten: %d goals, %d projects, %d tasks, %d lamaran\n", seeded[0], seeded[1], seeded[2], seeded[3])
}

// ensureUser pakai ulang akun bila email sudah ada (password di-reset agar
// bisa login), atau buat baru; bila username bentrok tambah suffix angka.
func ensureUser(ctx context.Context, pool *pgxpool.Pool, username, email, hash string) (int, string, error) {
	var id int
	if err := pool.QueryRow(ctx, `SELECT id FROM users WHERE email = $1`, email).Scan(&id); err == nil {
		if _, err := pool.Exec(ctx, `UPDATE users SET password_hash = $2, updated_at = NOW() WHERE id = $1`, id, hash); err != nil {
			return 0, "", err
		}
		var name string
		if err := pool.QueryRow(ctx, `SELECT username FROM users WHERE id = $1`, id).Scan(&name); err != nil {
			return 0, "", err
		}
		return id, name, nil
	}
	name := username
	for i := 1; ; i++ {
		err := pool.QueryRow(ctx,
			`INSERT INTO users (username, email, password_hash) VALUES ($1, $2, $3) RETURNING id`,
			name, email, hash,
		).Scan(&id)
		if err == nil {
			return id, name, nil
		}
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" && pgErr.ConstraintName == "users_username_key" {
			name = fmt.Sprintf("%s%d", username, i)
			continue
		}
		return 0, "", err
	}
}

// insertMemberTx meniru AcceptInvitationTx: baris member + 4 baris permission.

func insertMemberTx(ctx context.Context, pool *pgxpool.Pool, workspaceID, userID int, role string, perms permSet) error {
	tx, err := pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	var memberID int
	if err := tx.QueryRow(ctx,
		`INSERT INTO workspace_members (workspace_id, user_id, member_role)
		 VALUES ($1, $2, $3)
		 ON CONFLICT (workspace_id, user_id) DO UPDATE SET member_role = EXCLUDED.member_role
		 RETURNING id`,
		workspaceID, userID, role,
	).Scan(&memberID); err != nil {
		return err
	}
	for resource, perm := range perms {
		if _, err := tx.Exec(ctx,
			`INSERT INTO workspace_member_permissions (workspace_member_id, resource_type, permission)
			 VALUES ($1, $2, $3)
			 ON CONFLICT (workspace_member_id, resource_type) DO UPDATE SET permission = EXCLUDED.permission`,
			memberID, resource, perm,
		); err != nil {
			return err
		}
	}
	return tx.Commit(ctx)
}

// ensureWorkspace pakai workspace lama bila owner sudah punya nama yang sama,
// atau buat baru lewat alur aplikasi. Return (id, isNew).
func ensureWorkspace(ctx context.Context, pool *pgxpool.Pool, wsRepo *repository.WorkspaceRepository, ownerID int, name, desc string) (int, bool) {
	var id int
	err := pool.QueryRow(ctx,
		`SELECT w.id FROM workspaces w
		 JOIN workspace_members m ON m.workspace_id = w.id
		 WHERE w.name = $1 AND m.user_id = $2 AND m.member_role = 'admin'`,
		name, ownerID,
	).Scan(&id)
	if err == nil {
		return id, false
	}
	d := desc
	ws := &model.Workspace{Name: name, Description: &d}
	if err := wsRepo.CreateWithAdminMember(ctx, ws, ownerID); err != nil {
		log.Fatal("seed workspace error:", err)
	}
	return ws.ID, true
}

// ---- seed konten (goals, projects, tasks, lamaran) ----

type seedGoal struct{ Title, Desc string }
type seedProject struct{ Name, Desc string }
type seedTask struct {
	Title    string
	Priority string
	Estimate int
}
type seedApp struct{ Title, Company, URL string }

var goalPool = []seedGoal{
	{"Become a Fullstack Developer", "Kuasai frontend dan backend sampai siap kerja"},
	{"Ship Portfolio v2", "Rilis ulang portofolio dengan 3 studi kasus"},
	{"Land a Remote Job", "Dapatkan tawaran kerja remote pertama"},
	{"Master System Design", "Paham desain sistem untuk interview"},
	{"Build in Public", "Konsisten berbagi progres tiap pekan"},
	{"Finish Online Course", "Tamatkan kursus beserta sertifikatnya"},
}

var goalStatuses = []string{"in_progress", "not_started", "completed"}

var projectPool = []seedProject{
	{"Portfolio Website", "Situs portofolio pribadi"},
	{"DevFolio API", "REST API untuk data portofolio"},
	{"Dashboard Clone", "Latihan slicing dashboard analytics"},
	{"Open Source PR", "Kontribusi pertama ke open source"},
	{"Capstone App", "Aplikasi tugas akhir bootcamp"},
	{"Blog Tech", "Blog plus 4 artikel teknis"},
}

var projectStatuses = []string{"in_progress", "not_started", "completed", "archived"}

var taskPool = []seedTask{
	{"Apply to 3 frontend roles", "high", 45},
	{"Finish portfolio hero section", "high", 120},
	{"Update CV with latest project", "medium", 60},
	{"Mock interview with peer", "medium", 90},
	{"Fix responsive navbar bug", "high", 60},
	{"Write API documentation", "low", 45},
	{"Review pull request", "medium", 30},
	{"Learn Docker basics", "low", 120},
	{"Optimize slow SQL query", "medium", 60},
	{"Prepare interview stories", "medium", 45},
}

var taskStatuses = []string{"completed", "in_progress", "not_started", "not_started", "in_progress"}

var appPool = []seedApp{
	{"Frontend Developer", "Stripe", "https://stripe.com/jobs"},
	{"Backend Engineer", "Tokopedia", "https://tokopedia.com/careers"},
	{"Fullstack Developer", "Gojek", "https://gojek.com/careers"},
	{"Software Engineer", "Traveloka", "https://traveloka.com/careers"},
	{"Junior Web Developer", "Bukalapak", "https://bukalapak.com/careers"},
	{"React Developer", "Ruangguru", "https://ruangguru.com/careers"},
}

var appStatuses = []string{"wishlist", "applied", "interviewing", "under_review", "offered", "rejected"}

// assignableUserIDs meniru ListAssignableMembers: admin selalu boleh,
// member hanya bila permission-nya bukan none (tanpa baris = viewer).
func assignableUserIDs(ctx context.Context, pool *pgxpool.Pool, workspaceID int, resource string) []int {
	rows, err := pool.Query(ctx,
		`SELECT m.user_id FROM workspace_members m
		 LEFT JOIN workspace_member_permissions p
		   ON p.workspace_member_id = m.id AND p.resource_type = $2
		 WHERE m.workspace_id = $1
		   AND (m.member_role = 'admin' OR COALESCE(p.permission, 'viewer') != 'none')
		 ORDER BY m.id`,
		workspaceID, resource,
	)
	if err != nil {
		log.Fatal("seed assignable error:", err)
	}
	defer rows.Close()
	var ids []int
	for rows.Next() {
		var id int
		if err := rows.Scan(&id); err != nil {
			log.Fatal("seed assignable scan error:", err)
		}
		ids = append(ids, id)
	}
	return ids
}

func strptr(s string) *string { return &s }

// seedContent mengisi tiap workspace: 2 goals, 2 projects, 5 tasks
// (tertaut ke goal/project), 3 lamaran. Workspace yang sudah berisi
// task dilewati agar idempotent. Return jumlah per jenis.
func seedContent(ctx context.Context, pool *pgxpool.Pool, wsIDs []int) [4]int {
	var counts [4]int
	now := time.Now()
	dueOffsets := []int{0, 3, -999, -1, 7} // -999 = tanpa due date
	for i, wsID := range wsIDs {
		var n int
		if err := pool.QueryRow(ctx, `SELECT COUNT(*) FROM tasks WHERE workspace_id = $1`, wsID).Scan(&n); err != nil {
			log.Fatal("seed content check error:", err)
		}
		if n > 0 {
			continue
		}

		goalIDs := make([]int, 0, 2)
		goalAss := assignableUserIDs(ctx, pool, wsID, "goal")
		for g := 0; g < 2; g++ {
			gp := goalPool[(i*2+g)%len(goalPool)]
			var gid int
			err := pool.QueryRow(ctx,
				`INSERT INTO goals (workspace_id, title, description, status, assignee_id)
				 VALUES ($1, $2, $3, $4, $5) RETURNING id`,
				wsID, gp.Title, gp.Desc, goalStatuses[(i+g)%len(goalStatuses)], goalAss[(i+g)%len(goalAss)],
			).Scan(&gid)
			if err != nil {
				log.Fatal("seed goal error:", err)
			}
			goalIDs = append(goalIDs, gid)
			counts[0]++
		}

		projIDs := make([]int, 0, 2)
		projAss := assignableUserIDs(ctx, pool, wsID, "project")
		for p := 0; p < 2; p++ {
			pp := projectPool[(i*2+p)%len(projectPool)]
			var pid int
			err := pool.QueryRow(ctx,
				`INSERT INTO projects (workspace_id, project_name, project_description, status, assignee_id)
				 VALUES ($1, $2, $3, $4, $5) RETURNING id`,
				wsID, pp.Name, pp.Desc, projectStatuses[(i+p)%len(projectStatuses)], projAss[(i+p)%len(projAss)],
			).Scan(&pid)
			if err != nil {
				log.Fatal("seed project error:", err)
			}
			projIDs = append(projIDs, pid)
			counts[1]++
			if _, err := pool.Exec(ctx,
				`INSERT INTO goal_projects (goal_id, project_id) VALUES ($1, $2)`,
				goalIDs[p%len(goalIDs)], pid,
			); err != nil {
				log.Fatal("seed goal_projects error:", err)
			}
		}

		taskAss := assignableUserIDs(ctx, pool, wsID, "task")
		for t := 0; t < 5; t++ {
			tp := taskPool[(i*5+t)%len(taskPool)]
			var due any
			off := dueOffsets[t%len(dueOffsets)]
			if off == -999 {
				due = nil
			} else {
				d := now.AddDate(0, 0, off)
				due = time.Date(d.Year(), d.Month(), d.Day(), 9, 0, 0, 0, d.Location())
			}
			var tid int
			err := pool.QueryRow(ctx,
				`INSERT INTO tasks (workspace_id, title, description, due_date, project_id, priority, status, estimated_minutes, assignee_id)
				 VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9) RETURNING id`,
				wsID, tp.Title, strptr("Seed: "+tp.Title), due, projIDs[t%len(projIDs)],
				tp.Priority, taskStatuses[(i+t)%len(taskStatuses)], tp.Estimate, taskAss[(i+t)%len(taskAss)],
			).Scan(&tid)
			if err != nil {
				log.Fatal("seed task error:", err)
			}
			counts[2]++
			if _, err := pool.Exec(ctx,
				`INSERT INTO goal_tasks (goal_id, task_id) VALUES ($1, $2)`,
				goalIDs[t%len(goalIDs)], tid,
			); err != nil {
				log.Fatal("seed goal_tasks error:", err)
			}
		}

		appAss := assignableUserIDs(ctx, pool, wsID, "job_application")
		for a := 0; a < 3; a++ {
			ap := appPool[(i*3+a)%len(appPool)]
			status := appStatuses[(i+a)%len(appStatuses)]
			var due any
			if status == "interviewing" || status == "under_review" {
				d := now.AddDate(0, 0, 2)
				due = time.Date(d.Year(), d.Month(), d.Day(), 10, 0, 0, 0, d.Location())
			} else {
				due = nil
			}
			if _, err := pool.Exec(ctx,
				`INSERT INTO job_applications (workspace_id, job_title, company_name, status, due_date, job_url, assignee_id)
				 VALUES ($1, $2, $3, $4, $5, $6, $7)`,
				wsID, ap.Title, ap.Company, status, due, strptr(ap.URL), appAss[(i+a)%len(appAss)],
			); err != nil {
				log.Fatal("seed application error:", err)
			}
			counts[3]++
		}
	}
	return counts
}
