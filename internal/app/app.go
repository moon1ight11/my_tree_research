package app

import (
	"context"
	"database/sql"
	"fmt"
	"my_tree_research/internal/config"
	"my_tree_research/internal/delivery/handlers/eventhandler"
	"my_tree_research/internal/delivery/handlers/personhandler"
	"my_tree_research/internal/delivery/handlers/photohandler"
	"my_tree_research/internal/delivery/handlers/positionhandler"
	"my_tree_research/internal/delivery/handlers/statisticshandler"
	"my_tree_research/internal/delivery/handlers/userhandler"
	"my_tree_research/internal/imagestore"
	"my_tree_research/internal/repository/db"
	eventrepo "my_tree_research/internal/repository/event_repo"
	personrepo "my_tree_research/internal/repository/person_repo"
	positionrepo "my_tree_research/internal/repository/position_repo"
	userrepo "my_tree_research/internal/repository/user_repo"
	"my_tree_research/internal/usecases/eventusecase"
	"my_tree_research/internal/usecases/personusecase"
	"my_tree_research/internal/usecases/photousecase"
	"my_tree_research/internal/usecases/positionusecase"
	"my_tree_research/internal/usecases/statisticsusecase"
	"my_tree_research/internal/usecases/userusecase"
	"my_tree_research/pkg/jwt"
	"my_tree_research/pkg/logger"
	"time"
)

type Handlers struct {
	User     *userhandler.UserHandler
	Person   *personhandler.PersonHandler
	Event    *eventhandler.EventHandler
	Photo    *photohandler.PhotoHandler
	Stats    *statisticshandler.StatisticHandler
	Position *positionhandler.PositionHandler
}

type Usecases struct {
	User     userusecase.UserUsecase
	Person   personusecase.PersonUsecase
	Event    eventusecase.EventUsecase
	Photo    photousecase.PhotoUsecase
	Stats    statisticsusecase.StatisticsUsecase
	Position positionusecase.PositionUsecase
}

type Repositories struct {
	User     userrepo.UserRepository
	Person   personrepo.PersonRepository
	Event    eventrepo.EventRepository
	Position positionrepo.PositionRepository
}

type App struct {
	Config *config.Config
	Logger logger.Logger
	DB     *sql.DB
	JWT    *jwt.JWTManager

	// Репозитории
	Repos Repositories

	// Юзкейсы
	Usecases Usecases

	// Хендлеры
	Handlers Handlers
}

func NewApp(ctx context.Context) (*App, error) {
	cfg, err := config.Load()
	if err != nil {
		return nil, fmt.Errorf("app.New: config: %w", err)
	}

	log, err := logger.New(*cfg)
	if err != nil {
		return nil, fmt.Errorf("app.New: logger: %w", err)
	}

	pool, err := db.Open(ctx, db.Config{
		Host:            cfg.Database.Host,
		Port:            cfg.Database.Port,
		User:            cfg.Database.User,
		Password:        cfg.Database.Password,
		Name:            cfg.Database.Name,
		SSLMode:         cfg.Database.SSLMode,
		MaxOpenConns:    25,
		MaxIdleConns:    25,
		ConnMaxLifetime: 5 * time.Minute,
	})
	if err != nil {
		return nil, fmt.Errorf("app.New: db: %w", err)
	}

	if err := db.Migrate(ctx, pool); err != nil {
		_ = pool.Close()
		return nil, fmt.Errorf("app.New: migrate: %w", err)
	}

	jwtMgr, err := jwt.NewManager(cfg.JWT)
	if err != nil {
		_ = pool.Close()
		return nil, fmt.Errorf("app.New: jwt: %w", err)
	}

	Images := imagestore.NewImageStore(cfg.Uploads)

	repos := Repositories{
		User:     userrepo.NewUserRepo(pool),
		Person:   personrepo.NewPersonRepo(pool),
		Event:    eventrepo.NewEventRepo(pool),
		Position: positionrepo.NewPositionRepo(pool),
	}

	uc := Usecases{
		User:     userusecase.NewUserUsecase(repos.User, log),
		Person:   personusecase.NewPersonCases(repos.Person, repos.User, repos.Event, Images, log),
		Event:    eventusecase.NewEventCases(repos.Event, repos.Person, log),
		Photo:    photousecase.NewPhotoCases(repos.Person, Images, log),
		Stats:    statisticsusecase.NewStatisticCases(repos.Person, repos.User, log),
		Position: positionusecase.NewPositionCases(repos.Position, log),
	}

	h := Handlers{
		User:     userhandler.NewUserHandler(uc.User, jwtMgr, cfg, log),
		Person:   personhandler.NewPersonHandler(uc.Person, log),
		Event:    eventhandler.NewEventHandler(uc.Event, log),
		Photo:    photohandler.NewPhotoHandler(uc.Photo, cfg, log),
		Stats:    statisticshandler.NewStatisticHandler(uc.Stats, log),
		Position: positionhandler.NewPositionHandler(uc.Position, log),
	}

	log.Info("app initialized",
		"port", cfg.Server.Port,
		"mode", cfg.Server.Mode,
	)

	return &App{
		Config:   cfg,
		Logger:   log,
		DB:       pool,
		JWT:      jwtMgr,
		Repos:    repos,
		Usecases: uc,
		Handlers: h,
	}, nil
}

func (a *App) Close() error {
	var firstErr error
	if a.DB != nil {
		if err := a.DB.Close(); err != nil {
			firstErr = err
			if a.Logger != nil {
				a.Logger.Error("db close error", "err", err)
			}
		}
	}
	if a.Logger != nil {
		if err := a.Logger.Close(); err != nil && firstErr == nil {
			firstErr = err
		}
	}
	return firstErr
}
