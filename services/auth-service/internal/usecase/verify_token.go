package usecase

// VerifyTokenUseCase validates an access token and returns the caller identity.
type VerifyTokenUseCase struct{ tokens TokenService }

func NewVerifyTokenUseCase(tokens TokenService) *VerifyTokenUseCase {
	return &VerifyTokenUseCase{tokens: tokens}
}

func (uc *VerifyTokenUseCase) Execute(raw string) (*Identity, error) {
	return uc.tokens.Parse(raw)
}
