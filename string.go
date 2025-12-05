package main

import (
	"fmt"
	"strconv"
	"sync"
)

var SETs = map[string]string{}
var SETsMu = sync.RWMutex{}

func Set(args []Value) Value {
	if len(args) != 2 { //参数错误
		return Value{typ: "error", str: "ERR wrong number of arguments for 'set' command"}
	}
	key := args[0].bulk
	value := args[1].bulk
	SETsMu.Lock()
	SETs[key] = value
	SETsMu.Unlock()
	return Value{typ: "string", str: "OK"}
}

func Get(args []Value) Value {
	if len(args) == 0 {
		return Value{typ: "error", str: "ERR wrong number of arguments for 'get' command"}
	}
	key := args[0].bulk
	SETsMu.RLock()
	value := SETs[key]
	SETsMu.RUnlock()
	return Value{typ: "bulk", bulk: value}
}

func Incr(args []Value) Value {
	if len(args) != 1 {
		return Value{typ: "error", str: "ERR wrong number of arguments for 'incr' command"}
	}
	SETsMu.Lock()
	defer SETsMu.Unlock()
	var intvalue int
	var err error
	key := args[0].bulk
	value, exists := SETs[key]
	if !exists {
		intvalue = 0
		SETs[key] = strconv.Itoa(intvalue + 1)
	} else {
		intvalue, err = strconv.Atoi(value)
		if err != nil {
			return Value{typ: "error", str: "ERR value is not an integer or out of range"}
		}
		SETs[key] = strconv.Itoa(intvalue + 1)
	}
	return Value{typ: "integer", num: intvalue + 1}
}

func Decr(args []Value) Value {
	if len(args) != 1 {
		return Value{typ: "error", str: "ERR wrong number of arguments for 'decr' command"}
	}
	SETsMu.Lock()
	defer SETsMu.Unlock()
	var intvalue int
	var err error
	key := args[0].bulk
	value, exists := SETs[key]
	if !exists {
		intvalue = 0
		SETs[key] = strconv.Itoa(intvalue - 1)
	} else {
		intvalue, err = strconv.Atoi(value)
		if err != nil {
			return Value{typ: "error", str: "ERR value is not an integer or out of range"}
		}
		SETs[key] = strconv.Itoa(intvalue - 1)
	}
	return Value{typ: "integer", num: intvalue - 1}
}

func Append(args []Value) Value {
	fmt.Println("append...")
	if len(args) != 2 {
		return Value{typ: "error", str: "ERR wrong number of arguments for 'append' command"}
	}
	SETsMu.Lock()
	defer SETsMu.Unlock()
	key := args[0].bulk
	value, ok := SETs[key]
	if !ok {
		SETs[key] = args[1].bulk
		return Value{typ: "integer", num: len(SETs[key])}
	}
	SETs[key] = value + args[1].bulk
	return Value{typ: "integer", num: len(SETs[key])}
}
