package handler

import (
	"fmt"
	"os"
	"strings"
)

type HandlerFunc func(int, []string)
type Handler struct {
	SplitArgs   bool
	HandlerFunc HandlerFunc
}
type HandlerMap struct {
	handlers map[string]Handler
}

func (handlerMap *HandlerMap) RegisterCommand(cmd string, handler Handler) {
	_, exist := handlerMap.handlers[cmd]
	if exist {
		panic("duplicate handler")
	}
	handlerMap.handlers[cmd] = handler
}

func (handlerMap *HandlerMap) HandlerMessage(uid int, cmd string, rawArg string) {
	handler, exist := handlerMap.handlers[cmd]
	if !exist {
		fmt.Println("404 Not Found")
		os.Exit(404)
	}

	if handler.SplitArgs {
		strArgs := strings.Split(rawArg, " ")
		handler.HandlerFunc(uid, strArgs)
	}

}
func NewHandlerMap() (handlerMap *HandlerMap) {
	handlerMap = &HandlerMap{handlers: make(map[string]Handler)}
	return
}
