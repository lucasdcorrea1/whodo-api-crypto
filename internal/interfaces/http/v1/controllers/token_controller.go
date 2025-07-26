package controllers

import (
    "net/http"

    "github.com/gin-gonic/gin"
    "gitlab.com/whodo-projects/saas/whodo-token/internal/usecase/token"
)

type TokenController struct {
    mintUC      *token.MintUseCase
    transferUC  *token.TransferUseCase
    balanceUC   *token.BalanceUseCase
    historyUC   *token.HistoryUseCase
}

func NewTokenController(
    mintUC *token.MintUseCase,
    transferUC *token.TransferUseCase,
    balanceUC *token.BalanceUseCase,
    historyUC *token.HistoryUseCase,
) *TokenController {
    return &TokenController{
        mintUC:      mintUC,
        transferUC:  transferUC,
        balanceUC:   balanceUC,
        historyUC:   historyUC,
    }
}

func (c *TokenController) Mint(ctx *gin.Context) {
    var req struct { Amount uint64 `json:"amount"` }
    if err := ctx.ShouldBindJSON(&req); err != nil {
        ctx.JSON(http.StatusBadRequest, gin.H{"error": "invalid request"})
        return
    }
    user := ctx.GetString("userID")
    if err := c.mintUC.Execute(user, req.Amount); err != nil {
        ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }
    ctx.JSON(http.StatusOK, gin.H{"status": "minted", "amount": req.Amount})
}

func (c *TokenController) Transfer(ctx *gin.Context) {
    var req struct {
        To     string `json:"to"`
        Amount uint64 `json:"amount"`
    }
    if err := ctx.ShouldBindJSON(&req); err != nil {
        ctx.JSON(http.StatusBadRequest, gin.H{"error": "invalid request"})
        return
    }
    from := ctx.GetString("userID")
    if err := c.transferUC.Execute(from, req.To, req.Amount); err != nil {
        ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }
    ctx.JSON(http.StatusOK, gin.H{"status": "transferred", "to": req.To, "amount": req.Amount})
}

func (c *TokenController) Balance(ctx *gin.Context) {
    user := ctx.Param("user")
    bal, err := c.balanceUC.Execute(user)
    if err != nil {
        ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }
    ctx.JSON(http.StatusOK, gin.H{"balance": bal})
}

func (c *TokenController) History(ctx *gin.Context) {
    user := ctx.Param("user")
    txs, err := c.historyUC.Execute(user)
    if err != nil {
        ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }
    ctx.JSON(http.StatusOK, gin.H{"history": txs})
}
