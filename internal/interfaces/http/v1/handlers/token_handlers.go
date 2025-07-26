// internal/interfaces/http/v1/handlers/token_handlers.go
package handlers

import (
    "github.com/gin-gonic/gin"
    "gitlab.com/whodo-projects/saas/whodo-token/internal/interfaces/http/v1/controllers"
)

type TokenHandlers struct {
    ctrl *controllers.TokenController
}

func NewTokenHandlers(ctrl *controllers.TokenController) *TokenHandlers {
    return &TokenHandlers{ctrl: ctrl}
}

func (h *TokenHandlers) Mint(c *gin.Context) {
    // Delega todo o binding, validação e resposta ao controller
    h.ctrl.Mint(c)
}

func (h *TokenHandlers) Transfer(c *gin.Context) {
    h.ctrl.Transfer(c)
}

func (h *TokenHandlers) Balance(c *gin.Context) {
    h.ctrl.Balance(c)
}

func (h *TokenHandlers) History(c *gin.Context) {
    h.ctrl.History(c)
}
