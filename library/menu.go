package library

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func RunMenu() {
	lib := NewLibrary()
	reader := bufio.NewReader(os.Stdin)
	for {
		fmt.Println("\n========== LIBRARY ==========")
		fmt.Println("1. Add book")
		fmt.Println("2. Borrow book")
		fmt.Println("3. Return book")
		fmt.Println("4. List available books")
		fmt.Println("0. Back")
		fmt.Print("Choose an option: ")
		choice, _ := reader.ReadString('\n')
		choice = strings.TrimSpace(choice)

		switch choice {
		case "1":
			var book Book

			fmt.Print("Enter book ID: ")
			book.ID, _ = reader.ReadString('\n')
			book.ID = strings.TrimSpace(book.ID)

			fmt.Print("Enter book title: ")
			book.Title, _ = reader.ReadString('\n')
			book.Title = strings.TrimSpace(book.Title)

			fmt.Print("Enter author: ")
			book.Author, _ = reader.ReadString('\n')
			book.Author = strings.TrimSpace(book.Author)

			err := lib.AddBook(book)
			if err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Book added successfully!")
			}

		case "2":
			fmt.Print("Enter book ID: ")
			id, _ := reader.ReadString('\n')
			id = strings.TrimSpace(id)

			err := lib.BorrowBook(id)

			if err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Book borrowed successfully!")
			}

		case "3":
			fmt.Print("Enter book ID: ")
			id, _ := reader.ReadString('\n')
			id = strings.TrimSpace(id)

			err := lib.ReturnBook(id)

			if err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Book returned successfully!")
			}

		case "4":
			books := lib.ListAvailableBooks()

			if len(books) == 0 {
				fmt.Println("No available books.")
			} else {
				fmt.Println("\nAvailable books:")

				for _, book := range books {
					fmt.Printf("ID: %s | Title: %s | Author: %s\n",
						book.ID, book.Title, book.Author)
				}
			}

		case "0":
			return
		default:
			fmt.Println("Invalid option. Try again.")
		}
	}
}
