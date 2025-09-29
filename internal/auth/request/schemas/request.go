package schemas

type AuthenticationInput struct {
	Auth string `header:"Authorization" example:"Bearer {token}"`
}
