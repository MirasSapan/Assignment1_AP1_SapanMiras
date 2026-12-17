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
	var account bank.BankAccount
	account.AccountNumber = "001"
	account.HolderName = "Sapan Miras"
	for {
		fmt.Println("\n=== Main menu ===")
		fmt.Println("1. Library  2. Shapes  3. Company  4. Bank  0. Exit")
		choice := read("> ")
		switch choice {
		case "1":
			libraryMenu(lib)
		case "2":
			showShapes()
		case "3":
			showCompany()
		case "4":
			bankMenu(&account)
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
		choice := read("> ")
		switch choice {
		case "1":
			var book library.Book
			book.ID = read("ID: ")
			book.Title = read("Title: ")
			book.Author = read("Author: ")
			if book.ID == "" || book.Title == "" || book.Author == "" {
				fmt.Println("All fields are required.")
				continue
			}
			err := lib.AddBook(book)
			report(err, "Book added.")
		case "2":
			id := read("ID: ")
			err := lib.BorrowBook(id)
			report(err, "Book borrowed.")
		case "3":
			id := read("ID: ")
			err := lib.ReturnBook(id)
			report(err, "Book returned.")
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
	names := []string{"Rectangle", "Circle", "Square", "Triangle"}
	for i, figure := range figures {
		area := figure.Area()
		perimeter := figure.Perimeter()
		fmt.Printf("%-10s area: %.2f  perimeter: %.2f\n", names[i], area, perimeter)
	}
}

func showCompany() {
	team := company.NewCompany()
	full := company.FullTimeEmployee{ID: 1, Name: "Amina", MonthlySalary: 350000}
	part := company.PartTimeEmployee{ID: 2, Name: "Arman", HourlyRate: 2500, HoursWorked: 60}
	err := team.AddEmployee(full.ID, full)
	if err != nil {
		fmt.Println(err)
		return
	}
	err = team.AddEmployee(part.ID, part)
	if err != nil {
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
			text := read("Amount: ")
			amount, err := strconv.ParseFloat(text, 64)
			if err != nil {
				fmt.Println("Invalid amount.")
				continue
			}
			if choice == "1" {
				err = account.Deposit(amount)
				report(err, "Deposit successful.")
			} else {
				err = account.Withdraw(amount)
				report(err, "Withdrawal successful.")
			}
		case "3":
			fmt.Printf("Balance: %.2f\n", account.GetBalance())
		case "4":
			if len(account.Transactions) == 0 {
				fmt.Println("No transactions.")
			}
			for i, transaction := range account.Transactions {
				fmt.Printf("%d. %s\n", i+1, transaction)
			}
		case "0":
			return
		default:
			fmt.Println("Invalid choice.")
		}
	}
}
