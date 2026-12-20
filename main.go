package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/computerrblue/assignment1/bank"
	"github.com/computerrblue/assignment1/company"
	"github.com/computerrblue/assignment1/library"
	"github.com/computerrblue/assignment1/shapes"
)

func main() {
	sc := bufio.NewScanner(os.Stdin)
	lib := library.NewLibrary()
	account := bank.NewBankAccount("KZ001", "Amir")

	for {
		fmt.Println()
		fmt.Println("1. Library  2. Shapes  3. Company  4. Bank  0. Exit")
		fmt.Print("> ")
		if !sc.Scan() {
			return
		}
		switch strings.TrimSpace(sc.Text()) {
		case "1":
			library.RunMenu(lib, sc)
		case "2":
			shapes.Run()
		case "3":
			company.Run()
		case "4":
			bank.RunMenu(account, sc)
		case "0":
			fmt.Println("Bye!")
			return
		default:
			fmt.Println("Not implemented yet.")
		}
	}
}
