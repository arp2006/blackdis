package main

import (
	"bufio"
	"fmt"
	"io"
	"log"
	"os"
	"strconv"
	"strings"
	"time"
)

type AOF struct {
	file *os.File
}

func OpenAOF(path string) (*AOF, error) {
	file, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_RDWR, 0644)
	if err != nil {
		return nil, err
	}
	return &AOF{file: file}, nil
}

func (a *AOF) Append(args ...string) error {
	var b strings.Builder
	fmt.Fprintf(&b, "*%d\r\n", len(args))
	for _, arg := range args {
		fmt.Fprintf(&b, "$%d\r\n%s\r\n", len(arg), arg)
	}
	_, err := a.file.WriteString(b.String())
	return err
}

func (a *AOF) Load(store *KVStore) error {
	if _, err := a.file.Seek(0, io.SeekStart); err != nil {
		return err
	}

	r := bufio.NewReader(a.file)
	for {
		args, err := readCommand(r)
		if err == io.EOF {
			break
		}
		if err == io.ErrUnexpectedEOF {
			log.Print("aof: ignoring incomplete last command")
			break
		}
		if err != nil {
			return err
		}

		switch strings.ToUpper(args[0]) {
		case "SET":
			if len(args) < 3 {
				return fmt.Errorf("aof: invalid SET command")
			}
			var expiry time.Time // zero = no expiry
			if len(args) == 5 && strings.EqualFold(args[3], "PXAT") {
				ms, err := strconv.ParseInt(args[4], 10, 64)
				if err != nil {
					return err
				}
				expiry = time.UnixMilli(ms)
				if time.Now().After(expiry) {
					store.Del(args[1]) // expired: drop any older value too
					continue
				}
			}
			store.Set(args[1], args[2], expiry)
		case "DEL":
			for _, key := range args[1:] {
				store.Del(key)
			}
		}
	}
	return nil
}

func (a *AOF) Rewrite(store *KVStore) error {
	path := a.file.Name()
	tmp := path + ".tmp"

	f, err := os.OpenFile(tmp, os.O_CREATE|os.O_TRUNC|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		return err
	}
	next := &AOF{file: f}

	store.mu.RLock()
	defer store.mu.RUnlock()

	for key, e := range store.data {
		if e.isExpired() {
			continue
		}
		record := []string{"SET", key, e.value}
		if !e.expiry.IsZero() {
			record = append(record, "PXAT", strconv.FormatInt(e.expiry.UnixMilli(), 10))
		}
		if err := next.Append(record...); err != nil {
			f.Close()
			return err
		}
	}

	if err := f.Sync(); err != nil {
		f.Close()
		return err
	}
	if err := os.Rename(tmp, path); err != nil {
		f.Close()
		return err
	}

	f.Close()
	file, err := os.OpenFile(path, os.O_APPEND|os.O_RDWR, 0644)
	if err != nil {
		return err
	}
	a.file.Close()
	a.file = file
	return nil
}

func (a *AOF) Clear() error {
	if err := a.file.Truncate(0); err != nil {
		return err
	}
	if err := a.file.Sync(); err != nil {
		return err
	}
	return nil
}
