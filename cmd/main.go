package main

import (
	"fmt"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	"github.com/jmoiron/sqlx"
	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
	"github.com/sirupsen/logrus"

	"subscription-service/internal/config"
	"subscription-service/internal/handler"
	"subscription-service/internal/repository"
)

func main() {
	// Пытаемся загрузить .env, если файла нет — используем переменные окружения
	if err := godotenv.Load(); err != nil {
		fmt.Println("файл .env не найден, используем переменные окружения")
	}

	cfg := config.Load()

	log := logrus.New()
	log.SetFormatter(&logrus.JSONFormatter{})
	if cfg.Debug {
		log.SetLevel(logrus.DebugLevel)
	} else {
		log.SetLevel(logrus.InfoLevel)
	}

	dsn := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		cfg.DB.Host, cfg.DB.Port, cfg.DB.User, cfg.DB.Password, cfg.DB.Name,
	)

	db, err := connectWithRetry(dsn, log)
	if err != nil {
		log.Fatalf("не удалось подключиться к базе данных: %v", err)
	}
	defer db.Close()

	log.Info("подключение к базе данных установлено")

	// Запускаем миграции
	if err := runMigrations(dsn, log); err != nil {
		log.Fatalf("ошибка применения миграций: %v", err)
	}

	repo := repository.New(db, log)
	h := handler.New(repo, log)

	if !cfg.Debug {
		gin.SetMode(gin.ReleaseMode)
	}

	r := gin.New()
	r.Use(gin.Recovery())
	r.Use(requestLogger(log))

	api := r.Group("/api/v1")
	{
		subs := api.Group("/subscriptions")
		subs.POST("", h.Create)
		subs.GET("", h.List)
		subs.GET("/total", h.GetTotal)
		subs.GET("/:id", h.GetByID)
		subs.PUT("/:id", h.Update)
		subs.DELETE("/:id", h.Delete)
	}

	log.Infof("сервер запущен на порту %s", cfg.Port)
	if err := r.Run(":" + cfg.Port); err != nil {
		log.Fatalf("ошибка сервера: %v", err)
	}
}

// connectWithRetry пытается подключиться к БД несколько раз — нужно для docker compose,
// где postgres может стартовать чуть позже приложения
func connectWithRetry(dsn string, log *logrus.Logger) (*sqlx.DB, error) {
	const maxRetries = 10
	const retryInterval = 3 * time.Second

	for i := 1; i <= maxRetries; i++ {
		db, err := sqlx.Connect("postgres", dsn)
		if err == nil {
			return db, nil
		}
		log.Warnf("попытка подключения %d/%d: %v", i, maxRetries, err)
		time.Sleep(retryInterval)
	}

	return nil, fmt.Errorf("не удалось подключиться после %d попыток", maxRetries)
}

func runMigrations(dsn string, log *logrus.Logger) error {
	m, err := migrate.New("file://migrations", dsn)
	if err != nil {
		return fmt.Errorf("инициализация мигратора: %w", err)
	}
	defer m.Close()

	if err := m.Up(); err != nil && err != migrate.ErrNoChange {
		return fmt.Errorf("применение миграций: %w", err)
	}

	log.Info("миграции применены успешно")
	return nil
}

func requestLogger(log *logrus.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		c.Next()
		log.WithFields(logrus.Fields{
			"method":   c.Request.Method,
			"path":     c.Request.URL.Path,
			"status":   c.Writer.Status(),
			"duration": time.Since(start).String(),
			"ip":       c.ClientIP(),
		}).Info("запрос обработан")
	}
}
