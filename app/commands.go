package main

import (
	"strconv"
	"strings"
	"sync"
	"time"
)

type CommandHandler func(args []value) value

type Data struct {
	value string
	exp   time.Time
}

var data = map[string]Data{}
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

	if len(args) < 2 {
		return value{Type: ERROR, Str: "SET command needs at least 2 arguments"}
	}

	key, val := args[0].Bulk, args[1].Bulk

	mapVal := Data{value: val}

	if len(args) > 2 {
		exptype := strings.ToUpper(args[2].Bulk)
		ttl, err := strconv.Atoi(args[3].Bulk)

		if err != nil {
			return value{Type: ERROR, Str: "Invalid TTL"}
		}

		if exptype == "EX" {
			ttl *= 1000
		}

		mapVal.exp = time.Now().Add(time.Millisecond * time.Duration(ttl))
	}

	dataRWMutex.Lock()
	data[key] = mapVal
	dataRWMutex.Unlock()

	return value{Type: STRING, Str: "OK"}
}

func HandleGet(args []value) value {
	if len(args) != 1 {
		return value{Type: ERROR, Str: "GET command needs a key"}
	}

	key := args[0].Bulk

	dataRWMutex.RLock()
	mapVal, ok := data[key]
	dataRWMutex.RUnlock()

	if !ok || (!mapVal.exp.IsZero() && mapVal.exp.Before(time.Now())) {
		delete(data, key)
		return value{Type: BULK, IsNull: true}
	}
	return value{Type: BULK, Bulk: mapVal.value}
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
