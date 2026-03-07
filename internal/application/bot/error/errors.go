package boterrors

import "errors"

var (
	ErrNetwork               = errors.New("network error")
	ErrChatAlreadyRegistered = errors.New("chat already registered")
	ErrChatNotFound          = errors.New("chat not found")
	ErrLinkAlreadyTracked    = errors.New("link already tracked")
	ErrLinkNotFound          = errors.New("link not found")
)

// UserMessage возвращает человекочитаемое сообщение для отображения пользователю.
func UserMessage(err error) string {
	switch {
	case errors.Is(err, ErrNetwork):
		return "Сервис временно недоступен, попробуйте позже"
	case errors.Is(err, ErrChatAlreadyRegistered):
		return "Вы уже зарегистрированы"
	case errors.Is(err, ErrChatNotFound):
		return "Чат не найден, используйте /start для регистрации"
	case errors.Is(err, ErrLinkAlreadyTracked):
		return "Эта ссылка уже отслеживается"
	case errors.Is(err, ErrLinkNotFound):
		return "Эта ссылка не найдена в списке отслеживаемых"
	default:
		return "Произошла непредвиденная ошибка"
	}
}

// ToUserError оборачивает ошибку в человекочитаемое сообщение.
func ToUserError(err error) error {
	return errors.New(UserMessage(err))
}
