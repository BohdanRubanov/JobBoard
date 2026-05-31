package main

import (
	"context"
	"fmt"
	"os"
	"time"

	pgx "github.com/jackc/pgx/v5"

	"course_work/internal/config"
	"course_work/internal/platform/auth"
	"course_work/internal/platform/db"
)

const (
	uidAdmin  = "d0000000-0000-0000-0000-000000000001"
	uidRecGT  = "d0000000-0000-0000-0000-000000000002"
	uidRecDC  = "d0000000-0000-0000-0000-000000000003"
	uidRecDH  = "d0000000-0000-0000-0000-000000000004"
	uidRecFin = "d0000000-0000-0000-0000-000000000005"
	uidBohdan = "d0000000-0000-0000-0000-000000000006"
	uidAnna   = "d0000000-0000-0000-0000-000000000007"
	uidIvan   = "d0000000-0000-0000-0000-000000000008"
	uidSofia  = "d0000000-0000-0000-0000-000000000009"
	uidOleh   = "d0000000-0000-0000-0000-000000000010"

	cidGT  = "c0000000-0000-0000-0000-000000000001"
	cidDC  = "c0000000-0000-0000-0000-000000000002"
	cidDH  = "c0000000-0000-0000-0000-000000000003"
	cidFin = "c0000000-0000-0000-0000-000000000004"
	cidCN  = "c0000000-0000-0000-0000-000000000005"
	cidES  = "c0000000-0000-0000-0000-000000000006"

	vSeniorFE  = "b0000000-0000-0000-0000-000000000001"
	vFullStack = "b0000000-0000-0000-0000-000000000002"
	vGoBackend = "b0000000-0000-0000-0000-000000000003"
	vJuniorQA  = "b0000000-0000-0000-0000-000000000004"
	vUIUX      = "b0000000-0000-0000-0000-000000000005"
	vDataAnal  = "b0000000-0000-0000-0000-000000000006"
	vProdMgr   = "b0000000-0000-0000-0000-000000000007"
	vDevOps    = "b0000000-0000-0000-0000-000000000008"
	vReact     = "b0000000-0000-0000-0000-000000000009"
	vNodeJS    = "b0000000-0000-0000-0000-000000000010"
	vBizAnal   = "b0000000-0000-0000-0000-000000000011"
	vManualQA  = "b0000000-0000-0000-0000-000000000012"
	vDraftGo   = "b0000000-0000-0000-0000-000000000013"
	vClosedQA  = "b0000000-0000-0000-0000-000000000014"

	aBohdanFE    = "a0000000-0000-0000-0000-000000000001"
	aBohdanGo    = "a0000000-0000-0000-0000-000000000002"
	aBohdanFS    = "a0000000-0000-0000-0000-000000000003"
	aAnnaUIUX    = "a0000000-0000-0000-0000-000000000004"
	aAnnaProd    = "a0000000-0000-0000-0000-000000000005"
	aAnnaFS      = "a0000000-0000-0000-0000-000000000006"
	aIvanReact   = "a0000000-0000-0000-0000-000000000007"
	aIvanFE      = "a0000000-0000-0000-0000-000000000008"
	aIvanNode    = "a0000000-0000-0000-0000-000000000009"
	aSofiaData   = "a0000000-0000-0000-0000-000000000010"
	aSofiaBiz    = "a0000000-0000-0000-0000-000000000011"
	aSofiaDevOps = "a0000000-0000-0000-0000-000000000012"
	aOlehJQA     = "a0000000-0000-0000-0000-000000000013"
	aOlehMQA     = "a0000000-0000-0000-0000-000000000014"
	aOlehGo      = "a0000000-0000-0000-0000-000000000015"

	iBohdanFE  = "e0000000-0000-0000-0000-000000000001"
	iBohdanGo  = "e0000000-0000-0000-0000-000000000002"
	iAnnaUIUX  = "e0000000-0000-0000-0000-000000000003"
	iIvanFE    = "e0000000-0000-0000-0000-000000000004"
	iSofiaData = "e0000000-0000-0000-0000-000000000005"
	iOlehQA    = "e0000000-0000-0000-0000-000000000006"

	expBohdan01 = "e0000001-0000-0000-0000-000000000001"
	expBohdan02 = "e0000001-0000-0000-0000-000000000002"
	expAnna01   = "e0000001-0000-0000-0000-000000000003"
	expIvan01   = "e0000001-0000-0000-0000-000000000004"
	expIvan02   = "e0000001-0000-0000-0000-000000000005"
	expSofia01  = "e0000001-0000-0000-0000-000000000006"
	expOleh01   = "e0000001-0000-0000-0000-000000000007"

	eduBohdan01 = "e0000002-0000-0000-0000-000000000001"
	eduAnna01   = "e0000002-0000-0000-0000-000000000002"
	eduIvan01   = "e0000002-0000-0000-0000-000000000003"
	eduSofia01  = "e0000002-0000-0000-0000-000000000004"
	eduSofia02  = "e0000002-0000-0000-0000-000000000005"
	eduOleh01   = "e0000002-0000-0000-0000-000000000006"

	nBohdan01 = "e0000003-0000-0000-0000-000000000001"
	nBohdan02 = "e0000003-0000-0000-0000-000000000002"
	nBohdan03 = "e0000003-0000-0000-0000-000000000003"
	nAnna01   = "e0000003-0000-0000-0000-000000000004"
	nAnna02   = "e0000003-0000-0000-0000-000000000005"
	nIvan01   = "e0000003-0000-0000-0000-000000000006"
	nIvan02   = "e0000003-0000-0000-0000-000000000007"
	nSofia01  = "e0000003-0000-0000-0000-000000000008"
	nSofia02  = "e0000003-0000-0000-0000-000000000009"
	nOleh01   = "e0000003-0000-0000-0000-00000000000a"
	nOleh02   = "e0000003-0000-0000-0000-00000000000b"
	nRecGT01  = "e0000003-0000-0000-0000-00000000000c"
	nRecGT02  = "e0000003-0000-0000-0000-00000000000d"
	nRecGT03  = "e0000003-0000-0000-0000-00000000000e"
	nRecDH01  = "e0000003-0000-0000-0000-00000000000f"
	nRecDH02  = "e0000003-0000-0000-0001-000000000001"
	nRecDC01  = "e0000003-0000-0000-0001-000000000002"
	nAdmin01  = "e0000003-0000-0000-0001-000000000003"
	nAdmin02  = "e0000003-0000-0000-0001-000000000004"
)

func main() {
	fmt.Println()
	fmt.Println("JobBoard development seed")
	fmt.Println("This command clears demo tables before inserting fresh data.")
	fmt.Println()

	ctx := context.Background()

	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintf(os.Stderr, "ERROR load config: %v\n", err)
		os.Exit(1)
	}

	pool, err := db.NewPool(ctx, cfg.DB)
	if err != nil {
		fmt.Fprintf(os.Stderr, "ERROR connect to db: %v\n", err)
		os.Exit(1)
	}
	defer pool.Close()
	fmt.Println("Connected to database")

	hasher := auth.NewArgon2Hasher()
	passwordHash, err := hasher.Hash("Password123!")
	if err != nil {
		fmt.Fprintf(os.Stderr, "ERROR hash password: %v\n", err)
		os.Exit(1)
	}
	fmt.Println("Password hash ready")

	if err := runSeed(ctx, pool, passwordHash); err != nil {
		fmt.Fprintf(os.Stderr, "\nERROR during seed: %v\n", err)
		os.Exit(1)
	}

	printSummary()
}

func runSeed(ctx context.Context, pool interface {
	Begin(ctx context.Context) (pgx.Tx, error)
}, passwordHash string) error {
	tx, err := pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin transaction: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	fmt.Println("\nClearing tables")
	if err := clearTables(ctx, tx); err != nil {
		return err
	}

	fmt.Println("Inserting demo data")

	if err := insertUsers(ctx, tx, passwordHash); err != nil {
		return fmt.Errorf("insert users: %w", err)
	}
	fmt.Println("  Users: 10")

	if err := insertCompanies(ctx, tx); err != nil {
		return fmt.Errorf("insert companies: %w", err)
	}
	fmt.Println("  Companies: 6")

	if err := insertCandidateProfiles(ctx, tx); err != nil {
		return fmt.Errorf("insert candidate profiles: %w", err)
	}
	if err := insertRecruiterProfiles(ctx, tx); err != nil {
		return fmt.Errorf("insert recruiter profiles: %w", err)
	}
	fmt.Println("  Candidate profiles: 6")
	fmt.Println("  Recruiter profiles: 4")

	if err := insertSkills(ctx, tx); err != nil {
		return fmt.Errorf("insert skills: %w", err)
	}
	if err := insertExperiences(ctx, tx); err != nil {
		return fmt.Errorf("insert experiences: %w", err)
	}
	if err := insertEducation(ctx, tx); err != nil {
		return fmt.Errorf("insert education: %w", err)
	}
	fmt.Println("  Skills, experiences, education")

	if err := insertVacancies(ctx, tx); err != nil {
		return fmt.Errorf("insert vacancies: %w", err)
	}
	fmt.Println("  Vacancies: 14")

	if err := insertApplications(ctx, tx); err != nil {
		return fmt.Errorf("insert applications: %w", err)
	}
	fmt.Println("  Applications: 15")

	if err := insertSavedJobs(ctx, tx); err != nil {
		return fmt.Errorf("insert saved jobs: %w", err)
	}
	fmt.Println("  Saved jobs")

	if err := insertInterviews(ctx, tx); err != nil {
		return fmt.Errorf("insert interviews: %w", err)
	}
	fmt.Println("  Interviews: 6")

	if err := insertNotifications(ctx, tx); err != nil {
		return fmt.Errorf("insert notifications: %w", err)
	}
	fmt.Println("  Notifications")

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit: %w", err)
	}

	fmt.Println("\nSeed committed successfully")
	return nil
}

func clearTables(ctx context.Context, tx pgx.Tx) error {

	steps := []string{
		"DELETE FROM admin_audit_logs",
		"DELETE FROM interviews",
		"DELETE FROM notifications",
		"DELETE FROM saved_jobs",
		"DELETE FROM applications",
		"DELETE FROM candidate_skills",
		"DELETE FROM candidate_experiences",
		"DELETE FROM candidate_education",
		"DELETE FROM candidate_profiles",
		"DELETE FROM recruiter_profiles",
		"DELETE FROM vacancies",
		"DELETE FROM companies",
		"DELETE FROM two_factor_login_tokens",
		"DELETE FROM user_two_factor_settings",
		"DELETE FROM email_verification_tokens",
		"DELETE FROM sessions",

		"UPDATE users SET avatar_file_id = NULL",
		"DELETE FROM files",
		"DELETE FROM users",
	}
	for _, sql := range steps {
		if _, err := tx.Exec(ctx, sql); err != nil {
			return fmt.Errorf("clear (%s): %w", sql, err)
		}
	}
	fmt.Println("  Tables cleared")
	return nil
}

func insertUsers(ctx context.Context, tx pgx.Tx, hash string) error {
	now := time.Now().UTC()
	type user struct {
		id, email, role string
	}
	users := []user{
		{uidAdmin, "admin@jobboard.local", "candidate"},
		{uidRecGT, "recruiter.globaltech@jobboard.local", "recruiter"},
		{uidRecDC, "recruiter.datacraft@jobboard.local", "recruiter"},
		{uidRecDH, "recruiter.designhub@jobboard.local", "recruiter"},
		{uidRecFin, "recruiter.finapp@jobboard.local", "recruiter"},
		{uidBohdan, "candidate.bohdan@jobboard.local", "candidate"},
		{uidAnna, "candidate.anna@jobboard.local", "candidate"},
		{uidIvan, "candidate.ivan@jobboard.local", "candidate"},
		{uidSofia, "candidate.sofia@jobboard.local", "candidate"},
		{uidOleh, "candidate.oleh@jobboard.local", "candidate"},
	}
	for _, u := range users {
		_, err := tx.Exec(ctx, `
			INSERT INTO users (id, email, password_hash, role, status, email_verified_at)
			VALUES ($1, $2, $3, $4, 'active', $5)`,
			u.id, u.email, hash, u.role, now)
		if err != nil {
			return fmt.Errorf("insert user %s: %w", u.email, err)
		}
	}
	return nil
}

func insertCompanies(ctx context.Context, tx pgx.Tx) error {
	type company struct {
		id, name, slug, createdBy, description, website, industry, size, country, city string
	}
	companies := []company{
		{
			id: cidGT, name: "GlobalTech Ukraine", slug: "globaltech-ukraine",
			createdBy:   uidRecGT,
			description: "GlobalTech Ukraine — провідна IT-компанія, що розробляє хмарні рішення та SaaS-продукти для бізнесу. Ми об'єднуємо понад 300 фахівців у Києві та за кордоном, будуємо розподілені команди та впроваджуємо інноваційні технології у фінтех, едтех та e-commerce.",
			website:     "https://globaltech.example.com",
			industry:    "Software Development",
			size:        "201-500",
			country:     "Україна", city: "Київ",
		},
		{
			id: cidDC, name: "DataCraft Solutions", slug: "datacraft-solutions",
			createdBy:   uidRecDC,
			description: "DataCraft Solutions — компанія з аналітики даних та машинного навчання. Допомагаємо бізнесу приймати рішення на основі даних: будуємо дата-платформи, аналітичні дашборди та ML-моделі. Офіс у Львові, проекти по всій Україні та в ЄС.",
			website:     "https://datacraft.example.com",
			industry:    "Data & Analytics",
			size:        "51-200",
			country:     "Україна", city: "Львів",
		},
		{
			id: cidDH, name: "DesignHub Studio", slug: "designhub-studio",
			createdBy:   uidRecDH,
			description: "DesignHub Studio — студія продуктового дизайну та UX-досліджень. Ми проектуємо цифрові продукти від дослідження до інтерфейсу. Спеціалізуємося на мобільних додатках, SaaS-платформах та фінтех-рішеннях.",
			website:     "https://designhub.example.com",
			industry:    "Product Design",
			size:        "11-50",
			country:     "Україна", city: "Дніпро",
		},
		{
			id: cidFin, name: "FinApp Labs", slug: "finapp-labs",
			createdBy:   uidRecFin,
			description: "FinApp Labs розробляє фінансові B2B-продукти для банків, страхових компаній та необанків. Наш стек: Go, React, PostgreSQL, Kubernetes. Офіс у Варшаві, команди у Варшаві та Краківі.",
			website:     "https://finapp.example.com",
			industry:    "FinTech",
			size:        "51-200",
			country:     "Польща", city: "Варшава",
		},
		{
			id: cidCN, name: "CloudNova", slug: "cloudnova",
			createdBy:   uidRecGT,
			description: "CloudNova — постачальник хмарної інфраструктури та DevOps-рішень. Спеціалізуємося на Kubernetes, CI/CD-автоматизації та хмарній міграції для підприємств у Польщі та Центральній Європі.",
			website:     "https://cloudnova.example.com",
			industry:    "Cloud Infrastructure",
			size:        "51-200",
			country:     "Польща", city: "Краків",
		},
		{
			id: cidES, name: "EduSmart", slug: "edusmart",
			createdBy:   uidRecDC,
			description: "EduSmart — EdTech-компанія, що розробляє платформи для онлайн-навчання, LMS-системи та інструменти для освітніх закладів. Працюємо з університетами та корпоративними клієнтами по всій Україні.",
			website:     "https://edusmart.example.com",
			industry:    "EdTech",
			size:        "11-50",
			country:     "Україна", city: "Київ",
		},
	}
	for _, c := range companies {
		_, err := tx.Exec(ctx, `
			INSERT INTO companies
				(id, name, slug, status, created_by_user_id, description, website_url, industry, size_range, country, city)
			VALUES ($1,$2,$3,'active',$4,$5,$6,$7,$8,$9,$10)`,
			c.id, c.name, c.slug, c.createdBy, c.description,
			c.website, c.industry, c.size, c.country, c.city)
		if err != nil {
			return fmt.Errorf("insert company %s: %w", c.name, err)
		}
	}
	return nil
}

func insertCandidateProfiles(ctx context.Context, tx pgx.Tx) error {
	type cp struct {
		userID, first, last, headline, bio, city, country, title string
		yearsExp, salMin, salMax                                 int
		currency, linkedin, portfolio                            string
	}
	profiles := []cp{
		{
			userID: uidAdmin, first: "Адмін", last: "Системи",
			headline: "Системний адміністратор JobBoard",
			bio:      "Технічний адміністратор платформи JobBoard. Відповідаю за підтримку та стабільність системи.",
			city:     "Київ", country: "Україна", title: "System Administrator",
			yearsExp: 5, salMin: 0, salMax: 0, currency: "USD",
		},
		{
			userID: uidBohdan, first: "Богдан", last: "Рубанов",
			headline: "Backend / Full-Stack розробник · Go + TypeScript",
			bio:      "Захоплений Go-розробник із досвідом у побудові масштабованих REST API та мікросервісів. Маю досвід роботи з PostgreSQL, Redis, Docker. Будую проекти на Next.js та React на фронті. Шукаю позицію Senior Backend або Full-Stack Developer у продуктовій компанії.",
			city:     "Київ", country: "Україна", title: "Backend Developer",
			yearsExp: 3, salMin: 3500, salMax: 5500, currency: "USD",
			linkedin:  "https://linkedin.com/in/bohdan-rubanov",
			portfolio: "https://github.com/bohdanrubanov",
		},
		{
			userID: uidAnna, first: "Анна", last: "Петренко",
			headline: "UI/UX Designer · Figma · Prototyping · User Research",
			bio:      "Продуктовий дизайнер із фокусом на UX-дослідженнях та проектуванні інтерфейсів. Маю досвід роботи у стартапах та студіях: від user interviews до фінального прототипу. Захоплююся дизайн-системами та доступністю.",
			city:     "Львів", country: "Україна", title: "UI/UX Designer",
			yearsExp: 3, salMin: 2000, salMax: 3500, currency: "USD",
			linkedin:  "https://linkedin.com/in/anna-petrenko",
			portfolio: "https://www.behance.net/annapetrenko",
		},
		{
			userID: uidIvan, first: "Іван", last: "Ткаченко",
			headline: "Frontend Developer · React · TypeScript · Next.js",
			bio:      "Фронтенд-розробник із пристрастю до чистого коду та продуктивних інтерфейсів. Спеціалізуюся на React, TypeScript, Next.js та Redux Toolkit. Маю досвід роботи у Agile-командах, розумію CI/CD процеси.",
			city:     "Дніпро", country: "Україна", title: "Frontend Developer",
			yearsExp: 2, salMin: 2500, salMax: 4000, currency: "USD",
			linkedin: "https://linkedin.com/in/ivan-tkachenko",
		},
		{
			userID: uidSofia, first: "Софія", last: "Литвин",
			headline: "Data Analyst · SQL · Python · Tableau",
			bio:      "Аналітик даних із досвідом роботи з великими наборами даних у фінансовому та освітньому секторах. Будую аналітичні дашборди, проводжу A/B-тести та статистичний аналіз. Магістрантка з прикладної математики.",
			city:     "Київ", country: "Україна", title: "Data Analyst",
			yearsExp: 2, salMin: 1800, salMax: 3000, currency: "USD",
			linkedin: "https://linkedin.com/in/sofia-lytvyn",
		},
		{
			userID: uidOleh, first: "Олег", last: "Савченко",
			headline: "QA Engineer · Manual Testing · API Testing · TestRail",
			bio:      "QA-інженер із ґрунтовним досвідом ручного та функціонального тестування. Маю досвід роботи з TestRail, Postman, Jira. Розумію SDLC та Agile-процеси. Прагну розвиватися у напрямку автоматизованого тестування.",
			city:     "Харків", country: "Україна", title: "QA Engineer",
			yearsExp: 2, salMin: 1200, salMax: 2200, currency: "USD",
		},
	}
	for _, p := range profiles {
		var salMin, salMax, currency any
		if p.salMin > 0 {
			salMin, salMax, currency = p.salMin, p.salMax, p.currency
		}
		var linkedin, portfolio any
		if p.linkedin != "" {
			linkedin = p.linkedin
		}
		if p.portfolio != "" {
			portfolio = p.portfolio
		}
		_, err := tx.Exec(ctx, `
			INSERT INTO candidate_profiles
				(user_id, first_name, last_name, headline, bio, city, country,
				 current_title, years_experience, expected_salary_min, expected_salary_max,
				 salary_currency, linkedin_url, portfolio_url)
			VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14)`,
			p.userID, p.first, p.last, p.headline, p.bio, p.city, p.country,
			p.title, p.yearsExp, salMin, salMax, currency, linkedin, portfolio)
		if err != nil {
			return fmt.Errorf("insert candidate profile %s: %w", p.userID, err)
		}
	}
	return nil
}

func insertRecruiterProfiles(ctx context.Context, tx pgx.Tx) error {
	type rp struct {
		userID, companyID, first, last, jobTitle string
	}
	profiles := []rp{
		{uidRecGT, cidGT, "Олена", "Коваль", "Talent Acquisition Lead"},
		{uidRecDC, cidDC, "Андрій", "Мельник", "HR Manager"},
		{uidRecDH, cidDH, "Марія", "Шевченко", "Recruiting Specialist"},
		{uidRecFin, cidFin, "Дмитро", "Бондар", "Head of People & Talent"},
	}
	for _, p := range profiles {
		_, err := tx.Exec(ctx, `
			INSERT INTO recruiter_profiles (user_id, company_id, first_name, last_name, job_title)
			VALUES ($1,$2,$3,$4,$5)`,
			p.userID, p.companyID, p.first, p.last, p.jobTitle)
		if err != nil {
			return fmt.Errorf("insert recruiter profile %s: %w", p.userID, err)
		}
	}
	return nil
}

func insertSkills(ctx context.Context, tx pgx.Tx) error {
	rows := [][2]string{
		{uidBohdan, "Go"}, {uidBohdan, "TypeScript"}, {uidBohdan, "React"},
		{uidBohdan, "Next.js"}, {uidBohdan, "PostgreSQL"}, {uidBohdan, "Docker"},
		{uidBohdan, "REST API"}, {uidBohdan, "Redis"}, {uidBohdan, "Git"},

		{uidAnna, "Figma"}, {uidAnna, "UI/UX"}, {uidAnna, "User Research"},
		{uidAnna, "Prototyping"}, {uidAnna, "Adobe XD"}, {uidAnna, "Design Systems"},
		{uidAnna, "Sketch"},

		{uidIvan, "React"}, {uidIvan, "TypeScript"}, {uidIvan, "Redux Toolkit"},
		{uidIvan, "Next.js"}, {uidIvan, "JavaScript"}, {uidIvan, "CSS"},
		{uidIvan, "Git"}, {uidIvan, "REST API"},

		{uidSofia, "SQL"}, {uidSofia, "Data Analysis"}, {uidSofia, "Python"},
		{uidSofia, "Excel"}, {uidSofia, "Tableau"}, {uidSofia, "Power BI"},
		{uidSofia, "Statistics"},

		{uidOleh, "Manual Testing"}, {uidOleh, "QA"}, {uidOleh, "TestRail"},
		{uidOleh, "Selenium"}, {uidOleh, "Postman"}, {uidOleh, "Git"},
		{uidOleh, "API Testing"}, {uidOleh, "Jira"},

		{uidAdmin, "System Administration"}, {uidAdmin, "PostgreSQL"},
	}
	for _, r := range rows {
		_, err := tx.Exec(ctx, `
			INSERT INTO candidate_skills (candidate_user_id, name)
			VALUES ($1, $2) ON CONFLICT DO NOTHING`, r[0], r[1])
		if err != nil {
			return fmt.Errorf("insert skill (%s, %s): %w", r[0], r[1], err)
		}
	}
	return nil
}

func insertExperiences(ctx context.Context, tx pgx.Tx) error {
	type exp struct {
		id, userID, title, company, start, end, desc string
	}
	exps := []exp{
		{
			expBohdan01, uidBohdan,
			"Junior Go Developer", "Softline Ukraine", "2022", "2023",
			"Розробка REST API для внутрішніх ERP-сервісів на Go. Робота з PostgreSQL, Gorilla Mux, Docker. Участь у code review та написання unit-тестів.",
		},
		{
			expBohdan02, uidBohdan,
			"Backend Developer", "Freelance / UpWork", "2023", "Теперішній час",
			"Розробка мікросервісів на Go для e-commerce та SaaS-проектів. Проектування REST API, робота з Redis, PostgreSQL, Docker Compose. Також підтримка Next.js фронтенду для одного з клієнтів.",
		},
		{
			expAnna01, uidAnna,
			"UI/UX Designer", "Studio Design Lab", "2021", "Теперішній час",
			"Проектування інтерфейсів для мобільних та веб-додатків. Проведення UX-досліджень: user interviews, usability testing. Розробка дизайн-систем у Figma та Sketch.",
		},
		{
			expIvan01, uidIvan,
			"Junior React Developer", "Startup Hub Dnipro", "2022", "2023",
			"Розробка React-компонентів для MVP стартапу в галузі e-learning. Робота з TypeScript, Redux, REST API. Участь у Agile-sprint-процесах.",
		},
		{
			expIvan02, uidIvan,
			"React Developer", "WebAgency Pro", "2023", "Теперішній час",
			"Frontend-розробка корпоративних веб-додатків: Next.js, TypeScript, Redux Toolkit. Оптимізація продуктивності, SEO, тестування компонентів через Jest.",
		},
		{
			expSofia01, uidSofia,
			"Junior Data Analyst", "FinAnalytics Group", "2023", "Теперішній час",
			"Аналіз фінансових даних, побудова звітів у Tableau та Power BI. Написання SQL-запитів для PostgreSQL та MySQL. Проведення A/B-тестів та статистичного аналізу.",
		},
		{
			expOleh01, uidOleh,
			"Manual QA Engineer", "QA Force", "2022", "Теперішній час",
			"Ручне тестування веб-додатків та мобільних застосунків. Написання тест-кейсів у TestRail, баг-репорти у Jira. Тестування API через Postman. Участь у регресійному тестуванні.",
		},
	}
	for _, e := range exps {
		_, err := tx.Exec(ctx, `
			INSERT INTO candidate_experiences (id, candidate_user_id, title, company, start_date, end_date, description)
			VALUES ($1,$2,$3,$4,$5,$6,$7)`,
			e.id, e.userID, e.title, e.company, e.start, e.end, e.desc)
		if err != nil {
			return fmt.Errorf("insert experience %s: %w", e.id, err)
		}
	}
	return nil
}

func insertEducation(ctx context.Context, tx pgx.Tx) error {
	type edu struct {
		id, userID, institution, degree, field string
		startY, endY                           int
	}
	edus := []edu{
		{
			eduBohdan01, uidBohdan,
			"Національний технічний університет України «КПІ ім. Ігоря Сікорського»",
			"Бакалавр", "Інформатика та обчислювальна техніка", 2019, 2023,
		},
		{
			eduAnna01, uidAnna,
			"Національний університет «Львівська політехніка»",
			"Бакалавр", "Дизайн", 2020, 2024,
		},
		{
			eduIvan01, uidIvan,
			"Національний технічний університет «Дніпровська політехніка»",
			"Бакалавр", "Комп'ютерні науки", 2020, 2024,
		},
		{
			eduSofia01, uidSofia,
			"Національний технічний університет України «КПІ ім. Ігоря Сікорського»",
			"Бакалавр", "Прикладна математика", 2019, 2023,
		},
		{
			eduSofia02, uidSofia,
			"Національний технічний університет України «КПІ ім. Ігоря Сікорського»",
			"Магістр", "Аналіз даних та штучний інтелект", 2023, 2025,
		},
		{
			eduOleh01, uidOleh,
			"Національний технічний університет «Дніпровська політехніка»",
			"Бакалавр", "Програмна інженерія", 2020, 2024,
		},
	}
	for _, e := range edus {
		_, err := tx.Exec(ctx, `
			INSERT INTO candidate_education (id, candidate_user_id, institution, degree, field_of_study, start_year, end_year)
			VALUES ($1,$2,$3,$4,$5,$6,$7)`,
			e.id, e.userID, e.institution, e.degree, e.field, e.startY, e.endY)
		if err != nil {
			return fmt.Errorf("insert education %s: %w", e.id, err)
		}
	}
	return nil
}

func insertVacancies(ctx context.Context, tx pgx.Tx) error {
	now := time.Now().UTC()
	ago := func(d time.Duration) any { t := now.Add(-d); return t }

	type vac struct {
		id, companyID, createdBy, title, slug string
		empType, workType, seniority          string
		city, country                         string
		salMin, salMax                        int
		currency                              string
		desc, reqs, benefits, status          string
		publishedAt                           any
		closedAt                              any
	}

	vacancies := []vac{
		{
			id: vSeniorFE, companyID: cidGT, createdBy: uidRecGT,
			title: "Senior Frontend Engineer", slug: "senior-frontend-engineer-globaltech-ua",
			empType: "full_time", workType: "remote", seniority: "senior",
			city: "Київ", country: "Україна", salMin: 3500, salMax: 5000, currency: "USD",
			desc:     "GlobalTech Ukraine шукає досвідченого Senior Frontend Engineer для розробки хмарного SaaS-продукту. Ви будете відповідати за архітектуру компонентів, продуктивність та якість UI.",
			reqs:     "• 4+ роки комерційного досвіду з React та TypeScript\n• Глибоке розуміння Next.js та SSR/SSG\n• Досвід із дизайн-системами та компонентним підходом\n• Знання принципів доступності (WCAG)\n• Досвід роботи в розподілених Agile-командах",
			benefits: "• Конкурентна заробітна плата (3500–5000 USD)\n• 20 днів оплачуваної відпустки\n• Медичне страхування\n• Повністю дистанційна робота\n• Компенсація навчання та конференцій",
			status:   "published", publishedAt: ago(3 * 24 * time.Hour),
		},
		{
			id: vFullStack, companyID: cidDC, createdBy: uidRecDC,
			title: "Full Stack Developer", slug: "full-stack-developer-datacraft",
			empType: "full_time", workType: "hybrid", seniority: "mid",
			city: "Львів", country: "Україна", salMin: 2500, salMax: 4000, currency: "USD",
			desc:     "DataCraft Solutions запрошує Full Stack Developer для розробки аналітичних платформ та дашбордів для корпоративних клієнтів. Ви будете працювати з Go-бекендом та React-фронтендом.",
			reqs:     "• 2+ роки досвіду Full Stack розробки\n• Впевнений рівень Go або Node.js для бекенду\n• React + TypeScript для фронтенду\n• PostgreSQL, знання оптимізації запитів\n• Docker, базові DevOps навички",
			benefits: "• Гібридний формат (2 дні в офісі Львова)\n• Гнучкий робочий день\n• Медичне страхування\n• Участь у міжнародних проектах",
			status:   "published", publishedAt: ago(5 * 24 * time.Hour),
		},
		{
			id: vGoBackend, companyID: cidGT, createdBy: uidRecGT,
			title: "Go Backend Developer", slug: "go-backend-developer-globaltech-ua",
			empType: "full_time", workType: "remote", seniority: "senior",
			city: "Київ", country: "Україна", salMin: 4000, salMax: 6000, currency: "USD",
			desc:     "GlobalTech Ukraine розширює backend-команду. Шукаємо Senior Go Developer для побудови мікросервісів, оптимізації API та роботи з хмарною інфраструктурою.",
			reqs:     "• 4+ роки комерційного досвіду з Go\n• Глибоке розуміння concurrency, goroutines, channels\n• Досвід із PostgreSQL, Redis, Kafka або RabbitMQ\n• Kubernetes, Docker, CI/CD\n• Знання REST та gRPC",
			benefits: "• Дистанційна робота без обмежень по локації\n• 25 днів відпустки\n• Медичне страхування та психологічна підтримка\n• Stock options після 1 року роботи\n• Компенсація техніки",
			status:   "published", publishedAt: ago(7 * 24 * time.Hour),
		},
		{
			id: vJuniorQA, companyID: cidDH, createdBy: uidRecDH,
			title: "Junior QA Engineer", slug: "junior-qa-engineer-designhub",
			empType: "full_time", workType: "on_site", seniority: "junior",
			city: "Дніпро", country: "Україна", salMin: 800, salMax: 1500, currency: "USD",
			desc:     "DesignHub Studio шукає Junior QA Engineer для функціонального тестування веб-продуктів та мобільних додатків. Ідеальна позиція для старту кар'єри в IT.",
			reqs:     "• Базове розуміння SDLC та методологій тестування\n• Вміння складати тест-кейси та баг-репорти\n• Базові знання SQL\n• Ознайомленість із Jira або Trello\n• Уважність до деталей та аналітичне мислення",
			benefits: "• Менторство від досвідчених QA\n• Навчання за рахунок компанії\n• Медичне страхування після випробного терміну\n• Офіс у центрі Дніпра",
			status:   "published", publishedAt: ago(2 * 24 * time.Hour),
		},
		{
			id: vUIUX, companyID: cidDH, createdBy: uidRecDH,
			title: "UI/UX Designer", slug: "ui-ux-designer-designhub",
			empType: "full_time", workType: "hybrid", seniority: "mid",
			city: "Дніпро", country: "Україна", salMin: 2000, salMax: 3500, currency: "USD",
			desc:     "DesignHub Studio запрошує UI/UX Designer для проектування продуктових інтерфейсів від ідеї до запуску. Ви будете тісно співпрацювати з розробниками та product manager-ами.",
			reqs:     "• 2+ роки досвіду продуктового дизайну\n• Майстерне володіння Figma\n• Досвід проведення UX-досліджень та usability тестів\n• Портфоліо з реальними кейсами продуктів\n• Розуміння принципів доступності",
			benefits: "• Гнучкий графік та гібридний формат роботи\n• Бюджет на освіту (курси, конференції)\n• Дружня команда дизайнерів\n• Медичне страхування",
			status:   "published", publishedAt: ago(4 * 24 * time.Hour),
		},
		{
			id: vDataAnal, companyID: cidDC, createdBy: uidRecDC,
			title: "Data Analyst", slug: "data-analyst-datacraft",
			empType: "full_time", workType: "remote", seniority: "mid",
			city: "Львів", country: "Україна", salMin: 2000, salMax: 3500, currency: "USD",
			desc:     "DataCraft Solutions шукає Data Analyst для роботи з корпоративними даними клієнтів. Ви будете будувати аналітичні звіти, дашборди та вести статистичний аналіз великих датасетів.",
			reqs:     "• 2+ роки досвіду в аналітиці даних\n• Глибокі знання SQL (складні запити, оптимізація)\n• Досвід із Python (pandas, numpy, matplotlib)\n• Tableau або Power BI для візуалізації\n• Розуміння статистичних методів та A/B-тестів",
			benefits: "• Повністю дистанційна робота\n• Гнучкий графік\n• Доступ до навчальних платформ\n• Цікаві дані та реальні бізнес-задачі",
			status:   "published", publishedAt: ago(6 * 24 * time.Hour),
		},
		{
			id: vProdMgr, companyID: cidFin, createdBy: uidRecFin,
			title: "Product Manager", slug: "product-manager-finapp",
			empType: "full_time", workType: "hybrid", seniority: "senior",
			city: "Варшава", country: "Польща", salMin: 5000, salMax: 7000, currency: "PLN",
			desc:     "FinApp Labs запрошує Senior Product Manager для управління roadmap фінансового B2B-продукту. Ви будете відповідати за стратегію, пріоритизацію та взаємодію між командами.",
			reqs:     "• 3+ роки досвіду Product Management у B2B\n• Досвід роботи з фінансовими продуктами або fintech\n• Вміння працювати з даними: SQL, аналітика, метрики\n• Відмінні комунікативні навички (англійська B2+)\n• Досвід із Agile/Scrum та customer discovery",
			benefits: "• Гібридний формат (офіс Варшава)\n• Конкурентна зарплата + бонуси\n• Медичне страхування\n• Бюджет на конференції та навчання\n• Міжнародна команда",
			status:   "published", publishedAt: ago(10 * 24 * time.Hour),
		},
		{
			id: vDevOps, companyID: cidCN, createdBy: uidRecGT,
			title: "DevOps Engineer", slug: "devops-engineer-cloudnova",
			empType: "full_time", workType: "remote", seniority: "mid",
			city: "Краків", country: "Польща", salMin: 4000, salMax: 6000, currency: "PLN",
			desc:     "CloudNova шукає DevOps Engineer для підтримки та розвитку хмарної інфраструктури на AWS та GCP. Ви будете автоматизувати CI/CD-пайплайни та забезпечувати надійність платформи.",
			reqs:     "• 2+ роки досвіду DevOps/SRE\n• Kubernetes та Docker (практичний досвід)\n• Terraform або Pulumi для IaC\n• AWS або GCP: EC2/EKS/GKE, S3, RDS\n• CI/CD: GitHub Actions, GitLab CI або Jenkins\n• Навички моніторингу: Prometheus, Grafana",
			benefits: "• Повністю дистанційна робота\n• Гнучкий графік\n• Компенсація навчання (AWS/GCP сертифікати)\n• Стабільний проект",
			status:   "published", publishedAt: ago(8 * 24 * time.Hour),
		},
		{
			id: vReact, companyID: cidES, createdBy: uidRecDC,
			title: "React Developer", slug: "react-developer-edusmart",
			empType: "full_time", workType: "hybrid", seniority: "mid",
			city: "Київ", country: "Україна", salMin: 2500, salMax: 4000, currency: "USD",
			desc:     "EduSmart шукає React Developer для розробки сучасної LMS-платформи. Ви будете створювати інтерактивні навчальні інтерфейси, інтеграції з відео-сервісами та системи оцінювання.",
			reqs:     "• 2+ роки комерційного досвіду з React\n• TypeScript, Redux Toolkit або Zustand\n• Досвід з REST API та WebSocket\n• Базове розуміння Node.js буде плюсом\n• Досвід з тестуванням (Jest, React Testing Library)",
			benefits: "• Гібридний формат роботи (Київ)\n• Медичне страхування\n• Доступ до EdTech-платформ\n• Гнучкий графік",
			status:   "published", publishedAt: ago(1 * 24 * time.Hour),
		},
		{
			id: vNodeJS, companyID: cidCN, createdBy: uidRecGT,
			title: "Node.js Backend Developer", slug: "nodejs-backend-developer-cloudnova",
			empType: "full_time", workType: "remote", seniority: "senior",
			city: "Краків", country: "Польща", salMin: 5000, salMax: 7000, currency: "PLN",
			desc:     "CloudNova запрошує Senior Node.js Developer для розробки мікросервісів хмарної платформи. Ви будете відповідати за API-шлюзи, черги повідомлень та інтеграції зі сторонніми сервісами.",
			reqs:     "• 4+ роки досвіду Node.js (Express або Fastify)\n• TypeScript (обов'язково)\n• PostgreSQL або MongoDB, оптимізація запитів\n• Redis, черги: RabbitMQ або Kafka\n• Docker, Kubernetes\n• REST та GraphQL API",
			benefits: "• Повністю дистанційно\n• 25 днів відпустки\n• Компенсація техніки та навчання\n• Стабільний проект у хмарній індустрії",
			status:   "published", publishedAt: ago(9 * 24 * time.Hour),
		},
		{
			id: vBizAnal, companyID: cidFin, createdBy: uidRecFin,
			title: "Business Analyst", slug: "business-analyst-finapp",
			empType: "full_time", workType: "on_site", seniority: "mid",
			city: "Варшава", country: "Польща", salMin: 4000, salMax: 5500, currency: "PLN",
			desc:     "FinApp Labs шукає Business Analyst для збору та аналізу бізнес-вимог до фінансових продуктів. Ви будете містком між стейкхолдерами та командою розробки.",
			reqs:     "• 2+ роки досвіду BA у IT-проектах\n• Знання BPMN, UML\n• Досвід із документацією вимог (User Stories, BRD)\n• Базові знання SQL\n• Англійська на рівні B2+\n• Досвід у fintech або банківській сфері буде перевагою",
			benefits: "• Офіс у Варшаві (центр)\n• Медичне страхування\n• Бонуси за результатами кварталу\n• Міжнародна команда та проекти",
			status:   "published", publishedAt: ago(11 * 24 * time.Hour),
		},
		{
			id: vManualQA, companyID: cidES, createdBy: uidRecDC,
			title: "Manual QA Engineer", slug: "manual-qa-engineer-edusmart",
			empType: "full_time", workType: "hybrid", seniority: "junior",
			city: "Київ", country: "Україна", salMin: 1000, salMax: 2000, currency: "USD",
			desc:     "EduSmart запрошує Manual QA Engineer для тестування освітньої платформи. Ви будете відповідати за функціональне тестування, написання тест-документації та взаємодію з командою розробки.",
			reqs:     "• 1+ рік досвіду ручного тестування\n• Знання TestRail або аналогів\n• Досвід роботи з Jira\n• Базові знання SQL для перевірки даних\n• Тестування API через Postman\n• Уважність та структурований підхід",
			benefits: "• Гібридна робота\n• Менторство та розвиток\n• Медичне страхування\n• Доступ до навчальних курсів",
			status:   "published", publishedAt: ago(3 * 24 * time.Hour),
		},
		{

			id: vDraftGo, companyID: cidGT, createdBy: uidRecGT,
			title: "Junior Go Developer", slug: "junior-go-developer-globaltech-ua",
			empType: "full_time", workType: "on_site", seniority: "junior",
			city: "Київ", country: "Україна", salMin: 1200, salMax: 2000, currency: "USD",
			desc:        "Чернетка. Позиція готується до публікації. Шукаємо Junior Go Developer для стажування та подальшого росту в команді GlobalTech.",
			reqs:        "Базові знання Go. Бажання вчитися.",
			benefits:    "Менторство, навчання",
			status:      "draft",
			publishedAt: nil,
		},
		{

			id: vClosedQA, companyID: cidDC, createdBy: uidRecDC,
			title: "Senior QA Engineer", slug: "senior-qa-engineer-datacraft",
			empType: "full_time", workType: "remote", seniority: "senior",
			city: "Львів", country: "Україна", salMin: 3000, salMax: 4500, currency: "USD",
			desc:        "Вакансію закрито. Позиція вже заповнена.",
			reqs:        "5+ років досвіду QA, автоматизоване тестування, Cypress або Playwright.",
			benefits:    "Стандартний пакет пільг.",
			status:      "closed",
			publishedAt: ago(30 * 24 * time.Hour),
			closedAt:    ago(5 * 24 * time.Hour),
		},
	}

	for _, v := range vacancies {
		_, err := tx.Exec(ctx, `
			INSERT INTO vacancies
				(id, company_id, created_by_user_id, title, slug,
				 employment_type, workplace_type, seniority_level,
				 city, country, salary_min, salary_max, salary_currency,
				 description, requirements, benefits, status, published_at, closed_at)
			VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17,$18,$19)`,
			v.id, v.companyID, v.createdBy, v.title, v.slug,
			v.empType, v.workType, v.seniority,
			v.city, v.country, v.salMin, v.salMax, v.currency,
			v.desc, v.reqs, v.benefits, v.status, v.publishedAt, v.closedAt)
		if err != nil {
			return fmt.Errorf("insert vacancy %s: %w", v.title, err)
		}
	}
	return nil
}

func insertApplications(ctx context.Context, tx pgx.Tx) error {
	now := time.Now().UTC()
	ago := func(d time.Duration) time.Time { return now.Add(-d) }

	type app struct {
		id, vacancyID, candidateID, coverLetter, stage, status string
		appliedAt                                              time.Time
	}
	apps := []app{

		{aBohdanFE, vSeniorFE, uidBohdan,
			"Маю 3 роки досвіду з Go та TypeScript. Добре знаю React та Next.js. Готовий приєднатись до команди GlobalTech та будувати масштабовані рішення.",
			"interview", "active", ago(14 * 24 * time.Hour)},
		{aBohdanGo, vGoBackend, uidBohdan,
			"Go-розробник із досвідом мікросервісів та PostgreSQL. Хочу розвиватись у GlobalTech і внести внесок у backend-архітектуру.",
			"offer", "active", ago(20 * 24 * time.Hour)},
		{aBohdanFS, vFullStack, uidBohdan,
			"Маю досвід Full Stack розробки на Go + React. Цікавий проект DataCraft, хочу розвивати аналітичні рішення.",
			"submitted", "active", ago(2 * 24 * time.Hour)},

		{aAnnaUIUX, vUIUX, uidAnna,
			"Маю 3 роки досвіду UI/UX дизайну. Portfoiіо включає повний цикл від UX-дослідження до прототипу. Готова до спільної роботи в DesignHub.",
			"interview", "active", ago(10 * 24 * time.Hour)},
		{aAnnaProd, vProdMgr, uidAnna,
			"Маю досвід у продуктовому дизайні та розумінні бізнес-процесів. Хочу перейти в Product Management у fintech.",
			"reviewing", "active", ago(5 * 24 * time.Hour)},
		{aAnnaFS, vFullStack, uidAnna,
			"",
			"rejected", "rejected", ago(18 * 24 * time.Hour)},

		{aIvanReact, vReact, uidIvan,
			"Маю 2 роки досвіду React + TypeScript. Знаю Redux Toolkit, Next.js. Хочу розвиватись в EdTech.",
			"reviewing", "active", ago(7 * 24 * time.Hour)},
		{aIvanFE, vSeniorFE, uidIvan,
			"Впевнено працюю з React, TypeScript, Next.js. Маю досвід оптимізації продуктивності та роботи в Agile-командах.",
			"hired", "hired", ago(30 * 24 * time.Hour)},
		{aIvanNode, vNodeJS, uidIvan,
			"Маю базовий досвід Node.js. Хочу розширити навички та вийти на senior-рівень.",
			"submitted", "active", ago(1 * 24 * time.Hour)},

		{aSofiaData, vDataAnal, uidSofia,
			"Маю 2 роки досвіду в аналітиці даних. SQL, Python, Tableau — мій щоденний інструментарій. Хочу працювати з реальними бізнес-даними в DataCraft.",
			"offer", "active", ago(25 * 24 * time.Hour)},
		{aSofiaBiz, vBizAnal, uidSofia,
			"Маю аналітичний склад розуму та базовий досвід роботи з бізнес-вимогами. Хочу перейти в BA у fintech.",
			"submitted", "active", ago(3 * 24 * time.Hour)},
		{aSofiaDevOps, vDevOps, uidSofia,
			"",
			"submitted", "active", ago(4 * 24 * time.Hour)},

		{aOlehJQA, vJuniorQA, uidOleh,
			"Маю 2 роки досвіду ручного тестування. Знаю TestRail, Jira, Postman. Хочу приєднатись до DesignHub та рости в QA.",
			"interview", "active", ago(12 * 24 * time.Hour)},
		{aOlehMQA, vManualQA, uidOleh,
			"Досвідчений Manual QA. Добре знаю тест-документацію, API тестування, регресійне тестування.",
			"reviewing", "active", ago(6 * 24 * time.Hour)},
		{aOlehGo, vGoBackend, uidOleh,
			"",
			"rejected", "rejected", ago(15 * 24 * time.Hour)},
	}

	for _, a := range apps {
		var cover any
		if a.coverLetter != "" {
			cover = a.coverLetter
		}
		_, err := tx.Exec(ctx, `
			INSERT INTO applications (id, vacancy_id, candidate_user_id, cover_letter, stage, status, applied_at)
			VALUES ($1,$2,$3,$4,$5,$6,$7)`,
			a.id, a.vacancyID, a.candidateID, cover, a.stage, a.status, a.appliedAt)
		if err != nil {
			return fmt.Errorf("insert application %s: %w", a.id, err)
		}
	}
	return nil
}

func insertSavedJobs(ctx context.Context, tx pgx.Tx) error {
	rows := [][2]string{
		{uidBohdan, vFullStack},
		{uidBohdan, vDevOps},
		{uidBohdan, vReact},
		{uidBohdan, vNodeJS},

		{uidAnna, vUIUX},
		{uidAnna, vProdMgr},
		{uidAnna, vReact},

		{uidIvan, vSeniorFE},
		{uidIvan, vNodeJS},
		{uidIvan, vGoBackend},

		{uidSofia, vDataAnal},
		{uidSofia, vBizAnal},

		{uidOleh, vJuniorQA},
		{uidOleh, vManualQA},
		{uidOleh, vDevOps},
	}
	for _, r := range rows {
		_, err := tx.Exec(ctx, `
			INSERT INTO saved_jobs (candidate_user_id, vacancy_id)
			VALUES ($1,$2) ON CONFLICT DO NOTHING`, r[0], r[1])
		if err != nil {
			return fmt.Errorf("insert saved_job (%s,%s): %w", r[0], r[1], err)
		}
	}
	return nil
}

func insertInterviews(ctx context.Context, tx pgx.Tx) error {
	now := time.Now().UTC()

	type iv struct {
		id, appID, vacID, candidateID, recruiterID, companyID string
		scheduledAt                                           time.Time
		durationMin                                           int
		location, meetingURL, notes, status                   string
	}

	interviews := []iv{
		{
			id: iBohdanFE, appID: aBohdanFE, vacID: vSeniorFE,
			candidateID: uidBohdan, recruiterID: uidRecGT, companyID: cidGT,
			scheduledAt: now.Add(7 * 24 * time.Hour),
			durationMin: 60,
			location:    "",
			meetingURL:  "https://meet.google.com/demo-link-bohdan-fe",
			notes:       "Технічна співбесіда: алгоритми, React архітектура, TypeScript. Підготувати live-coding задачу.",
			status:      "scheduled",
		},
		{
			id: iBohdanGo, appID: aBohdanGo, vacID: vGoBackend,
			candidateID: uidBohdan, recruiterID: uidRecGT, companyID: cidGT,
			scheduledAt: now.Add(-3 * 24 * time.Hour),
			durationMin: 90,
			location:    "",
			meetingURL:  "https://meet.google.com/demo-link-bohdan-go",
			notes:       "Технічна співбесіда пройшла успішно. Кандидат продемонстрував глибоке знання Go та PostgreSQL. Пропозиція відправлена.",
			status:      "completed",
		},
		{
			id: iAnnaUIUX, appID: aAnnaUIUX, vacID: vUIUX,
			candidateID: uidAnna, recruiterID: uidRecDH, companyID: cidDH,
			scheduledAt: now.Add(3 * 24 * time.Hour),
			durationMin: 60,
			location:    "Дніпро, офіс DesignHub (вул. Сінна, 5)",
			meetingURL:  "",
			notes:       "Попросити принести ноутбук із Figma. Перегляд портфоліо та design challenge.",
			status:      "scheduled",
		},
		{
			id: iIvanFE, appID: aIvanFE, vacID: vSeniorFE,
			candidateID: uidIvan, recruiterID: uidRecGT, companyID: cidGT,
			scheduledAt: now.Add(-5 * 24 * time.Hour),
			durationMin: 90,
			location:    "",
			meetingURL:  "https://meet.google.com/demo-link-ivan-fe",
			notes:       "Співбесіда пройшла відмінно. Іван показав чудові знання React та TypeScript. Рішення: найняти.",
			status:      "completed",
		},
		{
			id: iSofiaData, appID: aSofiaData, vacID: vDataAnal,
			candidateID: uidSofia, recruiterID: uidRecDC, companyID: cidDC,
			scheduledAt: now.Add(-7 * 24 * time.Hour),
			durationMin: 60,
			location:    "",
			meetingURL:  "https://zoom.us/j/demo-link-sofia-data",
			notes:       "SQL-тест + аналіз кейсу. Результат відмінний. Відправлена оферта.",
			status:      "completed",
		},
		{
			id: iOlehQA, appID: aOlehJQA, vacID: vJuniorQA,
			candidateID: uidOleh, recruiterID: uidRecDH, companyID: cidDH,
			scheduledAt: now.Add(5 * 24 * time.Hour),
			durationMin: 45,
			location:    "Дніпро, офіс DesignHub",
			meetingURL:  "",
			notes:       "Технічна співбесіда: тест-кейси, баг-репорти, основи тестування.",
			status:      "scheduled",
		},
	}

	for _, iv := range interviews {
		var loc, meetURL any
		if iv.location != "" {
			loc = iv.location
		}
		if iv.meetingURL != "" {
			meetURL = iv.meetingURL
		}
		_, err := tx.Exec(ctx, `
			INSERT INTO interviews
				(id, application_id, vacancy_id, candidate_user_id, recruiter_user_id, company_id,
				 scheduled_at, duration_minutes, location, meeting_url, notes, status)
			VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12)`,
			iv.id, iv.appID, iv.vacID, iv.candidateID, iv.recruiterID, iv.companyID,
			iv.scheduledAt, iv.durationMin, loc, meetURL, iv.notes, iv.status)
		if err != nil {
			return fmt.Errorf("insert interview %s: %w", iv.id, err)
		}
	}
	return nil
}

func insertNotifications(ctx context.Context, tx pgx.Tx) error {
	type notif struct {
		id, userID, nType, title, body, payload string
		isRead                                  bool
	}

	notifs := []notif{

		{
			nBohdan01, uidBohdan, "interview_scheduled",
			"Вас запрошено на співбесіду",
			"Вас запрошено на технічну співбесіду на позицію Senior Frontend Engineer у GlobalTech Ukraine.",
			`{"vacancy_id":"` + vSeniorFE + `","company":"GlobalTech Ukraine"}`,
			false,
		},
		{
			nBohdan02, uidBohdan, "application_stage_changed",
			"Ви отримали пропозицію про роботу",
			"Вітаємо! GlobalTech Ukraine надіслали вам офер на позицію Go Backend Developer.",
			`{"vacancy_id":"` + vGoBackend + `","stage":"offer"}`,
			false,
		},
		{
			nBohdan03, uidBohdan, "vacancy_saved",
			"Вакансію збережено",
			"Вакансія Full Stack Developer збережена у ваш список.",
			`{"vacancy_id":"` + vFullStack + `"}`,
			true,
		},

		{
			nAnna01, uidAnna, "interview_scheduled",
			"Вас запрошено на співбесіду",
			"DesignHub Studio запрошує вас на співбесіду на позицію UI/UX Designer. Дата: через 3 дні.",
			`{"vacancy_id":"` + vUIUX + `","company":"DesignHub Studio"}`,
			false,
		},
		{
			nAnna02, uidAnna, "application_rejected",
			"Заявку відхилено",
			"На жаль, ваша заявка на Full Stack Developer у DataCraft Solutions не пройшла відбір.",
			`{"vacancy_id":"` + vFullStack + `"}`,
			true,
		},

		{
			nIvan01, uidIvan, "application_hired",
			"Вітаємо — вас найняли!",
			"GlobalTech Ukraine прийняли рішення найняти вас на позицію Senior Frontend Engineer. Ласкаво просимо до команди!",
			`{"vacancy_id":"` + vSeniorFE + `","stage":"hired"}`,
			false,
		},
		{
			nIvan02, uidIvan, "application_submitted",
			"Заявку подано",
			"Вашу заявку на React Developer в EduSmart успішно прийнято. Очікуйте зворотній зв'язок.",
			`{"vacancy_id":"` + vReact + `"}`,
			true,
		},

		{
			nSofia01, uidSofia, "application_stage_changed",
			"Ви отримали пропозицію",
			"DataCraft Solutions надіслали вам офер на позицію Data Analyst. Перевірте деталі в особистому кабінеті.",
			`{"vacancy_id":"` + vDataAnal + `","stage":"offer"}`,
			false,
		},
		{
			nSofia02, uidSofia, "application_submitted",
			"Заявку подано",
			"Вашу заявку на Business Analyst у FinApp Labs прийнято.",
			`{"vacancy_id":"` + vBizAnal + `"}`,
			true,
		},

		{
			nOleh01, uidOleh, "interview_scheduled",
			"Вас запрошено на співбесіду",
			"DesignHub Studio запрошують вас на співбесіду на Junior QA Engineer через 5 днів.",
			`{"vacancy_id":"` + vJuniorQA + `","company":"DesignHub Studio"}`,
			false,
		},
		{
			nOleh02, uidOleh, "application_rejected",
			"Заявку відхилено",
			"На жаль, GlobalTech Ukraine повідомляють, що ваш профіль не відповідає вимогам вакансії Go Backend Developer.",
			`{"vacancy_id":"` + vGoBackend + `"}`,
			true,
		},

		{
			nRecGT01, uidRecGT, "application_submitted",
			"Нова заявка отримана",
			"Богдан Рубанов подав заявку на вакансію Senior Frontend Engineer.",
			`{"vacancy_id":"` + vSeniorFE + `","application_id":"` + aBohdanFE + `"}`,
			false,
		},
		{
			nRecGT02, uidRecGT, "application_submitted",
			"Нова заявка отримана",
			"Іван Ткаченко подав заявку на вакансію Senior Frontend Engineer.",
			`{"vacancy_id":"` + vSeniorFE + `","application_id":"` + aIvanFE + `"}`,
			true,
		},
		{
			nRecGT03, uidRecGT, "application_submitted",
			"Нова заявка отримана",
			"Богдан Рубанов подав заявку на Go Backend Developer.",
			`{"vacancy_id":"` + vGoBackend + `","application_id":"` + aBohdanGo + `"}`,
			true,
		},
		{
			nRecDH01, uidRecDH, "application_submitted",
			"Нова заявка отримана",
			"Анна Петренко подала заявку на UI/UX Designer.",
			`{"vacancy_id":"` + vUIUX + `","application_id":"` + aAnnaUIUX + `"}`,
			false,
		},
		{
			nRecDH02, uidRecDH, "application_submitted",
			"Нова заявка отримана",
			"Олег Савченко подав заявку на Junior QA Engineer.",
			`{"vacancy_id":"` + vJuniorQA + `","application_id":"` + aOlehJQA + `"}`,
			false,
		},
		{
			nRecDC01, uidRecDC, "application_submitted",
			"Нова заявка отримана",
			"Софія Литвин подала заявку на Data Analyst.",
			`{"vacancy_id":"` + vDataAnal + `","application_id":"` + aSofiaData + `"}`,
			true,
		},
		{
			nAdmin01, uidAdmin, "system",
			"Ласкаво просимо до JobBoard",
			"Панель адміністратора налаштована. Ви можете переглядати статистику, керувати користувачами та вакансіями.",
			`{}`,
			true,
		},
		{
			nAdmin02, uidAdmin, "security_alert",
			"Перший вхід до системи",
			"Зафіксовано перший вхід в акаунт адміністратора. Якщо це були не ви — зверніться до підтримки.",
			`{"ip":"127.0.0.1"}`,
			false,
		},
	}

	for _, n := range notifs {
		_, err := tx.Exec(ctx, `
			INSERT INTO notifications (id, user_id, type, title, body, payload, is_read)
			VALUES ($1,$2,$3,$4,$5,$6::jsonb,$7)`,
			n.id, n.userID, n.nType, n.title, n.body, n.payload, n.isRead)
		if err != nil {
			return fmt.Errorf("insert notification %s: %w", n.id, err)
		}
	}
	return nil
}

func printSummary() {
	fmt.Println()
	fmt.Println("Seed complete")

	fmt.Println("\nDemo accounts (password: Password123!)")
	fmt.Println("\n  Admin (додайте до ADMIN_EMAILS у .env):")
	fmt.Println("    admin@jobboard.local")

	fmt.Println("\n  Recruiters:")
	fmt.Println("    recruiter.globaltech@jobboard.local  - GlobalTech Ukraine (Олена Коваль)")
	fmt.Println("    recruiter.datacraft@jobboard.local   - DataCraft Solutions (Андрій Мельник)")
	fmt.Println("    recruiter.designhub@jobboard.local   - DesignHub Studio (Марія Шевченко)")
	fmt.Println("    recruiter.finapp@jobboard.local      - FinApp Labs (Дмитро Бондар)")

	fmt.Println("\n  Candidates:")
	fmt.Println("    candidate.bohdan@jobboard.local  - Богдан Рубанов (Go/Full-Stack)")
	fmt.Println("    candidate.anna@jobboard.local    - Анна Петренко (UI/UX)")
	fmt.Println("    candidate.ivan@jobboard.local    - Іван Ткаченко (Frontend)")
	fmt.Println("    candidate.sofia@jobboard.local   - Софія Литвин (Data Analyst)")
	fmt.Println("    candidate.oleh@jobboard.local    - Олег Савченко (QA)")

	fmt.Println("\nCompanies:")
	fmt.Println("    GlobalTech Ukraine  | DataCraft Solutions | DesignHub Studio")
	fmt.Println("    FinApp Labs         | CloudNova           | EduSmart")

	fmt.Println("\nVacancies: 12 published, 1 draft, 1 closed")
	fmt.Println("Applications: 15")
	fmt.Println("Interviews: 6")

	fmt.Println("\nQuick start")
	fmt.Println("\n  1. Run migrations:")
	fmt.Println("       cd course_work && go run ./cmd/migrate -direction up")
	fmt.Println("\n  2. Run this seed:")
	fmt.Println("       go run ./cmd/seed")
	fmt.Println("\n  3. Start backend:")
	fmt.Println("       go run ./cmd/api")
	fmt.Println("     or with Make:")
	fmt.Println("       make run")
	fmt.Println("\n  4. Start frontend:")
	fmt.Println("       cd ../frontend && npm run dev")
	fmt.Println("\n  5. Add admin to .env:")
	fmt.Println("       ADMIN_EMAILS=admin@jobboard.local")
	fmt.Println()
}
