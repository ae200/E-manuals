package main

import (
	"fmt"
		
)

func scanFloat() {

var intNum int
var tempTrunc float64

_, err := fmt.Scan(&tempTrunc)

if err != nil {
	fmt.Println("Error reading input:", err)
} else {
	intNum = int(tempTrunc)
	fmt.Println("truncated integer value: %d\n", intNum)
}

}
	


func main() {
	scanFloat()
}

