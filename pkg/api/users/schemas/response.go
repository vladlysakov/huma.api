package schemas

type LoginOutput struct {
	Body struct {
		Token string `json:"token"`
	} `json:"body"`
}

func NewLoginOutput(token string) *LoginOutput {
	output := &LoginOutput{}
	output.Body.Token = token
	return output
}
