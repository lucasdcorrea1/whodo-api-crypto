package middleware

import (
    "fmt"
    "log"
    "net/http"
    "strings"

    "github.com/gin-gonic/gin"
    "github.com/golang-jwt/jwt/v4"
)

// UserClaims espelha os claims que sua auth‑API injeta (por exemplo, sub = userID).
type UserClaims struct {
    jwt.RegisteredClaims
    UserID string `json:"sub"`
}

// AuthMiddleware valida o JWT (e opcionalmente faz chamada externa).
func AuthMiddleware(secret, externalURL string) gin.HandlerFunc {
    return func(c *gin.Context) {
        authHeader := c.GetHeader("Authorization")
        if authHeader == "" {
            c.JSON(http.StatusUnauthorized, gin.H{"error": "Authorization header missing"})
            c.Abort()
            return
        }
        parts := strings.SplitN(authHeader, " ", 2)
        if len(parts) != 2 || strings.ToLower(parts[0]) != "bearer" {
            c.JSON(http.StatusUnauthorized, gin.H{"error": "Authorization header format must be Bearer {token}"})
            c.Abort()
            return
        }
        tokenString := parts[1]

        // 1) Valida localmente
        claims := &UserClaims{}
        tkn, err := jwt.ParseWithClaims(tokenString, claims, func(t *jwt.Token) (interface{}, error) {
            if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
                return nil, fmt.Errorf("unexpected signing method: %v", t.Header["alg"])
            }
            return []byte(secret), nil
        })
        if err != nil || !tkn.Valid {
            log.Printf("JWT parse error: %v", err)
            c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid or expired token"})
            c.Abort()
            return
        }

        // 2) Validação externa (opcional)
        if externalURL != "" {
            req, _ := http.NewRequest("GET", externalURL, nil)
            req.Header.Set("Authorization", authHeader)
            resp, err := http.DefaultClient.Do(req)
            if err != nil || resp.StatusCode != http.StatusOK {
                c.JSON(http.StatusUnauthorized, gin.H{"error": "external token validation failed"})
                c.Abort()
                return
            }
            resp.Body.Close()
        }

        // 3) Injeta userID para handlers
        c.Set("userID", claims.UserID)
        c.Next()
    }
}
