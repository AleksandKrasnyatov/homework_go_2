package constants

// Блок constants закрепляет:
// const, iota, enum-like значения, switch,
// статусы, роли, приоритеты, типы событий и простые текстовые маппинги.

const appName = "go-homework-2"

const maxAttempts = 3

// Статусы оплаты.
const (
	StatusNew = iota
	StatusPaid
	StatusCanceled
)

// Роли пользователя.
const (
	RoleGuest = iota
	RoleUser
	RoleAdmin
)

// Приоритеты задачи.
const (
	PriorityLow = iota + 1
	PriorityMedium
	PriorityHigh
)

// Типы событий.
const (
	EventCreated = iota
	EventUpdated
	EventDeleted
)

// AppName возвращает имя приложения.
func AppName() string {
	return appName
}

// MaxAttempts возвращает максимальное количество попыток.
func MaxAttempts() int {
	return maxAttempts
}

// StatusText возвращает текстовое представление статуса.
func StatusText(status int) string {
	switch status {
	case StatusNew:
		return "new"
	case StatusPaid:
		return "paid"
	case StatusCanceled:
		return "canceled"
	}
	return "unknown"
}

// IsFinalStatus проверяет, является ли статус финальным.
func IsFinalStatus(status int) bool {
	switch status {
	case StatusPaid, StatusCanceled:
		return true
	default:
		return false
	}
}

// NextStatus возвращает следующий статус.
func NextStatus(status int) int {
	switch status {
	case StatusNew:
		return StatusPaid
	case StatusPaid, StatusCanceled:
		return status
	}

	return StatusNew
}

// RoleText возвращает текстовое представление роли.
func RoleText(role int) string {
	switch role {
	case RoleGuest:
		return "guest"
	case RoleUser:
		return "user"
	case RoleAdmin:
		return "admin"
	}

	return "unknown"
}

// CanEdit проверяет, может ли пользователь редактировать данные.
func CanEdit(role int) bool {
	if role == RoleAdmin {
		return true
	}
	return false
}

// HTTPStatusText возвращает текст HTTP-статуса.
func HTTPStatusText(code int) string {
	const (
		statusOk         = 200
		statusCreated    = 201
		statusBadRequest = 400
		statusNotFound   = 404
	)

	switch code {
	case statusOk:
		return "OK"
	case statusCreated:
		return "Created"
	case statusBadRequest:
		return "Bad Request"
	case statusNotFound:
		return "Not Found"
	}

	return "Unknown"
}

// DayType возвращает тип дня недели.
func DayType(day int) string {
	const (
		monday = iota + 1
		tuesday
		wednesday
		thursday
		friday
		saturday
		sunday
	)

	switch day {
	case monday, tuesday, wednesday, thursday, friday:
		return "working"
	case saturday, sunday:
		return "weekend"
	}

	return "unknown"
}

// PriorityText возвращает текстовое представление приоритета.
func PriorityText(priority int) string {
	switch priority {
	case PriorityLow:
		return "low"
	case PriorityMedium:
		return "medium"
	case PriorityHigh:
		return "high"
	}

	return "unknown"
}

// IsKnownStatus проверяет, известен ли статус.
func IsKnownStatus(status int) bool {
	switch status {
	case StatusNew, StatusPaid, StatusCanceled:
		return true
	default:
		return false
	}
}

// PaymentStateText возвращает текст состояния оплаты.
func PaymentStateText(paid, canceled bool) string {
	if canceled {
		return "canceled"
	}
	if paid {
		return "paid"
	}
	return "pending"
}

// TrafficLightAction возвращает действие по цвету светофора.
func TrafficLightAction(color string) string {
	const (
		red    = "red"
		yellow = "yellow"
		green  = "green"
	)

	switch color {
	case red:
		return "stop"
	case yellow:
		return "wait"
	case green:
		return "go"
	}

	return "unknown"
}

// GradeText возвращает текстовую оценку по score.
func GradeText(score int) string {
	switch true {
	case score <= 100 && score >= 90:
		return "excellent"
	case score <= 89 && score >= 75:
		return "good"
	case score <= 74 && score >= 50:
		return "passed"
	case score <= 49 && score >= 0:
		return "retry"
	}

	return "invalid"
}

// EventTypeText возвращает текстовое представление типа события.
func EventTypeText(eventType int) string {
	switch eventType {
	case EventCreated:
		return "created"
	case EventUpdated:
		return "updated"
	case EventDeleted:
		return "deleted"
	}

	return "unknown"
}
