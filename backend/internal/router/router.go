package router

import (
	"projectName/internal/handler"
	"projectName/pkg/jwt"
	"projectName/pkg/log"
)

type RouterDeps struct {
	Logger      *log.Logger
	JWT         *jwt.JWT
	UserHandler *handler.UserHandler
}
