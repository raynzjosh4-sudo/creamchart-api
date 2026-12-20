package types

type TokenPayload struct {
	Sub string `json:"sub"`
	Exp int64  `json:"exp"`
}
