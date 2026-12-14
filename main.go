package main

import (
	"assignment1/shapes"
	"fmt"
)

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

	allShapes := []shapes.Shape{

		shapes.Rectangle{
			Width:  4,
			Height: 3,
		},

		shapes.Circle{
			Radius: 1,
		},

		shapes.Square{
			Side: 2,
		},

		shapes.Triangle{
			SideA: 3,
			SideB: 4,
			SideC: 5,
		},
	}

	for _, shape := range allShapes {
		fmt.Printf("%T area: %.2f perimeter: %.2f\n", shape, shape.Area(), shape.Perimeter())
	}

}
