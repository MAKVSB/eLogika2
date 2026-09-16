package tokens

import (
	"database/sql"
	"strings"
	"time"

	"elogika.vsb.cz/backend/initializers"
	"elogika.vsb.cz/backend/models"
	"elogika.vsb.cz/backend/modules/auth/dtos"
	"elogika.vsb.cz/backend/modules/common"
	"elogika.vsb.cz/backend/modules/common/enums"
	helpers "elogika.vsb.cz/backend/services/auth"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

type AccessToken struct {
	models.AuthToken
	Issuer   string
	UserData dtos.LoggedUserDTO
}

func (t *AccessToken) GetInnerToken() models.AuthToken {
	return t.AuthToken
}

func (t *AccessToken) IsRevoked() bool {
	return helpers.GetInmemoryRevokeStore().IsRevoked(
		t.TokenID,
		t.UserID,
		t.IssuedAt,
	)
}

func (t *AccessToken) Parse(tokenStr string, allowExpired bool) *common.ErrorResponse {
	token, err := jwt.Parse(strings.TrimPrefix(tokenStr, "at_"), func(token *jwt.Token) (interface{}, error) {
		return initializers.GlobalAppConfig.ACCESS_SECRET, nil
	})

	if err != nil {
		return &common.ErrorResponse{
			Code:    401,
			Message: "Failed to parse access token",
			Details: err.Error(),
		}
	}

	if !token.Valid && !allowExpired {
		return &common.ErrorResponse{
			Code:    401,
			Message: "Token is expired",
		}
	}

	claims := token.Claims.(jwt.MapClaims)

	expTime, ok := claims["exp"].(float64)
	if !ok {
		return &common.ErrorResponse{
			Message: "Invalid eat claim",
		}
	}
	t.ExpiresAt = time.Unix(int64(expTime), 0)

	iat, ok := claims["iat"].(float64)
	if !ok {
		return &common.ErrorResponse{
			Message: "Invalid iat claim",
		}
	}
	t.IssuedAt = time.Unix(int64(iat), 0)

	userIDFloat, ok := claims["sub"].(float64)
	if !ok {
		return &common.ErrorResponse{
			Message: "Invalid sub claim",
		}
	}
	t.UserID = uint(userIDFloat)

	jti, ok := claims["jti"].(string)
	if !ok {
		return &common.ErrorResponse{
			Message: "Invalid jti claim",
		}
	}
	t.TokenID = jti

	iss, ok := claims["iss"].(string)
	if !ok {
		return &common.ErrorResponse{
			Message: "Invalid iss claim",
		}
	}
	t.Issuer = iss

	typ, ok := claims["type"].(string)
	if !ok {
		return &common.ErrorResponse{
			Message: "Invalid token type",
		}
	}
	t.TokenType = enums.JWTTokenTypeEnum(typ)

	userRaw, ok := claims["user"]
	if !ok {
		return &common.ErrorResponse{
			Message: "User claims not found",
		}
	}

	userMap, ok := userRaw.(map[string]interface{})
	if !ok {
		return &common.ErrorResponse{
			Message: "User claims invalid",
		}
	}

	userData, err := MapToStruct(userMap)
	if err != nil {
		return &common.ErrorResponse{
			Message: "User claims cannot be parsed",
		}
	}
	t.UserData = *userData
	return nil
}

func (t *AccessToken) Invalidate() *common.ErrorResponse {
	if err := initializers.DB.
		Model(&models.AuthToken{}).
		Where("token_id = ?", t.TokenID).
		Update("revoked_at", time.Now()).
		Update("revoked_for", enums.RevokedForToken).Error; err != nil {
		return &common.ErrorResponse{
			Code:    500,
			Message: "Failed to invalidate token",
		}
	}

	t.RevokedAt.Time = time.Now()
	t.RevokedAt.Valid = true
	t.RevokedFor = enums.RevokedForToken

	helpers.GetInmemoryRevokeStore().Add(t.AuthToken)

	return nil
}

func (t *AccessToken) InvalidateByUser() *common.ErrorResponse {
	if err := initializers.DB.
		Model(&models.AuthToken{}).
		Where("user_id = ? AND token_type = ?", t.UserID, t.TokenType).
		Update("revoked_at", time.Now().Add(-10*time.Second)). // for some reason tokens generated at the same time fail to validate
		Update("revoked_for", enums.RevokedForUser).Error; err != nil {
		return &common.ErrorResponse{
			Code:    500,
			Message: "Failed to invalidate token",
		}
	}

	t.RevokedAt.Time = time.Now().Add(-10 * time.Second) // for some reason tokens generated at the same time fail to validate
	t.RevokedAt.Valid = true
	t.RevokedFor = enums.RevokedForUser

	helpers.GetInmemoryRevokeStore().Add(t.AuthToken)

	return nil
}

func (AccessToken) InvalidateByUserID(userId uint) *common.ErrorResponse {
	if err := initializers.DB.
		Model(&models.AuthToken{}).
		Where("user_id = ? AND token_type = ?", userId, enums.JWTTokenTypeAccess).
		Update("revoked_at", time.Now()).
		Update("revoked_for", enums.RevokedForUser).Error; err != nil {
		return &common.ErrorResponse{
			Code:    500,
			Message: "Failed to invalidate token",
		}
	}

	helpers.GetInmemoryRevokeStore().Add(
		models.AuthToken{
			UserID: userId,
			RevokedAt: sql.NullTime{
				Time:  time.Now(),
				Valid: true,
			},
			RevokedFor: enums.RevokedForUser,
			ExpiresAt:  time.Now().Add(initializers.GlobalAppConfig.ACCESS_LENGTH),
			TokenType:  enums.JWTTokenTypeAccess,
		},
	)

	return nil
}

func (t *AccessToken) New(user dtos.LoggedUserDTO) (string, error) {
	timeFreeze := time.Now()

	t.TokenID = uuid.New().String()
	t.UserID = user.ID
	t.Issuer = "core.api.elogika.vsb.cz"
	t.IssuedAt = timeFreeze
	t.ExpiresAt = timeFreeze.Add(initializers.GlobalAppConfig.ACCESS_LENGTH)
	t.TokenType = enums.JWTTokenTypeAccess

	if err := initializers.DB.Create(&t.AuthToken).Error; err != nil {
		return "", err
	}

	claims := jwt.MapClaims{
		"iss":  t.Issuer,
		"sub":  t.UserID,
		"exp":  t.ExpiresAt.Unix(),
		"iat":  t.IssuedAt.Unix(),
		"jti":  t.TokenID,
		"type": t.TokenType,
		"user": user,
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString(initializers.GlobalAppConfig.ACCESS_SECRET)
	return "at_" + tokenString, err
}
