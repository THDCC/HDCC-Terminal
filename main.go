package main

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"runtime"
)

func main() {
	//currentCoursePath := ""
	fmt.Println("Welome To the Hot Dawg Coding Courses terminal application. ")
	fmt.Println("Open a course? (y/n)")
	usePromt := bufio.NewScanner(os.Stdin)
	usePromt.Scan()
	switch usePromt.Text() {
	case "y":
		clearOutput()
    case "n":
        fmt.Println("ok, quiting...")
        clearOutput()
        os.Exit(0)
    default:
        fmt.Println("ok, quiting...")
        clearOutput()
        os.Exit(0)
	}
}

func clearOutput() {
    var cmd *exec.Cmd

    switch runtime.GOOS {
    case "windows":
        cmd = exec.Command("cmd", "/c", "cls")
    case "darwin", "linux":
        cmd = exec.Command("clear")
    default:
        fmt.Println("Unsupported OS:", runtime.GOOS)
        return
    }

    cmd.Stdout = os.Stdout
    if err := cmd.Run(); err != nil {
        fmt.Println("Failed to clear output:", err)
    }
}