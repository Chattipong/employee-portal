package usecase

type VerifyTokenUseCase struct{ tokens TokenParser }

func NewVerifyTokenUseCase(t TokenParser) *VerifyTokenUseCase { return &VerifyTokenUseCase{tokens: t} }

func (uc *VerifyTokenUseCase) Execute(raw string) (*Identity, error) { return uc.tokens.Parse(raw) }
