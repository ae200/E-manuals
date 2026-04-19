package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func caseStrScan() {
	// Enter a string
	fmt.Print("Enter a string: ")
	sScanner := bufio.NewScanner(os.Stdin)
	sScanner.Scan()
   
	newInput := sScanner.Text()

	// Convert the new input to lower case
	lowerCase :=  strings.ToLower(newInput)

	// Trim the whitespace/newlines
	lowerCase = strings.TrimSpace(lowerCase) 

	// Check for conditions, hasprefix i, hassufix n and contains a
	if strings.HasPrefix(lowerCase, "i") &&
	   strings.HasSuffix(lowerCase, "n") &&
	   strings.Contains(lowerCase, "a") {
		fmt.Println("Found!")
	   } else {
		fmt.Println("Not Found!")
	   }

}

func main() {
	caseStrScan()
}