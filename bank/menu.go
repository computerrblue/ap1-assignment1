package bank

import (
	"bufio"
	"fmt"
	"strconv"
	"strings"
)

func RunMenu(a *BankAccount, sc *bufio.Scanner) {
	for {
		fmt.Println()
		fmt.Printf("=== Bank: %s (%s) ===\n", a.HolderName, a.AccountNumber)
		fmt.Println("1. Deposit  2. Withdraw  3. Balance  4. Transaction history  0. Back")
		switch prompt(sc, "> ") {
		case "1":
			amount, ok := readAmount(sc)
			if !ok {
				continue
			}
			if err := a.Deposit(amount); err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Printf("Deposited %.2f\n", amount)
			}
		case "2":
			amount, ok := readAmount(sc)
			if !ok {
				continue
			}
			if err := a.Withdraw(amount); err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Printf("Withdrew %.2f\n", amount)
			}
		case "3":
			fmt.Printf("Balance: %.2f\n", a.GetBalance())
		case "4":
			history := a.Transactions()
			if len(history) == 0 {
				fmt.Println("No transactions yet.")
			}
			for i, t := range history {
				fmt.Printf("%d. %-8s %10.2f  balance: %.2f\n", i+1, t.Type, t.Amount, t.BalanceAfter)
			}
		case "0":
			return
		default:
			fmt.Println("Unknown option.")
		}
	}
}

func readAmount(sc *bufio.Scanner) (float64, bool) {
	amount, err := strconv.ParseFloat(prompt(sc, "Amount: "), 64)
	if err != nil {
		fmt.Println("Error: not a number")
		return 0, false
	}
	return amount, true
}

func prompt(sc *bufio.Scanner, label string) string {
	fmt.Print(label)
	if !sc.Scan() {
		return "0"
	}
	return strings.TrimSpace(sc.Text())
}
