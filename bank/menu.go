package bank

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func RunMenu() {
	account := NewBankAccount("10001", "Ardak", 1000)
	reader := bufio.NewReader(os.Stdin)

	for {
		fmt.Println("\n========== BANK ACCOUNT ==========")
		fmt.Println("1. Deposit")
		fmt.Println("2. Withdraw")
		fmt.Println("3. Balance")
		fmt.Println("4. Transaction History")
		fmt.Println("0. Back")
		fmt.Print("Choose an option: ")

		choice, _ := reader.ReadString('\n')
		choice = strings.TrimSpace(choice)

		switch choice {
		case "1", "2":
			fmt.Print("Enter amount: ")
			input, _ := reader.ReadString('\n')
			amount, err := strconv.ParseFloat(strings.TrimSpace(input), 64)

			if err != nil {
				fmt.Println("Invalid amount.")
				continue
			}

			if choice == "1" {
				err = account.Deposit(amount)
			} else {
				err = account.Withdraw(amount)
			}

			if err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Operation successful!")
			}

		case "3":
			fmt.Printf("Current balance: %.2f\n", account.GetBalance())

		case "4":
			fmt.Println("\nTransaction History:")

			if len(account.Transactions) == 0 {
				fmt.Println("No transactions yet.")
			}

			for _, transaction := range account.Transactions {
				fmt.Printf("%s: %.2f | Balance: %.2f\n",
					transaction.Type,
					transaction.Amount,
					transaction.BalanceAfter)
			}

		case "0":
			return
		default:
			fmt.Println("Invalid option. Try again.")
		}
	}
}
