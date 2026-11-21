package main
	
import (
    "bufio"
    "fmt"
    "os"
    "strconv"
)

func main(){
	scanner := bufio.NewScanner(os.Stdin)
    scanner.Scan()
    name := scanner.Text()
    scanner.Scan()
    age, _ := strconv.Atoi(scanner.Text())
    fmt.Printf("Hello, %s! You are %d years old.\n", name, age)
}