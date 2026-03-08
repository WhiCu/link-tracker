package boterrors

import (
	"errors"
	"testing"

	. "github.com/smartystreets/goconvey/convey"
)

func TestUserMessage(t *testing.T) {
	Convey("UserMessage", t, func() {
		Convey("ErrNetwork", func() {
			So(UserMessage(ErrNetwork), ShouldEqual, "Сервис временно недоступен, попробуйте позже")
		})

		Convey("ErrChatAlreadyRegistered", func() {
			So(UserMessage(ErrChatAlreadyRegistered), ShouldEqual, "Вы уже зарегистрированы")
		})

		Convey("ErrChatNotFound", func() {
			So(UserMessage(ErrChatNotFound), ShouldEqual, "Чат не найден, используйте /start для регистрации")
		})

		Convey("ErrLinkAlreadyTracked", func() {
			So(UserMessage(ErrLinkAlreadyTracked), ShouldEqual, "Эта ссылка уже отслеживается")
		})

		Convey("ErrLinkNotFound", func() {
			So(UserMessage(ErrLinkNotFound), ShouldEqual, "Эта ссылка не найдена в списке отслеживаемых")
		})

		Convey("Неизвестная ошибка", func() {
			So(UserMessage(errors.New("unknown")), ShouldEqual, "Произошла непредвиденная ошибка")
		})
	})

	Convey("ToUserError", t, func() {
		Convey("Преобразование ошибки в пользовательскую", func() {
			err := ToUserError(ErrNetwork)
			So(err, ShouldNotBeNil)
			So(err.Error(), ShouldEqual, "Сервис временно недоступен, попробуйте позже")
		})
	})
}
