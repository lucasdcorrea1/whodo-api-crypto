package main

import (
    "log"
    "os"
    "time"

    "github.com/gin-contrib/cors"
    "github.com/gin-gonic/gin"

    "gitlab.com/whodo-projects/saas/whodo-token/internal/config"
    "gitlab.com/whodo-projects/saas/whodo-token/internal/interfaces/http/v1/controllers"
    "gitlab.com/whodo-projects/saas/whodo-token/internal/interfaces/http/v1/handlers"
    "gitlab.com/whodo-projects/saas/whodo-token/internal/persistence"
    "gitlab.com/whodo-projects/saas/whodo-token/internal/usecase/token"
    "gitlab.com/whodo-projects/saas/whodo-token/internal/blockchain"
    "gitlab.com/whodo-projects/saas/whodo-token/shared/middleware"
)

func main() {
    // Load configuration
    cfg := config.Load()

    // Initialize database and repository
    db := persistence.NewDB(cfg.ConnectString())
    blockRepo := persistence.NewBlockRepo(db)

    // Load or create blockchain in memory (difficulty = 3)
    // Using LoadBlockchain to hydrate existing blocks
    bc, err := blockRepo.LoadBlockchain(3)
    if err != nil {
        log.Fatalf("Failed to load blockchain: %v", err)
    }

    // Initialize use cases with real chain
    mintUC := token.NewMintUseCase(bc, blockRepo)
    transferUC := token.NewTransferUseCase(bc, blockRepo)
    balanceUC := token.NewBalanceUseCase(bc)
    historyUC := token.NewHistoryUseCase(bc)

    // Instantiate controller and handlers (injecting chain for nonce)
    ctrl := controllers.NewTokenController(bc, mintUC, transferUC, balanceUC, historyUC)
    h := handlers.NewTokenHandlers(ctrl)

    // Set up Gin with CORS
    r := gin.Default()
    r.Use(cors.New(cors.Config{
        AllowOrigins:     []string{os.Getenv("CORS_ORIGIN"), "http://localhost:3001"},
        AllowMethods:     []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
        AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
        ExposeHeaders:    []string{"Content-Length"},
        AllowCredentials: true,
        MaxAge:           12 * time.Hour,
    }))

    // JWT middleware
    r.Use(middleware.AuthMiddleware(cfg.JwtSecret, cfg.JwtValidator))

    // Token routes
    api := r.Group("/token")
    {
        api.GET("/nonce",      h.Nonce)
        api.POST("/mint",      h.Mint)
        api.POST("/transfer",  h.Transfer)
        api.GET("/balance/:user",  h.Balance)
        api.GET("/history/:user",  h.History)
    }

    // Start server
    log.Printf("Whodo-Token running on port %s", cfg.Port)
    if err := r.Run(":" + cfg.Port); err != nil {
        log.Fatalf("Failed to start server: %v", err)
    }
}

