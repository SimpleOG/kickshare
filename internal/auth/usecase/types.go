package usecase

// Полностью независимая от внешних уровней структура. Хендлер будет собирать именно эти данные и не важно из какого источника они придут(типа grpc Request или Rest json и тд).
// То есть по идее это DTO
type RegisterCmd struct {
	Email    string
	Password string
}
type LoginCmd struct {
	Email    string
	Password string
}
