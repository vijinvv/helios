package job

import "net/http"

func NewHandler(s Service) Handler {
	return &handlerImpl{service: s}
}

type Handler interface {
	CreateJob(w http.ResponseWriter, r *http.Request)
}

type handlerImpl struct {
	service Service
}

func (h *handlerImpl) CreateJob(w http.ResponseWriter, r *http.Request) {}
