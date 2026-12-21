package main

import "strings"

type CommandHandler func(args []value) value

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

// func HandleSet(args []value) value

// func HandleGet(args []value) value

var handlers = map[string]CommandHandler{
	"PING": HandlePing,
	"ECHO": HandleEcho,
	// "SET":  HandleSet,
	// "GET":  HandleGet,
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
