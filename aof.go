package main

import (
	"bufio"
	"io"
	"os"
	"sync"
	"time"
)

type Aof struct {
	file *os.File      // 内部实现了io.Reader接口
	rd   *bufio.Reader //缓冲读取器
	mu   sync.Mutex
}

func NewAof(path string) (*Aof, error) {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0666)
	if err != nil {
		return nil, err
	}
	//创建一个Aof对象
	aof := &Aof{
		file: f,
		rd:   bufio.NewReader(f),
	}
	//创建一个后台线程进行持久化
	go func() {
		for {
			aof.mu.Lock()
			aof.file.Sync()
			aof.mu.Unlock()
			time.Sleep(time.Second)
		}
	}()
	return aof, nil
}

// 关闭资源
func (aof *Aof) Close() error {
	aof.mu.Lock()
	defer aof.mu.Unlock()
	return aof.file.Close()
}
func (aof *Aof) Write(v Value) error {
	aof.mu.Lock()
	defer aof.mu.Unlock()
	_, err := aof.file.Write(v.Marshal())
	if err != nil {
		return err
	}
	return nil
}

func (aof *Aof) Read(callback func(value Value)) error {
	aof.mu.Lock()
	defer aof.mu.Unlock()
	resp := NewResp(aof.file)

	// aof文件中可能包含多个命令，循环读取.
	for {
		value, err := resp.Read() //从文件中读取一个命令
		if err == nil {
			callback(value) //执行命令
			continue
		}
		//读到文件末尾，跳出循环
		if err == io.EOF {
			break
		}
		return err
	}
	return nil
}
