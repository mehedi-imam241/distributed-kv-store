package main

import (
	"bufio"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

type Engine struct {
	data map[string]int64
	file *os.File
	mu   sync.Mutex
}

const keyValueSeparator = " "

func NewEngine() *Engine {

	filepath, err := kvDataFilePath("data.txt")

	if err != nil {
		log.Fatal(err)
	}

	file, err := os.OpenFile(filepath, os.O_CREATE|os.O_RDWR, 0644)

	if err != nil {
		log.Fatal(err)
	}

	return &Engine{
		data: make(map[string]int64),
		file: file,
		mu:   sync.Mutex{},
	}
}

func kvDataFilePath(fileName string) (string, error) {
	homeDir, err := os.UserHomeDir()

	if err != nil {
		return "", fmt.Errorf("Failed to resolve home director: %w", err)
	}

	dirPath := filepath.Join(homeDir, ".config", "kvstore")

	if err := os.MkdirAll(dirPath, 0755); err != nil {
		return "", err
	}

	filePath := filepath.Join(dirPath, fileName)

	return filePath, nil
}

func clearStorage() {
	filePath, _ := kvDataFilePath("data.txt")
	os.Remove(filePath)
}

func (e *Engine) Set(key, value string) error {
	if strings.ContainsAny(key, " \n\r") {
		return fmt.Errorf("invalid key: cannot contain spaces or newlines")
	}
	if strings.ContainsAny(value, "\n\r") {
		return fmt.Errorf("invalid value: cannot contain newlines")
	}

	if strings.Contains(key, tombstone) {
		return fmt.Errorf("invalid value: cannot contain reserved keyword")
	}

	e.mu.Lock()
	defer e.mu.Unlock()

	err := e.setRaw(key, value)
	if err != nil {
		return err
	}
	return nil
}

func (e *Engine) setRaw(key string, value string) error {
	offset, err := e.saveToFile(key, value)
	if err != nil {
		return err
	}

	e.setKey(key, offset)
	return nil
}

func (e *Engine) setKey(key string, offset int64) {
	e.data[key] = offset
}

func (e *Engine) saveToFile(key string, value string) (int64, error) {
	offset, err := e.file.Seek(0, io.SeekEnd)
	if err != nil {
		return 0, fmt.Errorf("error seeking file: %w", err)
	}

	if _, err := e.file.WriteString(key + keyValueSeparator + value + "\n"); err != nil {
		return 0, fmt.Errorf("error appending text: %w", err)
	}

	return offset, nil
}

func (e *Engine) Get(key string) (string, error) {
	e.mu.Lock()
	defer e.mu.Unlock()

	offset, ok := e.data[key]
	if !ok {
		return "", fmt.Errorf("key not found: %s", key)
	}

	// offset to entry line + key + ' '
	return e.getRaw(offset, key)
}

func (e *Engine) getRaw(offset int64, key string) (string, error) {
	if _, err := e.file.Seek(offset+int64(len(key))+1, io.SeekStart); err != nil {
		return "", err
	}

	reader := bufio.NewReader(e.file)
	line, err := reader.ReadString('\n')

	if err != nil {
		return "", err
	}

	return strings.TrimSpace(line), nil
}

const tombstone = "__tombstone__"

func (e *Engine) Delete(key string) error {
	e.mu.Lock()
	defer e.mu.Unlock()

	if _, exists := e.data[key]; !exists {
		return nil
	}

	delete(e.data, key)

	e.saveToFile(tombstone, key)

	return nil
}

const SleepingTime = 5

func (e *Engine) Compact() error {
	for {
		time.Sleep(SleepingTime * time.Second)

		fmt.Println("Compacting file...")
		e.mu.Lock()

		m, _ := e.loadMapFromFile()

		err := e.file.Truncate(0)

		if err != nil {
			e.mu.Unlock()
			fmt.Println(err)
		}

		for k, v := range m {
			e.setRaw(k, v)
		}

		e.mu.Unlock()
	}
}

func (e *Engine) Restore() {
	e.mu.Lock()
	defer e.mu.Unlock()

	mp, _ := e.loadContentFromFile()

	for _, fileEntry := range mp {
		if fileEntry.Key == tombstone {
			delete(e.data, fileEntry.Value)
			continue
		}

		e.setKey(fileEntry.Key, int64(fileEntry.Offset))
	}
}

func (e *Engine) Close() {
	e.file.Close()
}

func (e *Engine) loadMapFromFile() (map[string]string, error) {
	m := make(map[string]string)
	content, _ := e.loadContentFromFile()

	for _, item := range content {

		if item.Key == tombstone {
			delete(m, item.Value)

			continue
		}

		m[item.Key] = item.Value
	}

	return m, nil
}

type FileEntry struct {
	Offset int
	Key    string
	Value  string
}

func (e *Engine) loadContentFromFile() ([]FileEntry, error) {
	if _, err := e.file.Seek(0, io.SeekStart); err != nil {
		return nil, fmt.Errorf("failed to seek to start: %w", err)
	}

	reader := bufio.NewReader(e.file)

	var content []FileEntry
	var offset int

	for {
		line, err := reader.ReadString('\n')

		if len(line) > 0 {
			trimmed := strings.TrimRight(line, "\r\n")

			k, v, found := strings.Cut(trimmed, keyValueSeparator)

			if found {
				content = append(content, FileEntry{
					Key:    k,
					Value:  v,
					Offset: offset,
				})
			}
		}

		offset += len(line)

		if err != nil {
			if err == io.EOF {
				break
			}

			return nil, fmt.Errorf("error reading file: %w", err)
		}
	}

	return content, nil
}
