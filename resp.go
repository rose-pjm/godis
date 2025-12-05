package main

//用于处理所有与缓冲区序列化和反序列化相关的代码
import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"strconv"
)

// 定义每种数据类型的常量
const (
	STRING  = '+' //简单字符串类型
	ERROR   = '-' //错误类型
	INTEGER = ':' //整数类型
	BULK    = '$' //批量字符串
	ARRAY   = '*' //数组类型
)

// 定义一个结构体，用于序列化和反序列化过程，它将保存所有从客户端接收到的所有命令和参数
type Value struct {
	typ   string  //保存数据类型
	str   string  //保存从简单字符串接收到的值
	num   int     //num持有从整数接收到的值
	bulk  string  //用于存储从大数据字符串接收到的字符串
	array []Value //包含所有从Array中接收到的值
}

type Resp struct {
	reader *bufio.Reader
}

// NewResp用来传递connction中的缓冲区
func NewResp(rd io.Reader) *Resp {
	return &Resp{reader: bufio.NewReader(rd)}
}

// readline用来从缓冲区中读取一行数据,在这个函数中，我们逐字节读取，知道遇到'\r',表示行的结束。然后，我们返回不包含最后两个字节（即'\r\n'）的行，以及行中的字节数
func (r *Resp) readline() (line []byte, n int, err error) { //返回读取的一行字符串（去掉末尾的'\r\n'）,读取的字节数，错误
	for {
		byte, err := r.reader.ReadByte()
		if err != nil {
			return nil, 0, err
		}
		n++
		line = append(line, byte)
		if len(line) >= 2 && line[len(line)-2] == '\r' {
			break
		}

	}
	return line[:len(line)-2], n, nil
}

// readinteger用来从缓冲区中读取整数
func (r *Resp) readinteger() (x int, n int, err error) { //返回读取的整数，读取的字节数，错误
	line, n, err := r.readline()
	if err != nil {
		return 0, 0, err
	}
	i64, err := strconv.ParseInt(string(line), 10, 64)
	if err != nil {
		return 0, 0, err
	}
	return int(i64), n, nil
}

func (r *Resp) Read() (Value, error) {
	_type, err := r.reader.ReadByte()
	if err != nil {
		return Value{}, err
	}
	switch _type {
	case ARRAY:
		return r.ReaderArray()
	case BULK:
		return r.ReaderBulk()
	case STRING:
		return r.ReaderString()
	case INTEGER:
		return r.ReaderInteger()
	case ERROR:
		return r.ReaderError()
	default:
		fmt.Println("unknow type")
		return Value{}, errors.New("unknow type")
	}

}

func (r *Resp) ReaderArray() (Value, error) {
	v := Value{}
	v.typ = "array"
	len, _, err := r.readinteger()
	if err != nil {
		return v, err
	}
	v.array = make([]Value, len)
	for i := 0; i < len; i++ { //循环反序列化array数组的内容
		value, err := r.Read()
		if err != nil {
			return Value{}, err
		}
		v.array[i] = value
	}
	return v, nil
}

func (r *Resp) ReaderBulk() (Value, error) {
	v := Value{}

	v.typ = "bulk"

	len, _, err := r.readinteger()
	if err != nil {
		return v, err
	}

	bulk := make([]byte, len)

	r.reader.Read(bulk)

	v.bulk = string(bulk)

	r.readline() //去掉末尾的\r\n

	return v, nil

}

func (r *Resp) ReaderString() (Value, error) {
	v := Value{}
	v.typ = "string"
	result, _, err := r.readline()
	if err != nil {
		return v, err
	}
	v.str = string(result)
	return v, nil
}

func (r *Resp) ReaderInteger() (Value, error) {
	v := Value{}
	v.typ = "integer"
	num, _, err := r.readinteger()
	if err != nil {
		return v, err
	}
	v.num = num
	return v, nil

}

func (r *Resp) ReaderError() (Value, error) {
	v := Value{}
	v.typ = "error"
	return v, nil
}

func (v Value) Marshal() []byte {
	switch v.typ {
	case "array":
		return v.marshalArray()
	case "bulk":
		return v.marshalBulk()
	case "string":
		return v.marshalString()
	case "null":
		return v.marshallNull()
	case "error":
		return v.marshallError()
	case "integer":
		return v.marshalInteger()
	default:
		return []byte{}
	}
}

func (v Value) marshalInteger() []byte {
	var bytes []byte
	bytes = append(bytes, INTEGER)
	bytes = append(bytes, strconv.Itoa(v.num)...)
	bytes = append(bytes, '\r', '\n')
	return bytes
}
func (v Value) marshalString() []byte {
	var bytes []byte
	bytes = append(bytes, STRING)
	bytes = append(bytes, v.str...)
	bytes = append(bytes, '\r', '\n')

	return bytes
}

func (v Value) marshalBulk() []byte {
	var bytes []byte
	bytes = append(bytes, BULK)
	bytes = append(bytes, strconv.Itoa(len(v.bulk))...)
	bytes = append(bytes, '\r', '\n')
	bytes = append(bytes, v.bulk...)
	bytes = append(bytes, '\r', '\n')
	return bytes
}

func (v Value) marshalArray() []byte {
	len := len(v.array)
	var bytes []byte
	bytes = append(bytes, ARRAY)
	bytes = append(bytes, strconv.Itoa(len)...)
	bytes = append(bytes, '\r', '\n')

	for i := 0; i < len; i++ { //循环序列化数组元素
		bytes = append(bytes, v.array[i].Marshal()...)
	}

	return bytes
}

func (v Value) marshallError() []byte {
	var bytes []byte
	bytes = append(bytes, ERROR)
	bytes = append(bytes, v.str...)
	bytes = append(bytes, '\r', '\n')

	return bytes
}

func (v Value) marshallNull() []byte {
	return []byte("$-1\r\n")
}

type Writer struct {
	writer io.Writer
}

func NewWriter(w io.Writer) *Writer {
	return &Writer{writer: w}
}

func (w *Writer) Write(v Value) error {
	var bytes = v.Marshal()
	_, err := w.writer.Write(bytes)
	if err != nil {
		return err
	}

	return nil
}
