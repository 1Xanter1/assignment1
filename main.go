package main

func main() {
	//Task 1

	//lib := library.NewLibrary()
	//scanner := bufio.NewScanner(os.Stdin)
	//
	//for {
	//	fmt.Println("\n=== Library ===")
	//	fmt.Println("1. Add book")
	//	fmt.Println("2. Borrow")
	//	fmt.Println("3. Return")
	//	fmt.Println("4. List available")
	//	fmt.Println("0. Back")
	//	fmt.Print("> ")
	//
	//	scanner.Scan()
	//	choice := scanner.Text()
	//	switch choice {
	//	case "1":
	//		var book library.Book
	//
	//		fmt.Println("ID: ")
	//		scanner.Scan()
	//		book.Id = strings.TrimSpace(scanner.Text())
	//
	//		fmt.Println("Title: ")
	//		scanner.Scan()
	//		book.Title = strings.TrimSpace(scanner.Text())
	//
	//		fmt.Println("Author: ")
	//		scanner.Scan()
	//		book.Author = strings.TrimSpace(scanner.Text())
	//
	//		err := lib.AddBook(book)
	//
	//		if err != nil {
	//			fmt.Println("Error:", err)
	//		} else {
	//			fmt.Println("Book added.")
	//		}
	//
	//	case "2":
	//		fmt.Print("ID: ")
	//		scanner.Scan()
	//		id := strings.TrimSpace(scanner.Text())
	//
	//		err := lib.BorrowBook(id)
	//
	//		if err != nil {
	//			fmt.Println("Error:", err)
	//		} else {
	//			fmt.Println("Book borrowed.")
	//		}
	//
	//	case "3":
	//		fmt.Print("ID: ")
	//		scanner.Scan()
	//		id := strings.TrimSpace(scanner.Text())
	//
	//		err := lib.ReturnBook(id)
	//
	//		if err != nil {
	//			fmt.Println("Error:", err)
	//		} else {
	//			fmt.Println("Book returned.")
	//		}
	//
	//	case "4":
	//		books := lib.ListBooks()
	//
	//		if len(books) == 0 {
	//			fmt.Println("No available books.")
	//		} else {
	//			fmt.Println("\nAvailable books:")
	//
	//			for _, book := range books {
	//				fmt.Printf("ID: %s | Title: %s | Author: %s\n",
	//					book.Id, book.Title, book.Author)
	//			}
	//		}
	//
	//	case "0":
	//		fmt.Println("Returning to main menu...")
	//		return
	//
	//	default:
	//		fmt.Println("Invalid option.")
	//	}
	//}

	//Task 2

	//allShapes := []shapes.Shape{
	//
	//	shapes.Rectangle{
	//		Width:  4,
	//		Height: 3,
	//	},
	//
	//	shapes.Circle{
	//		Radius: 1,
	//	},
	//
	//	shapes.Square{
	//		Side: 2,
	//	},
	//
	//	shapes.Triangle{
	//		SideA: 3,
	//		SideB: 4,
	//		SideC: 5,
	//	},
	//}
	//
	//for _, shape := range allShapes {
	//	fmt.Printf("%T area: %.2f perimeter: %.2f\n", shape, shape.Area(), shape.Perimeter())
	//}

	// Task 3

	//fmt.Println("=== EMPLOYEE MANAGEMENT ===")
	//
	//c := company.NewCompany()
	//
	//e1 := company.FullTimeEmployee{
	//	ID:            1,
	//	Name:          "Alex",
	//	MonthlySalary: 300000,
	//}
	//
	//e2 := company.PartTimeEmployee{
	//	ID:          2,
	//	Name:        "John",
	//	HourlyRate:  2000,
	//	HoursWorked: 80,
	//}
	//
	//fmt.Println(c.AddEmployee(1, e1))
	//fmt.Println(c.AddEmployee(2, e2))
	//
	//c.ListEmployees()
	//fmt.Println("\n=== BANK ACCOUNT ===")
	//
	//account := bank.BankAccount{
	//	AccountNumber: "123456",
	//	HolderName:    "Alex",
	//	Balance:       10000,
	//}
	//
	//bankMenu(&account)
}

//func bankMenu(account *bank.BankAccount) {
//	reader := bufio.NewReader(os.Stdin)
//
//	for {
//		fmt.Println("\n--- BANK MENU ---")
//		fmt.Println("1. Deposit")
//		fmt.Println("2. Withdraw")
//		fmt.Println("3. Balance")
//		fmt.Println("4. Transaction history")
//		fmt.Println("5. Back")
//
//		fmt.Print("Choose an option: ")
//		choice, _ := reader.ReadString('\n')
//		choice = strings.TrimSpace(choice)
//
//		switch choice {
//		case "1":
//			fmt.Print("Enter deposit amount: ")
//			amount := readAmount(reader)
//
//			err := account.Deposit(amount)
//			if err != nil {
//				fmt.Println("Error:", err)
//			} else {
//				fmt.Println("Deposit successful!")
//			}
//
//		case "2":
//			fmt.Print("Enter withdrawal amount: ")
//			amount := readAmount(reader)
//
//			err := account.Withdraw(amount)
//			if err != nil {
//				fmt.Println("Error:", err)
//			} else {
//				fmt.Println("Withdrawal successful!")
//			}
//
//		case "3":
//			fmt.Printf("Balance: %.2f tenge\n", account.GetBalance())
//
//		case "4":
//			account.ListTransactions()
//
//		case "5":
//			fmt.Println("Returning to main program.")
//			return
//
//		default:
//			fmt.Println("Invalid option. Try again.")
//		}
//	}
//}
//func readAmount(reader *bufio.Reader) float64 {
//	input, _ := reader.ReadString('\n')
//	input = strings.TrimSpace(input)
//
//	amount, err := strconv.ParseFloat(input, 64)
//	if err != nil {
//		fmt.Println("Invalid number.")
//		return 0
//	}
//
//	return amount
//}
