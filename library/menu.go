package library

import (
	"bufio"
	"fmt"
	"strings"
)

// ask prints a question and returns the line the user typed
func ask(sc *bufio.Scanner, question string) string {
	fmt.Print(question)
	sc.Scan()
	return strings.TrimSpace(sc.Text())
}

// Run shows the library menu until the user chooses 0
func Run(lib *Library, sc *bufio.Scanner) {
	for {
		fmt.Println("\n=== Library ===")
		fmt.Println("1. Add book 2. Borrow 3. Return 4. List available 0. Back")
		choice := ask(sc, "> ")

		switch choice {
		case "1":
			book := Book{
				ID:     ask(sc, "ID: "),
				Title:  ask(sc, "Title: "),
				Author: ask(sc, "Author: "),
			}
			if err := lib.AddBook(book); err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Book added.")
			}
		case "2":
			if err := lib.BorrowBook(ask(sc, "ID: ")); err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Book borrowed.")
			}
		case "3":
			if err := lib.ReturnBook(ask(sc, "ID: ")); err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Book returned.")
			}
		case "4":
			books := lib.ListAvailableBooks()
			if len(books) == 0 {
				fmt.Println("No available books.")
			}
			for _, b := range books {
				fmt.Printf("%s | %s | %s\n", b.ID, b.Title, b.Author)
			}
		case "0":
			return
		default:
			fmt.Println("Unknown option.")
		}
	}
}
