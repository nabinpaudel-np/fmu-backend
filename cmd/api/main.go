package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
	"github.com/joho/godotenv"

	"fmu-backend/internal/adminuser"
	"fmu-backend/internal/auth"
	"fmu-backend/internal/claim"
	"fmu-backend/internal/cloudinary"
	"fmu-backend/internal/college"
	"fmu-backend/internal/config"
	"fmu-backend/internal/counselling"
	"fmu-backend/internal/db"
	"fmu-backend/internal/db/sqlc"
	"fmu-backend/internal/favorites"
	"fmu-backend/internal/health"
	"fmu-backend/internal/institutionprogram"
	"fmu-backend/internal/mail"
	"fmu-backend/internal/nlsearch"
	"fmu-backend/internal/oauth"
	"fmu-backend/internal/passwordreset"
	"fmu-backend/internal/programs"
	"fmu-backend/internal/scholarship"
	"fmu-backend/internal/studentprofile"
	"fmu-backend/internal/supabase"
	"fmu-backend/internal/taxonomy"
	"fmu-backend/internal/token"
	"fmu-backend/internal/university"
	"fmu-backend/internal/uploads"
	"fmu-backend/internal/user"
)

func main() {
	_ = godotenv.Load()

	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}

	dbURL := cfg.DatabaseURL
	if dbURL == "" {
		dbURL = fmt.Sprintf("postgres://%s:%s@%s:%d/%s?sslmode=disable",
			cfg.DBUser, cfg.DBPassword, cfg.DBHost, cfg.DBPort, cfg.DBName)
	}
	dbURL = "pgx5" + strings.TrimPrefix(dbURL, "postgres")

	if err := db.RunMigrations(dbURL, "internal/db/migrations"); err != nil {
		log.Fatalf("migrations failed: %v", err)
	}

	pool, err := db.NewPostgres(cfg)
	if err != nil {
		log.Fatal(err)
	}
	log.Println("postgresql database connected successfully")
	defer pool.Close()

	queries := sqlc.New(pool)

	userRepo := user.NewUserRepository(queries, pool)
	userSvc := user.NewUserService(userRepo)
	tokenRepo := token.NewTokenRepository(pool)
	tokenSvc := token.NewTokenService(tokenRepo, cfg)
	oauthSvc := oauth.NewOAuthService(cfg)
	authSvc := auth.NewAuthService(cfg, userSvc, tokenSvc, oauthSvc)
	authHandler := auth.NewAuthHandler(authSvc, cfg)

	authMW := auth.AuthMiddleware(cfg)
	optionalAuthMW := auth.OptionalAuthMiddleware(cfg)
	adminMW := auth.RequireRole(auth.RoleAdmin)
	adminOrRepMW := auth.RequireRole(auth.RoleAdmin, auth.RoleRepresentative)
	studentMW := auth.RequireRole(auth.RoleStudent)

	favoritesRepo := favorites.NewRepository(queries, pool)

	programsRepo := programs.NewProgramRepository(queries, pool)
	programsSvc := programs.NewProgramService(programsRepo)
	programsHandler := programs.NewProgramHandler(programsSvc)

	institutionProgramSvc := institutionprogram.NewService(institutionprogram.NewRepository(pool))
	institutionProgramHandler := institutionprogram.NewHandler(institutionProgramSvc)

	universityRepo := university.NewUniversityRepository(queries, pool)
	universitySvc := university.NewUniversityService(universityRepo)
	universityHandler := university.NewUniversityHandler(universitySvc, favoritesRepo, programsSvc)

	collegeRepo := college.NewCollegeRepository(queries, pool)
	collegeSvc := college.NewCollegeService(collegeRepo)
	collegeHandler := college.NewCollegeHandler(collegeSvc, favoritesRepo)

	scholarshipRepo := scholarship.NewScholarshipRepository(queries, pool)
	scholarshipSvc := scholarship.NewScholarshipService(scholarshipRepo)
	scholarshipHandler := scholarship.NewScholarshipHandler(scholarshipSvc, favoritesRepo)

	favoritesSvc := favorites.NewService(favoritesRepo, universitySvc, collegeSvc, scholarshipSvc)
	favoritesHandler := favorites.NewHandler(favoritesSvc)

	profileRepo := studentprofile.NewRepository(queries, pool)
	profileSvc := studentprofile.NewService(profileRepo, favoritesRepo, universitySvc)
	profileHandler := studentprofile.NewHandler(profileSvc)

	uniClaimRepo := claim.NewUniversityClaimRepository(queries)
	colClaimRepo := claim.NewCollegeClaimRepository(queries)

	// Mailer — falls back to a nil client when SMTP credentials are
	// missing so the app still starts in environments without email set
	// up. The login URL is what gets baked into approval emails.
	mailer, err := mail.New(cfg.Mail)
	if err != nil {
		if errors.Is(err, mail.ErrNotConfigured) {
			log.Printf("mail: SMTP not configured, claim approval emails disabled")
		} else {
			log.Fatalf("mail init failed: %v", err)
		}
	}
	loginURL := strings.TrimRight(cfg.FrontendURL, "/") + "/login"

	claimSvc := claim.NewClaimService(
		uniClaimRepo,
		colClaimRepo,
		claim.NewUniversityExisterAdapter(universitySvc),
		claim.NewCollegeExisterAdapter(collegeSvc),
		userSvc,
		mailer,
		loginURL,
	)
	claimHandler := claim.NewClaimHandler(claimSvc)

	counsellingRepo := counselling.NewCounsellingRepository(queries)
	counsellingSvc := counselling.NewCounsellingService(
		counsellingRepo,
		counselling.NewUniversityExisterAdapter(universitySvc),
		counselling.NewCollegeExisterAdapter(collegeSvc),
	)
	counsellingHandler := counselling.NewCounsellingHandler(counsellingSvc)

	cld, err := cloudinary.New(cloudinary.Config{
		CloudName:      cfg.Cloudinary.CloudName,
		APIKey:         cfg.Cloudinary.APIKey,
		APISecret:      cfg.Cloudinary.APISecret,
		Folder:         cfg.Cloudinary.Folder,
		AppEnv:         cfg.AppEnv,
		SecureDelivery: cfg.Cloudinary.SecureDelivery,
	})
	if err != nil {
		log.Fatalf("cloudinary init failed: %v", err)
	}

	supa, err := supabase.New(supabase.Config{
		URL:            cfg.Supabase.URL,
		ServiceRoleKey: cfg.Supabase.ServiceRoleKey,
	})
	if err != nil {
		log.Fatalf("supabase init failed: %v", err)
	}

	uploadsSvc := uploads.NewService(cld, supa, cfg.Supabase.DocsBucket)
	uploadsHandler := uploads.NewHandler(uploadsSvc)

	resetRepo := passwordreset.NewRepository(queries)
	resetSvc := passwordreset.NewService(resetRepo, userSvc, tokenSvc, mailer, cfg, nil)
	resetHandler := passwordreset.NewHandler(resetSvc, cfg)

	// Admin user management. The reset sender is the same password-reset
	// service the public endpoint uses, so an admin-triggered reset and a
	// self-service one take the same path: the account holder is emailed a
	// link and chooses their own password.
	adminUserRepo := adminuser.NewRepository(queries)
	adminUserSvc := adminuser.NewService(adminUserRepo, userSvc, resetSvc)
	adminUserHandler := adminuser.NewHandler(adminUserSvc)

	// Natural-language search. The model is optional: without a key the app
	// still boots, the endpoint reports itself as unavailable, and the
	// catalogue's own search endpoints keep serving the frontend.
	var interpreter nlsearch.Interpreter
	// Either variable on its own is enough. When both are set the single
	// key leads and the list follows, so an existing deployment keeps the
	// key it already had.
	keys := nlsearch.UsableKeys(append([]string{cfg.Gemini.APIKey}, cfg.Gemini.APIKeys...))
	if len(keys) > 0 {
		gemini, err := nlsearch.NewGeminiInterpreterWithKeys(context.Background(), keys, cfg.Gemini.Model)
		if err != nil {
			log.Fatalf("gemini init failed: %v", err)
		}
		interpreter = gemini
		log.Printf("nl-search: %d gemini key(s) configured", len(keys))
	} else {
		log.Println("nl-search: no gemini key set, natural-language search is disabled")
	}
	// The health endpoint reports the state of the model, so it needs the
	// interpreter. It is nil when no key is configured.
	var aiReporter health.AIStatus
	if gemini, ok := interpreter.(*nlsearch.GeminiInterpreter); ok {
		aiReporter = gemini
	}

	nlRepo := nlsearch.NewRepository(pool)
	nlSvc := nlsearch.NewService(interpreter, nlRepo)
	nlHandler := nlsearch.NewHandler(nlSvc)
	// The provider's free allowance is counted per minute for the whole
	// project, so the app's own limit sits under it: a request the app
	// refuses costs nothing, while a request the provider refuses costs a
	// slot in the day's allowance.
	nlLimiter := nlsearch.NewRateLimiter(10, 5)

	r := chi.NewRouter()
	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(middleware.Recoverer)
	r.Use(middleware.Logger)

	origins := splitAndTrim(cfg.AllowedOrigins, ",")
	for _, o := range origins {
		if o == "*" {
			log.Fatal("CORS: '*' is not allowed in ALLOWED_ORIGINS when cookies are used (AllowCredentials: true)")
		}
	}
	if len(origins) == 0 {
		log.Println("CORS: ALLOWED_ORIGINS not set — cross-origin requests will be blocked")
	}
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   origins,
		AllowedMethods:   []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type", "X-Requested-With"},
		AllowCredentials: true,
		MaxAge:           300,
	}))

	// Registered before the others so a platform probe never waits behind
	// the rate limiter or anything else.
	health.RegisterRoutes(r, health.NewHandler(pool, aiReporter))

	auth.RegisterRoutes(r, authHandler, authMW)
	university.RegisterRoutes(r, universityHandler, authMW, adminMW, optionalAuthMW)
	uploads.RegisterRoutes(r, uploadsHandler, authMW)
	college.RegisterRoutes(r, collegeHandler, authMW, adminMW, adminOrRepMW, optionalAuthMW)
	favorites.RegisterRoutes(r, favoritesHandler, authMW, studentMW)
	studentprofile.RegisterRoutes(r, profileHandler, authMW, studentMW)
	claim.RegisterRoutes(r, claimHandler, authMW, adminMW, optionalAuthMW)
	adminuser.RegisterRoutes(r, adminUserHandler, authMW, adminMW)
	counselling.RegisterRoutes(r, counsellingHandler, authMW, adminMW, adminOrRepMW)
	programs.RegisterRoutes(r, programsHandler, authMW, adminMW, optionalAuthMW)
	institutionprogram.RegisterRoutes(r, institutionProgramHandler, authMW, adminMW, optionalAuthMW)
	taxonomy.RegisterRoutes(r, taxonomy.NewHandler(pool))
	scholarship.RegisterRoutes(r, scholarshipHandler, authMW, adminMW, optionalAuthMW)
	passwordreset.RegisterRoutes(r, resetHandler)
	nlsearch.RegisterRoutes(r, nlHandler, optionalAuthMW, nlLimiter)

	server := &http.Server{
		Addr:    ":" + cfg.Port,
		Handler: r,
	}

	log.Println("server running on port", cfg.Port)
	if err := server.ListenAndServe(); err != nil {
		log.Fatal(err)
	}
}

func splitAndTrim(s, sep string) []string {
	parts := strings.Split(s, sep)
	out := parts[:0]
	for _, p := range parts {
		if t := strings.TrimSpace(p); t != "" {
			out = append(out, t)
		}
	}
	return out
}
