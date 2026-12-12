package fiberinterstate

import (
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/fatih/color"
	"github.com/gofiber/fiber/v3"
)

// -------------------------------------------------------------------------------------------------------------------------------------

var (
	green_clr  = color.New(color.FgGreen).SprintFunc()
	white_clr  = color.New(color.Bold, color.FgWhite).SprintFunc()
	cian_clr   = color.New(color.FgCyan).SprintFunc()
	yellow_clr = color.New(color.FgYellow).SprintFunc()

	blue_clr = color.New(color.FgBlue).SprintFunc()
)

// -------------------------------------------------------------------------------------------------------------------------------------

func socketPath() string {

	socketFile := fmt.Sprintf("fiberinterstate-%d.sock", os.Getpid())

	if fiber.IsChild() {

		socketFile = fmt.Sprintf("fiberinterstate-%d.sock", os.Getppid())
	}

	//fmt.Println(os.Getpid(), " socketPath()", "socketFile=", socketFile)

	return filepath.Join(os.TempDir(), socketFile)
}

// -------------------------------------------------------------------------------------------------------------------------------------

func init() {
	rand.Seed(time.Now().UnixNano())
}

func RandStringRunes(n int) string {
	letterRunes := []rune("abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ1234567890")
	b := make([]rune, n)
	for i := range b {
		b[i] = letterRunes[rand.Intn(len(letterRunes))]
	}
	return string(b)
}

func EventLogAdd(tag string, msg ...string) {

	pref := ""

	pref += blue_clr("| ")

	pid := strconv.Itoa(os.Getpid())
	pref += "[" + pid + "] "

	_dt := time.Now().Format("2006-01-02 15:04:05.000")
	pref += "[" + _dt + "] "

	pref += "[" + tag + "] "

	msgConcat := strings.Join(msg, " ")

	pref += msgConcat

	if FiberInterstateConfig.LogEnable {
		fmt.Println(pref)
	}
}
