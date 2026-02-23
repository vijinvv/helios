package job

func NewService(repo Repository) Service {
	return &serviceImpl{repo: repo}
}

type Service interface{}

type serviceImpl struct {
	repo Repository
}
