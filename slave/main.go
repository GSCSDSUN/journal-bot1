package main

import (
	"fmt"
	"journal-bot-common/dao"
	"journal-bot-slave/handler"
	"journal-bot-slave/handler/impl"
	"os"
	"strconv"
)

func main() {
	err := dao.InitDB()
	if err != nil {
		panic(err)
	}
	handlerMap := handler.NewHandlerMap()
	handlerMap.RegisterCommand("reg", handler.Handler{
		SplitArgs:   true,
		HandlerFunc: impl.Register,
	})
	var command, uidStr, rawArgs string
	n, err := fmt.Scanln(&command, &uidStr)
	if n <= 0 || n < 2 || err != nil {
		fmt.Println("400 Bad Request 0x01 0x01")
		os.Exit(0)
		return
	}
	n, err = fmt.Scanf("%s", &rawArgs)
	if err != nil {
		fmt.Println("500 Internal Server Error 0x01 0x01")
		os.Exit(0)
		return
	}
	uid, err := strconv.Atoi(uidStr)
	if err != nil {
		fmt.Println("500 Internal Server Error 0x01 0x02")
		os.Exit(0)
		return
	}
	handlerMap.HandlerMessage(uid, command, rawArgs)
}
