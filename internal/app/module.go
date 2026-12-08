package app

import (
	"api-ukaisyndrome-v2/internal/absensi"
	"api-ukaisyndrome-v2/internal/auth"
	"api-ukaisyndrome-v2/internal/cdn"
	"api-ukaisyndrome-v2/internal/jadwal"
	"api-ukaisyndrome-v2/internal/materi"
	"api-ukaisyndrome-v2/internal/module"
	"api-ukaisyndrome-v2/internal/tryout"
	"api-ukaisyndrome-v2/internal/user"
	"api-ukaisyndrome-v2/pkg/config"
	"api-ukaisyndrome-v2/pkg/r2"

	"github.com/gofiber/fiber/v2"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
)

func registerModules(r fiber.Router, db *pgxpool.Pool, rdb *redis.Client, cfg config.Config) {

	// AUTH
	authRepo := &auth.Repository{DB: db}
	authService := &auth.Service{
		Repo:      authRepo,
		Redis:     rdb,
		JWTSecret: cfg.JWTSecret,
	}
	authHandler := &auth.Handler{Service: authService}
	auth.RegisterRoutes(r, authHandler)

	// CDN
	cdnHandler := &cdn.Handler{
		Service: &cdn.Service{
			StorageRoot: cfg.CDNStorageRoot,
			BaseURL:     cfg.CDNBaseURL,
		},
	}
	cdn.RegisterRoutes(r, cdnHandler)

	// PROTECTED GROUP
	protected := r.Group("", auth.AuthMiddleware(rdb, cfg.JWTSecret))

	// USER
	userModule := user.NewModule(db)
	user.RegisterRoutes(protected, userModule.Handler)

	// MODUL
	moduleRepo := &module.Repository{DB: db}
	moduleService := &module.Service{Repo: moduleRepo}
	moduleHandler := &module.Handler{Service: moduleService}

	module.RegisterRoutes(protected, moduleHandler)

	// MATERI
	materiRepo := &materi.Repository{DB: db}
	materiService := &materi.Service{
		Repo: materiRepo,
		R2:   r2.New(cfg.R2Endpoint, cfg.R2Bucket, cfg.R2AccessKeyID, cfg.R2SecretAccessKey, cfg.VideoURLExpires),
	}
	materiHandler := &materi.Handler{Service: materiService}

	materi.RegisterRoutes(protected, materiHandler)

	// JADWAL
	jadwalRepo := &jadwal.Repository{DB: db}
	jadwalService := &jadwal.Service{
		Repo: jadwalRepo,
		R2:   materiService.R2, // presigner yang sama dengan materi
	}
	jadwalHandler := &jadwal.Handler{Service: jadwalService}

	jadwal.RegisterRoutes(protected, jadwalHandler)

	// ABSENSI
	absensiRepo := &absensi.Repository{DB: db}
	absensiService := &absensi.Service{Repo: absensiRepo}
	absensiHandler := &absensi.Handler{Service: absensiService}

	absensi.RegisterRoutes(protected, absensiHandler)
	
	// TRYOUT
	tryoutRepo := &tryout.Repository{DB: db}
	tryoutService := &tryout.Service{Repo: tryoutRepo}
	tryoutHandler := &tryout.Handler{Service: tryoutService}

	tryout.RegisterRoutes(protected, tryoutHandler)
}