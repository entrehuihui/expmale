package tools

import (
	"log"
	"os"
	"runtime"
)

// SetLog 设置日志输出
func SetLog() {
	SetRPCLog()
	SetWEBLog()
}

// RPC RPC输出日志
var RPC *log.Logger

// SetRPCLog 设置log输出
func SetRPCLog() {
	RPC = log.New(os.Stdout, "[RPC] ", log.Ldate|log.Ltime)
}

// WEB web输出日志
var WEB *log.Logger

// SetWEBLog 设置log输出
func SetWEBLog() {
	WEB = log.New(os.Stdout, "[WEB] ", log.Ldate|log.Ltime)
}

func Recover() {
	if err := recover(); err != nil {
		PrintStack()
	}
}

func PrintStack() {
	var buf [4096]byte
	n := runtime.Stack(buf[:], false)
	log.Printf("==> %s\n", string(buf[:n]))
}
