package main

import (
	"fmt"
	"sync"
)

var HETs = map[string]map[string]string{}
var HETsMu = sync.RWMutex{}

func Hset(args []Value) Value {
	if len(args) != 3 {
		return Value{typ: "error", str: "ERR wrong number of arguments for 'hset' command"}
	}
	key1 := args[0].bulk
	key2 := args[1].bulk
	value := args[2].bulk
	HETsMu.Lock()
	if HETs[key1] == nil {
		HETs[key1] = map[string]string{}
	}
	HETs[key1][key2] = value
	HETsMu.Unlock()
	return Value{typ: "string", str: "OK"}
}

func Hget(args []Value) Value {
	//fmt.Println("hget")
	if len(args) != 2 {
		return Value{typ: "error", str: "ERR wrong number of arguments for 'hget' command"}
	}
	key := args[0].bulk
	key2 := args[1].bulk
	HETsMu.RLock()
	value, ok := HETs[key][key2]
	HETsMu.RUnlock()
	//fmt.Println(value)
	if !ok {
		return Value{typ: "bulk", bulk: ""}
	}

	return Value{typ: "bulk", bulk: value}
}

func HgetAll(args []Value) Value {
	fmt.Println("hgetall")
	if len(args) != 1 {
		return Value{typ: "error", str: "ERR wrong number of arguments for 'hgetall' command"}
	}
	key1 := args[0].bulk
	HETsMu.RLock()
	value := HETs[key1]
	if len(value) == 0 {
		return Value{typ: "array", array: []Value{}}
	}
	result := make([]Value, 0, len(value)*2)
	for field, value1 := range value {
		result = append(result, Value{typ: "bulk", bulk: field})
		result = append(result, Value{typ: "bulk", bulk: value1})
	}
	HETsMu.RUnlock()
	return Value{typ: "array", array: result}
}
