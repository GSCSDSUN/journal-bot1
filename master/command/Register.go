package command

import (
	"bytes"
	"fmt"
	"github.com/PaulSonOfLars/gotgbot/v2"
	"github.com/PaulSonOfLars/gotgbot/v2/ext"
	"log"
	"os/exec"
	"strconv"
	"strings"
)

func Register(b *gotgbot.Bot, ctx *ext.Context) error {
	args := strings.Split(ctx.Message.Text, " ")
	if len(args) < 1 || len(strings.TrimSpace(args[1])) < 5 {
		_, err := ctx.EffectiveMessage.Reply(b, "最小需要五位數的密碼", &gotgbot.SendMessageOpts{
			ParseMode: "HTML",
		})
		if err != nil {
			return fmt.Errorf("failed to send start message: %w", err)
		}
		return nil
	}
	cmd := exec.Command("./journal-bot-slave.exe")

	// 设置标准输入
	cmd.Stdin = bytes.NewBufferString("reg " + strconv.Itoa(int(ctx.Message.Chat.Id)) + "\n" + args[1])

	// 创建缓冲区捕获标准输出
	var stdout bytes.Buffer
	cmd.Stdout = &stdout

	// 启动并运行进程
	err := cmd.Run()
	if err != nil {
		log.Printf("Failed to run journal-bot-slave.exe: %v", err)
		return nil
	}

	// 获取标准输出
	output := stdout.String()
	log.Printf("Successfully ran journal-bot-slave.exe with input: %s, output: %s", "reg "+strconv.Itoa(int(ctx.Message.Chat.Id))+"\n\r"+args[1], output)

	_, err = ctx.EffectiveMessage.Reply(b, string(output), &gotgbot.SendMessageOpts{
		ParseMode: "HTML",
	})
	if err != nil {
		return fmt.Errorf("failed to send start message: %w", err)
	}
	return nil
}
