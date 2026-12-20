package bank

import (
	"bufio"
	"fmt"
	"strconv"
	"strings"
)

func ask(sc *bufio.Scanner, question string) string {
	fmt.Print(question)
	sc.Scan()
	return strings.TrimSpace(sc.Text())
}

// askAmount asks for a number and converts the text to float64
func askAmount(sc *bufio.Scanner) (float64, error) {
	text := ask(sc, "Amount: ")
	return strconv.ParseFloat(text, 64)
}

// Run shows the bank menu until the user chooses 0
func Run(acc *BankAccount, sc *bufio.Scanner) {
	for {
		fmt.Printf("\n=== Bank (%s, %s) ===\n", acc.AccountNumber, acc.HolderName)
		fmt.Println("1. Deposit 2. Withdraw 3. Balance 4. History 0. Back")
		choice := ask(sc, "> ")

		switch choice {
		case "1", "2":
			amount, err := askAmount(sc)
			if err != nil {
				fmt.Println("Error: please type a number")
				continue
			}
			if choice == "1" {
				err = acc.Deposit(amount)
			} else {
				err = acc.Withdraw(amount)
			}
			if err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Done.")
			}
		case "3":
			fmt.Printf("Balance: %.2f\n", acc.GetBalance())
		case "4":
			if len(acc.Transactions) == 0 {
				fmt.Println("No transactions yet.")
			}
			for i, t := range acc.Transactions {
				fmt.Printf("%d. %s %.2f\n", i+1, t.Type, t.Amount)
			}
		case "0":
			return
		default:
			fmt.Println("Unknown option.")
		}
	}
}
