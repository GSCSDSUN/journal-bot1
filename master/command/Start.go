package command

import (
	"fmt"
	"github.com/PaulSonOfLars/gotgbot/v2"
	"github.com/PaulSonOfLars/gotgbot/v2/ext"
)

func Start(b *gotgbot.Bot, ctx *ext.Context) error {
	_, err := ctx.EffectiveMessage.Reply(b, fmt.Sprintf(
		"這是一個可以同步PsychonautWiki Journal的機器人 @%s.可自動同步并記錄您的用藥量 \n\n"+
			"并且使用 @%s inlinebot 在群聊中發佈你當前的用量并自動更新最新的Active用藥 \n\n"+
			"請將Journal APP->Settings->Export Data中導出的文件發送給我 我將自動同步並解析 \n\n"+
			"所有數據都經過后量子加密保存 \n\n"+
			"UID Hash算法: SHA-3 \n"+
			"數據加密密鑰派生算法: SIDH \n"+
			"數據加密密鑰算法: AES-256 \n\n"+
			"我們將使用您的各種觀測值和你的Passcode派生出最後的解密密鑰 使用該密鑰來解密最終的用藥數據 \n\n"+
			"問題反饋: @Yasura0kaHanabi \n\n"+
			"使用/reg 密碼來進行注冊", b.User.Username, b.User.Username), &gotgbot.SendMessageOpts{
		ParseMode: "HTML",
	})
	if err != nil {
		return fmt.Errorf("failed to send start message: %w", err)
	}
	return nil
}
