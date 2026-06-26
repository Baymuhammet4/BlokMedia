package middleware

import (
	"fmt"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v5"
)

const (
	claimsTimeLimit = 24 * 7 * time.Hour
)

type JwtGen interface {
	GenerateJWT(userID string) (string, error)
	ValidateJwt(tokenString string) (*SignedDetails, error)
}

func (mw *MDWManager) AuthMiddleware() fiber.Handler {
	return func(c *fiber.Ctx) error {
		var encodedJwt string

		// 1. Query parametrden al
		if token := c.Query("token"); token != "" {
			// "Bearer " prefiksini aýyr, bar bolsa
			encodedJwt = strings.TrimPrefix(token, "Bearer ")
			// Kömek üçin log
			// log.Println("Gelen token:", encodedJwt)
		} else {
			// 2. Header-de Authorization barla
			authHeader := c.Get("Authorization")
			if authHeader != "" {
				encodedJwt = strings.TrimPrefix(authHeader, "Bearer ")
				if encodedJwt == authHeader {
					return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "Invalid authentication scheme"})
				}
			}
		}

		// Eger hiç hili token ýok bolsa, API Key barla
		if encodedJwt == "" {
			apiKeyHeader := c.Get("X-API-KEY")
			if apiKeyHeader == "" {
				return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
					"error": "Authorization failed: No valid token or API Key provided",
				})
			}
			if apiKeyHeader != mw.cfg.ApiKey.Key {
				return c.Status(fiber.StatusForbidden).JSON(fiber.Map{"error": "Invalid API Key"})
			}
			return c.Next()
		}

		// Tokeni barla
		claims, err := mw.ValidateJwt(encodedJwt)
		if err != nil {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": err.Error()})
		}
		c.Locals("claims", claims)
		c.Locals("userID", claims.UserID)
		return c.Next()
	}
}
func (mw *MDWManager) GenerateJWT(userID string) (string, error) {
	claims := SignedDetails{
		UserID: userID,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(claimsTimeLimit)),
		},
	}

	token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(mw.cfg.Jwt.SecretKey))
	if err != nil {
		return "", fmt.Errorf("failed to generate token: %w", err)
	}

	return token, nil
}

func (mw *MDWManager) ValidateJwt(tokenString string) (*SignedDetails, error) {
	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		return []byte(mw.cfg.Jwt.SecretKey), nil
	})

	if err != nil || !token.Valid {
		return nil, fiber.NewError(fiber.StatusUnauthorized, "invalid token")
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok || claims["exp"] == nil {
		return nil, fiber.NewError(fiber.StatusUnauthorized, "invalid token claims")
	}

	expiration := int64(claims["exp"].(float64))
	if time.Now().Unix() > expiration {
		return nil, fiber.NewError(fiber.StatusUnauthorized, "token expired")
	}

	userID, ok := claims["user_id"].(string)
	if !ok {
		return nil, fiber.NewError(fiber.StatusUnauthorized, "invalid user_id claim")
	}

	return &SignedDetails{
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Unix(expiration, 0)),
		},
		UserID: userID,
	}, nil
}
