package main

import (
	"fmt"
	"net"
	"strings"
)

func main() {
	l, err := net.Listen("tcp", ":6379")
	fmt.Println("listening...")
	if err != nil {
		panic(err)
	}
	conn, err := l.Accept()
	if err != nil {
		fmt.Println(err)
		return
	}
	defer conn.Close()
	r := NewResp(conn)
	w := NewWriter(conn)
	a, err := NewAof("database.aof")
	if err != nil {
		fmt.Println(err)
		return
	}
	defer a.Close()
	a.Read(func(value Value) {
		command := strings.ToUpper(value.array[0].bulk)
		handler, exists := Handlers[command]
		if !exists {
			fmt.Println("Invalid command:" + command)
			return
		}
		handler(value.array[1:])
	})
	for {
		value, err := r.Read() //将数据解析成Value结构体
		if err != nil {
			fmt.Println(err)
			return
		}
		if value.typ != "array" {
			fmt.Println("Invalid request, expected array")
		}
		if len(value.array) == 0 {
			fmt.Println("Invalid request, empty array")
		}

		command := strings.ToUpper(value.array[0].bulk)
		args := value.array[1:]
		handler, ok := Handlers[command]
		if !ok {
			fmt.Println("Invalid command")
			w.Write(Value{typ: "string", str: ""})
			continue
		}
		if command == "SET" || command == "HSET" {
			a.Write(value)
		}
		result := handler(args)
		w.Write(result)
	}
}
