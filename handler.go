package main

var Handlers = map[string]func([]Value) Value{
	"PING":    ping,
	"SET":     Set,
	"GET":     Get,
	"HGET":    Hget,
	"HSET":    Hset,
	"HGETALL": HgetAll,
	"INCR":    Incr,
	"DECR":    Decr,
	"APPEND":  Append,
}

func ping(args []Value) Value {
	if len(args) == 0 { //没有传入字符串
		return Value{typ: "string", str: "PONG"}
	}
	return Value{typ: "string", str: args[0].bulk}
}
