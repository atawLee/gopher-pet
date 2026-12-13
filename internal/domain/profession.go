package domain

type Role string

const (
	Builder  Role = "구현"
	Guardian Role = "테스트"
	Writer   Role = "문서"
	Pilot    Role = "자동화"
	Hybrid   Role = "복합"
)

var roles = []Role{Builder, Guardian, Writer, Pilot}
