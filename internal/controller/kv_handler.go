package http

import (
	"github.com/yclw/keivei/internal/service"
)

type KvHandler struct {
	kvService *service.KvService
}

func NewKvHandler(kvService *service.KvService) *KvHandler {
	return &KvHandler{
		kvService: kvService,
	}
}
