package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"

	"github.com/1Xanter1/assignment1/bank"
	"github.com/1Xanter1/assignment1/company"
	"github.com/1Xanter1/assignment1/library"
	"github.com/1Xanter1/assignment1/shapes"
)

func main() {
	reader := bufio.NewReader(os.Stdin)
	lib := library.NewLibrary()
	account := &bank.BankAccount{
		AccountNumber: "123456",
		HolderName:    "Alex",
		Balance:       10000,
	}

	for {
		fmt.Println("\n ASSIGNMENT 1 ")
		fmt.Println("1. Library Management System")
		fmt.Println("2. Shapes and Interfaces")
		fmt.Println("3. Employee Management System")
		fmt.Println("4. Bank Account Management System")
		fmt.Println("0. Exit")

		choice := readLine(reader, "Choose an exercise: ")

		switch choice {
		case "1":
			libraryMenu(reader, lib)
		case "2":
			showShapes()
		case "3":
			showEmployees()
		case "4":
			bankMenu(reader, account)
		case "0":
			fmt.Println("Goodbye!")
			return
		default:
			fmt.Println("Invalid option. Please choose 0-4.")
		}
	}
}

func libraryMenu(reader *bufio.Reader, lib *library.Library) {
	for {
		fmt.Println("\n=== LIBRARY ===")
		fmt.Println("1. Add book")
		fmt.Println("2. Borrow book")
		fmt.Println("3. Return book")
		fmt.Println("4. List available books")
		fmt.Println("0. Back to main menu")

		choice := readLine(reader, "Choose an option: ")

		switch choice {
		case "1":
			book := library.Book{
				Id:     readLine(reader, "ID: "),
				Title:  readLine(reader, "Title: "),
				Author: readLine(reader, "Author: "),
			}
			if err := lib.AddBook(book); err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Book added successfully.")
			}
		case "2":
			id := readLine(reader, "Book ID: ")
			if err := lib.BorrowBook(id); err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Book borrowed successfully.")
			}
		case "3":
			id := readLine(reader, "Book ID: ")
			if err := lib.ReturnBook(id); err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Book returned successfully.")
			}
		case "4":
			books := lib.ListAvailableBooks()
			if len(books) == 0 {
				fmt.Println("No available books.")
				continue
			}
			fmt.Println("\nAvailable books:")
			for _, book := range books {
				fmt.Printf("ID: %s | Title: %s | Author: %s\n", book.Id, book.Title, book.Author)
			}
		case "0":
			return
		default:
			fmt.Println("Invalid option. Please choose 0-4.")
		}
	}
}

func showShapes() {
	fmt.Println("\n=== SHAPES AND INTERFACES ===")
	allShapes := []shapes.Shape{
		shapes.Rectangle{Width: 4, Height: 3},
		shapes.Circle{Radius: 1},
		shapes.Square{Side: 2},
		shapes.Triangle{SideA: 3, SideB: 4, SideC: 5},
	}

	for _, shape := range allShapes {
		fmt.Printf("%T area: %.2f perimeter: %.2f\n", shape, shape.Area(), shape.Perimeter())
	}
}

func showEmployees() {
	fmt.Println("\n=== EMPLOYEE MANAGEMENT ===")
	c := company.NewCompany()

	e1 := company.FullTimeEmployee{ID: 1, Name: "Alex", MonthlySalary: 300000}
	e2 := company.PartTimeEmployee{ID: 2, Name: "John", HourlyRate: 2000, HoursWorked: 80}

	if err := c.AddEmployee(1, e1); err != nil {
		fmt.Println("Error:", err)
	}
	if err := c.AddEmployee(2, e2); err != nil {
		fmt.Println("Error:", err)
	}
	c.ListEmployees()
}

func bankMenu(reader *bufio.Reader, account *bank.BankAccount) {
	for {
		fmt.Println("\n=== BANK ACCOUNT ===")
		fmt.Println("1. Deposit")
		fmt.Println("2. Withdraw")
		fmt.Println("3. Check balance")
		fmt.Println("4. Transaction history")
		fmt.Println("0. Back to main menu")

		choice := readLine(reader, "Choose an option: ")
		switch choice {
		case "1":
			amount := readAmount(reader, "Enter deposit amount: ")
			if err := account.Deposit(amount); err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Deposit successful!")
			}
		case "2":
			amount := readAmount(reader, "Enter withdrawal amount: ")
			if err := account.Withdraw(amount); err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Withdrawal successful!")
			}
		case "3":
			fmt.Printf("Balance: %.2f tenge\n", account.GetBalance())
		case "4":
			account.ListTransactions()
		case "0":
			return
		default:
			fmt.Println("Invalid option. Please choose 0-4.")
		}
	}
}

func readLine(reader *bufio.Reader, prompt string) string {
	fmt.Print(prompt)
	input, err := reader.ReadString('\n')
	if err == io.EOF && len(input) == 0 {
		return "0"
	}
	return strings.TrimSpace(input)
}

func readAmount(reader *bufio.Reader, prompt string) float64 {
	for {
		input := readLine(reader, prompt)
		amount, err := strconv.ParseFloat(input, 64)
		if err == nil {
			return amount
		}
		fmt.Println("Invalid number. Please try again.")
	}
}
