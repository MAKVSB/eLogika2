package enums

type JWTTokenTypeEnum string

const (
	JWTTokenTypeAccess  JWTTokenTypeEnum = "ACCESS"
	JWTTokenTypeRefresh JWTTokenTypeEnum = "REFRESH"
	JWTTokenTypeApi     JWTTokenTypeEnum = "API"
)

var JWTTokenTypeEnumAll = []JWTTokenTypeEnum{
	JWTTokenTypeAccess,
	JWTTokenTypeRefresh,
	JWTTokenTypeApi,
}

func (w JWTTokenTypeEnum) TSName() string {
	switch w {
	case JWTTokenTypeAccess:
		return "ACCESS"
	case JWTTokenTypeRefresh:
		return "REFRESH"
	case JWTTokenTypeApi:
		return "API"
	default:
		return "???"
	}
}

type RevokedForEnum string

const (
	RevokedForUser  RevokedForEnum = "USER"
	RevokedForToken RevokedForEnum = "TOKEN"
)

var RevokedForEnumAll = []RevokedForEnum{
	RevokedForUser,
	RevokedForToken,
}

func (w RevokedForEnum) TSName() string {
	switch w {
	case RevokedForUser:
		return "USER"
	case RevokedForToken:
		return "TOKEN"
	default:
		return "???"
	}
}
