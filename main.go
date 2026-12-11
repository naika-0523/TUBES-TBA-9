package main
import (
	"fmt"
	"os"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("penggunaan: go run . path/to/input.cpp")
		os.Exit(1)
	}
data, err := os.ReadFile(os.Args[1])
if err != nil {
	fmt.Println("gagal membaca file:", err)
	os.Exit(1)
}

strs := split(string(data))
tokens, ok := multidfa(strs)
if !ok {
	fmt.Println("Syntax Error")
	return
}

fmt.Print("[")
for i, t := range tokens {
	if i > 0 {
	fmt.Print(", ")
}
fmt.Print(string(t))
}
fmt.Println("]")
}