package user_transport_http

type UserHttpHandler struct {
	userService UserService
}

type UserService interface{}

func NewUserHttpHandler(userService UserService) *UserHttpHandler {
	return &UserHttpHandler{
		userService: userService,
	}
}
