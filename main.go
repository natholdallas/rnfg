package main

import (
	"flag"
	"fmt"
	"math/rand"
	"os"
	"strings"
)

const chars = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789"

func main() {
	path := "."
	flag.StringVar(&path, "path", ".", "target path")
	flag.Parse()

	entries, _ := os.ReadDir(path)
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		name := entry.Name()
		fmt.Println(name)
	}

	var input string
	fmt.Print("\nare you sure ? (y/N): ")
	fmt.Scanln(&input)

	if strings.ToLower(input) != "y" {
		fmt.Println("canceled")
		return
	}

	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		name := entry.Name()
		extension := name[strings.LastIndex(name, "."):]
		o := mkpath(path, name)
		n := mkpath(path, char(30)+extension)
		err := os.Rename(o, n)
		if err != nil {
			fmt.Println(err)
		} else {
			fmt.Println(n)
		}
	}
}

func mkpath(path string, s string) string {
	if path == "." {
		return s
	}
	return path + s
}

func char(length int) string {
	var result string
	counter := 0
	for counter < length {
		result += string(chars[rand.Intn(len(chars))])
		counter++
	}
	return result
}
