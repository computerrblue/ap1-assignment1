package library

import (
	"bufio"
	"fmt"
	"strings"
)

func RunMenu(l *Library, sc *bufio.Scanner) {
	for {
		fmt.Println()
		fmt.Println("Library:")
		fmt.Println("1. Add book  2. Borrow  3. Return  4. List available  0. Back")

		switch prompt(sc, "> ") {
		case "1":
			b := Book{
				ID:     prompt(sc, "ID: "),
				Title:  prompt(sc, "Title: "),
				Author: prompt(sc, "Author: "),
			}
			if err := l.AddBook(b); err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Book added.")
			}
		case "2":
			if err := l.BorrowBook(prompt(sc, "ID: ")); err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Book borrowed.")
			}
		case "3":
			if err := l.ReturnBook(prompt(sc, "ID: ")); err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Book returned.")
			}
		case "4":
			books := l.ListAvailableBooks()
			if len(books) == 0 {
				fmt.Println("No available books.")
			}
			for _, b := range books {
				fmt.Printf("[%s] %s by %s\n", b.ID, b.Title, b.Author)
			}
		case "0":
			return
		default:
			fmt.Println("Unknown option.")
		}
	}
}

func prompt(sc *bufio.Scanner, label string) string {
	fmt.Print(label)
	if !sc.Scan() {
		return "0"
	}
	return strings.TrimSpace(sc.Text())
}