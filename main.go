package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/sapanmiras/assignment1/bank"
	"github.com/sapanmiras/assignment1/company"
	"github.com/sapanmiras/assignment1/library"
	"github.com/sapanmiras/assignment1/shapes"
)

var input = bufio.NewScanner(os.Stdin)

func read(prompt string) string {
	fmt.Print(prompt)
	if !input.Scan() {
		if err := input.Err(); err != nil {
			fmt.Println("Input error:", err)
		}
		os.Exit(0)
	}
	return strings.TrimSpace(input.Text())
}

func report(err error, message string) {
	if err != nil {
		fmt.Println("Error:", err)
	} else {
		fmt.Println(message)
	}
}

func main() {
	lib := library.NewLibrary()
	account := &bank.BankAccount{AccountNumber: "001", HolderName: "Sapan Miras"}
	for {
		fmt.Println("\n=== Main menu ===")
		fmt.Println("1. Library  2. Shapes  3. Company  4. Bank  0. Exit")
		switch read("> ") {
		case "1":
			libraryMenu(lib)
		case "2":
			showShapes()
		case "3":
			showCompany()
		case "4":
			bankMenu(account)
		case "0":
			return
		default:
			fmt.Println("Invalid choice.")
		}
	}
}

func libraryMenu(lib *library.Library) {
	for {
		fmt.Println("\n=== Library ===")
		fmt.Println("1. Add book  2. Borrow  3. Return  4. List available  0. Back")
		switch read("> ") {
		case "1":
			book := library.Book{ID: read("ID: "), Title: read("Title: "), Author: read("Author: ")}
			if book.ID == "" || book.Title == "" || book.Author == "" {
				fmt.Println("All fields are required.")
				continue
			}
			report(lib.AddBook(book), "Book added.")
		case "2":
			report(lib.BorrowBook(read("ID: ")), "Book borrowed.")
		case "3":
			report(lib.ReturnBook(read("ID: ")), "Book returned.")
		case "4":
			books := lib.ListAvailableBooks()
			if len(books) == 0 {
				fmt.Println("No available books.")
			}
			for _, book := range books {
				fmt.Printf("%s | %s | %s\n", book.ID, book.Title, book.Author)
			}
		case "0":
			return
		default:
			fmt.Println("Invalid choice.")
		}
	}
}

func showShapes() {
	figures := []shapes.Shape{
		shapes.Rectangle{Width: 3, Height: 4},
		shapes.Circle{Radius: 1},
		shapes.Square{Side: 2},
		shapes.Triangle{SideA: 3, SideB: 4, SideC: 5},
	}
	for _, figure := range figures {
		name := strings.TrimPrefix(fmt.Sprintf("%T", figure), "shapes.")
		fmt.Printf("%-10s area: %.2f  perimeter: %.2f\n", name, figure.Area(), figure.Perimeter())
	}
}

func showCompany() {
	team := company.NewCompany()
	full := company.FullTimeEmployee{ID: 1, Name: "Amina", MonthlySalary: 350000}
	part := company.PartTimeEmployee{ID: 2, Name: "Arman", HourlyRate: 2500, HoursWorked: 60}
	if err := team.AddEmployee(full.ID, full); err != nil {
		fmt.Println(err)
		return
	}
	if err := team.AddEmployee(part.ID, part); err != nil {
		fmt.Println(err)
		return
	}
	team.ListEmployees()
}

func bankMenu(account *bank.BankAccount) {
	for {
		fmt.Printf("\n=== Bank | %s | %s ===\n", account.AccountNumber, account.HolderName)
		fmt.Println("1. Deposit  2. Withdraw  3. Balance  4. Transaction history  0. Back")
		choice := read("> ")
		switch choice {
		case "1", "2":
			amount, err := strconv.ParseFloat(read("Amount: "), 64)
			if err != nil {
				fmt.Println("Invalid amount.")
				continue
			}
			if choice == "1" {
				report(account.Deposit(amount), "Deposit successful.")
			} else {
				report(account.Withdraw(amount), "Withdrawal successful.")
			}
		case "3":
			fmt.Printf("Balance: %.2f\n", account.GetBalance())
		case "4":
			if len(account.Transactions) == 0 {
				fmt.Println("No transactions.")
			}
			for i, transaction := range account.Transactions {
				fmt.Printf("%d. %s %.2f | Balance: %.2f\n", i+1, transaction.Kind, transaction.Amount, transaction.BalanceAfter)
			}
		case "0":
			return
		default:
			fmt.Println("Invalid choice.")
		}
	}
}
