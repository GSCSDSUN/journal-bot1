package impl

import (
	"crypto/rand"
	"fmt"
	"github.com/bwmarrin/snowflake"
	"journal-bot-common/dao"
	"journal-bot-common/model"
	"journal-bot-common/utils"
	"math"
	"math/big"
	"os"
	"strconv"
	"strings"
)

func Register(uid int, args []string) {
	snowflake, err := snowflake.NewNode(1)
	if len(args) < 1 && len(strings.TrimSpace(args[0])) < 5 {
		fmt.Println("最小需要五位數的金鑰")
		os.Exit(0)
	}
	slat, err := utils.GenerateRandomBytes(1024)
	if err != nil {
		fmt.Println("500 Internal Server Error 0x02 0x01")
		os.Exit(0)
	}
	slatHash := utils.SHA256ToString(slat)
	seed, err := rand.Int(rand.Reader, big.NewInt(math.MaxInt64))
	if err != nil {
		fmt.Println("500 Internal Server 0x02 0x02")
		os.Exit(0)
	}
	err = dao.Users.Create(&model.Users{
		Id:   int64(snowflake.Generate()),
		Uid:  utils.SHA256ToString([]byte(strconv.Itoa(uid))),
		Slat: slatHash,
		Seed: int(seed.Int64()),
	})

	if err != nil {
		fmt.Println("500 Internal Server 0x02 0x03")
		os.Exit(0)
	}
	fmt.Println("注册成功")
	os.Exit(0)
}
