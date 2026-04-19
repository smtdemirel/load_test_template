package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

type LoginRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

func mustEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

var (
	go_requests_total = prometheus.NewCounter(
		prometheus.CounterOpts{
			Name: "go_requests_total",
			Help: "Total request count for Go API",
		},
	)

	go_login_success_total = prometheus.NewCounter(
		prometheus.CounterOpts{
			Name: "go_login_success_total",
			Help: "Successful login count for Go API",
		},
	)

	go_login_fail_total = prometheus.NewCounter(
		prometheus.CounterOpts{
			Name: "go_login_fail_total",
			Help: "Failed login count for Go API",
		},
	)
)

func init() {
	prometheus.MustRegister(go_requests_total)
	prometheus.MustRegister(go_login_success_total)
	prometheus.MustRegister(go_login_fail_total)
}

func main() {
	port := mustEnv("PORT", "8081")

	dsn := fmt.Sprintf(
		"postgres://%s:%s@%s:%s/%s?sslmode=%s",
		mustEnv("DB_USER", "appuser"),
		mustEnv("DB_PASSWORD", "apppassword"),
		mustEnv("DB_HOST", "postgres"),
		mustEnv("DB_PORT", "5432"),
		mustEnv("DB_NAME", "appdb"),
		mustEnv("DB_SSLMODE", "disable"),
	)

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		log.Fatalf("db connect error: %v", err)
	}
	defer pool.Close()

	if err := pool.Ping(ctx); err != nil {
		log.Fatalf("db ping error: %v", err)
	}

	r := gin.Default()

	// HEALTHCHECK
	r.GET("/go_healthcheck", func(c *gin.Context) {
		go_requests_total.Inc()

		c.JSON(http.StatusOK, gin.H{
			"service":   "go-api",
			"timestamp": time.Now().UTC().Format(time.RFC3339Nano),
		})
	})

	// LOGIN
	r.POST("/go_login", func(c *gin.Context) {
		go_requests_total.Inc()

		var req LoginRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			go_login_fail_total.Inc()
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
			return
		}

		var exists bool
		queryCtx, cancel := context.WithTimeout(c.Request.Context(), 3*time.Second)
		defer cancel()

		err := pool.QueryRow(
			queryCtx,
			`SELECT EXISTS (
                SELECT 1 FROM users WHERE username = $1 AND password = $2
            )`,
			req.Username,
			req.Password,
		).Scan(&exists)

		if err != nil {
			go_login_fail_total.Inc()
			c.JSON(http.StatusInternalServerError, gin.H{"error": "database error"})
			return
		}

		if !exists {
			go_login_fail_total.Inc()
			c.JSON(http.StatusUnauthorized, gin.H{"authenticated": false})
			return
		}

		go_login_success_total.Inc()

		c.JSON(http.StatusOK, gin.H{
			"authenticated": true,
			"username":      req.Username,
		})
	})

	// METRICS
	r.GET("/go_metrics", gin.WrapH(promhttp.Handler()))

	if err := r.Run(":" + port); err != nil {
		log.Fatalf("server error: %v", err)
	}
}