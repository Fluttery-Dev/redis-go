package main

import (
	"strings"
	"sync"
)

type CommandHandler func(args []value) value

var data = map[string]string{}
var dataRWMutex sync.RWMutex

func HandlePing(args []value) value {
	return value{Type: STRING, Str: "PONG"}
}

func HandleEcho(args []value) value {

	if len(args) < 1 {
		return value{Type: ERROR, Str: "Need at least 1 Argument for Echo"}
	}

	// var ans string
	// for _, val := range args {
	// 	ans += val.Bulk
	// }

	return args[0]
}

func HandleSet(args []value) value {

	if len(args) != 2 {
		return value{Type: ERROR, Str: "SET command needs 2 arguments"}
	}

	key, val := args[0].Bulk, args[1].Bulk

	dataRWMutex.Lock()
	data[key] = val
	dataRWMutex.Unlock()

	return value{Type: STRING, Str: "OK"}
}

func HandleGet(args []value) value {
	if len(args) != 1 {
		return value{Type: ERROR, Str: "GET command needs 1 arguments"}
	}

	key := args[0].Bulk

	dataRWMutex.RLock()
	if val, ok := data[key]; ok {
		return value{Type: BULK, Bulk: val}
	}
	dataRWMutex.RUnlock()

	return value{Type: STRING, Str: "Key does not exist"}
}

var handlers = map[string]CommandHandler{
	"PING": HandlePing,
	"ECHO": HandleEcho,
	"SET":  HandleSet,
	"GET":  HandleGet,
}

func ExecuteCommand(val value) value {

	if val.IsNull || len(val.Array) < 1 {
		return value{Type: ERROR, Str: "Invalid Command"}
	}

	command := strings.ToUpper(val.Array[0].Bulk)

	if handler, ok := handlers[command]; ok {
		return handler(val.Array[1:])
	}
	return value{Type: ERROR, Str: "Invalid Command"}
}
