package httpapi

import (
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

const (
	authHeaderKey    = "Authorization"
	authBearerPrefix = "Bearer "
	contextPlayerID  = "player_id"
)

type AuthService struct {
	secret []byte
	ttl    time.Duration
}

func NewAuthService() *AuthService {
	secret := []byte(os.Getenv("JWT_SECRET"))
	if len(secret) == 0 {
		secret = []byte("dev-secret-change-me")
	}
	return &AuthService{
		secret: secret,
		ttl:    24 * time.Hour,
	}
}

func (a *AuthService) IssueToken(playerID string) (string, error) {
	claims := jwt.MapClaims{
		"player_id": playerID,
		"exp":       time.Now().Add(a.ttl).Unix(),
		"iat":       time.Now().Unix(),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(a.secret)
}

func (a *AuthService) Middleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		auth := c.GetHeader(authHeaderKey)
		if auth == "" || !strings.HasPrefix(auth, authBearerPrefix) {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "missing bearer token"})
			c.Abort()
			return
		}
		raw := strings.TrimPrefix(auth, authBearerPrefix)
		parsed, err := jwt.Parse(raw, func(t *jwt.Token) (interface{}, error) {
			if t.Method != jwt.SigningMethodHS256 {
				return nil, jwt.ErrSignatureInvalid
			}
			return a.secret, nil
		})
		if err != nil || !parsed.Valid {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid token"})
			c.Abort()
			return
		}
		claims, ok := parsed.Claims.(jwt.MapClaims)
		if !ok {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid token claims"})
			c.Abort()
			return
		}
		playerID, ok := claims["player_id"].(string)
		if !ok || playerID == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid token payload"})
			c.Abort()
			return
		}
		c.Set(contextPlayerID, playerID)
		c.Next()
	}
}

func playerIDFromContext(c *gin.Context) (string, bool) {
	val, ok := c.Get(contextPlayerID)
	if !ok {
		return "", false
	}
	id, ok := val.(string)
	return id, ok && id != ""
}
