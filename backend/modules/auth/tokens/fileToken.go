package tokens

import (
	"strings"
	"time"

	"elogika.vsb.cz/backend/initializers"
	"elogika.vsb.cz/backend/models"
	"elogika.vsb.cz/backend/modules/common"
	"elogika.vsb.cz/backend/modules/common/enums"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

type FileToken struct {
	models.AuthToken
	Issuer string
	Files  []uint
}

func (t *FileToken) GetInnerToken() models.AuthToken {
	return t.AuthToken
}

func (t *FileToken) IsRevoked() bool {
	return false
}

func (t *FileToken) Parse(tokenStr string, allowExpired bool) *common.ErrorResponse {
	token, err := jwt.Parse(strings.TrimPrefix(tokenStr, "f_"), func(token *jwt.Token) (interface{}, error) {
		return initializers.GlobalAppConfig.ACCESS_SECRET, nil
	})

	if err != nil && err.Error() != "token has invalid claims: token is expired" && !allowExpired {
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

	filesRaw, ok := claims["files"]
	if ok {
		rawList, ok := filesRaw.([]interface{})
		if !ok {
			return &common.ErrorResponse{Message: "Invalid files format"}
		}

		filesList := make([]uint, len(rawList))

		for i, v := range rawList {
			if num, ok := v.(float64); ok {
				filesList[i] = uint(num)
			} else if num, ok := v.(int); ok {
				filesList[i] = uint(num)
			} else {
				return &common.ErrorResponse{Message: "File ID is not a number"}
			}
		}
		t.Files = filesList
	}

	return nil
}

func (t *FileToken) Invalidate() *common.ErrorResponse {
	return nil
}

func (t *FileToken) InvalidateByUser() *common.ErrorResponse {
	return nil
}

func (FileToken) InvalidateByUserID(userId uint) *common.ErrorResponse {
	return nil
}

func (t *FileToken) New(userId uint, allowedFiles []uint, duration time.Duration) (string, error) {
	timeFreeze := time.Now()

	t.TokenID = uuid.New().String()
	t.UserID = userId
	t.Issuer = "core.api.elogika.vsb.cz"
	t.IssuedAt = timeFreeze
	t.ExpiresAt = timeFreeze.Add(duration)
	t.TokenType = enums.JWTTokenTypeAccess

	if err := initializers.DB.Create(&t.AuthToken).Error; err != nil {
		return "", err
	}

	claims := jwt.MapClaims{
		"iss":   t.Issuer,
		"sub":   t.UserID,
		"exp":   t.ExpiresAt.Unix(),
		"iat":   t.IssuedAt.Unix(),
		"jti":   t.TokenID,
		"type":  t.TokenType,
		"files": allowedFiles,
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString(initializers.GlobalAppConfig.ACCESS_SECRET)
	return "f_" + tokenString, err
}
