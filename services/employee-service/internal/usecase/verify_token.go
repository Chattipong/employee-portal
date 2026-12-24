package usecase

type VerifyTokenUseCase struct{ tokens TokenParser }

func NewVerifyTokenUseCase(tokens TokenParser) *VerifyTokenUseCase {
	return &VerifyTokenUseCase{tokens: tokens}
}

func (uc *VerifyTokenUseCase) Execute(raw string) (*Identity, error) { return uc.tokens.Parse(raw) }
