package main

import (
	"bufio"
	"fmt"
	"io"
	"os/exec"
	"strings"
	"time"
)

func main() {
	fmt.Printf("OpenSIPS Debugger by Roman Syrtlanov started at %s\n", time.Now().Format("2006-01-02 15:04:05"))
	cmd := exec.Command("opensips", "-d", "-D")
	pr, pw := io.Pipe()
	cmd.Stdout = pw
	cmd.Stderr = pw

	if err := cmd.Start(); err != nil {
		fmt.Printf("start error: %v\n", err)
		return
	}
	go func() {
		err := cmd.Wait()
		if err != nil {
			fmt.Printf("process exited: %v\n", err)
		}
		pw.Close()
	}()

	scanner := bufio.NewScanner(pr)
	scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)

	for scanner.Scan() {
		line := scanner.Text()
		if strings.Contains(line, "ERROR") || strings.Contains(line, "CRITICAL") {
			fmt.Println(line)
		}
	}
}
