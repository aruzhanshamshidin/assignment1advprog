package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/aruzhanshamshidin/assignment1/bank"
	"github.com/aruzhanshamshidin/assignment1/company"
	"github.com/aruzhanshamshidin/assignment1/library"
	"github.com/aruzhanshamshidin/assignment1/shapes"
)

func main() {
	scanner := bufio.NewScanner(os.Stdin)

	// Create the data once, so it is kept when you go Back to the main menu
	lib := library.NewLibrary()
	account := bank.NewBankAccount("KZ001", "Student")

	for {
		fmt.Println("\n=== Main menu ===")
		fmt.Println("1 Library, 2 Shapes, 3 Company, 4 Bank, 0 Exit")
		fmt.Print("> ")
		if !scanner.Scan() {
			return
		}

		switch strings.TrimSpace(scanner.Text()) {
		case "1":
			library.Run(lib, scanner)
		case "2":
			shapes.Run()
		case "3":
			company.Run()
		case "4":
			bank.Run(account, scanner)
		case "0":
			fmt.Println("Bye!")
			return
		default:
			fmt.Println("Unknown option.")
		}
	}
}
