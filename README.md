## How to Run

1. Open the project folder in the terminal1

* Initialize the module if necessary:

* go mod init assignment1

2. Run the program:

* go run .

## Exercise 1 – Library Management System

File: library/library.go

The library uses a map to store books. Each book has an ID, title, author and borrowing status.

Available operations:

Add a book.

Borrow a book.

Return a book.

List available books.

Sample session:

=== Library ===
1. Add book
2. Borrow
3. Return
4. List available
0. Back

> 1
ID: 101
Title: The Hobbit
Author: J.R.R. Tolkien
Book added.

> 4
Available books:
ID: 101 | Title: The Hobbit | Author: J.R.R. Tolkien

> 2
ID: 101
Book borrowed.

> 4
No available books.

## Exercise 2 – Shapes and Interfaces

File: shapes/shapes.go

This exercise demonstrates interfaces and polymorphism.

The Shape interface contains two methods:

Area()

Perimeter()

Four shapes implement this interface:

Rectangle

Circle

Square

Triangle

Sample session:

Rectangle area: 12.00 perimeter: 14.00
Circle area: 3.14 perimeter: 6.28
Square area: 4.00 perimeter: 8.00
Triangle area: 6.00 perimeter: 12.00

## Exercise 3 – Employee Management System

File: company/company.go

This exercise demonstrates interfaces and storing different employee types in one map.

The Employee interface contains the GetDetails() method.

There are two employee types:

FullTimeEmployee

PartTimeEmployee

The Company stores employees and displays their information.

Sample session:

=== EMPLOYEE MANAGEMENT ===

ID: 1, Name: Alex, Monthly Salary: 300000.00
ID: 2, Name: John, Hourly Rate: 2000.00, Hours Worked: 80

Note: Employee display order may vary because Go maps do not guarantee iteration order.

## Exercise 4 – Bank Account Management System

File: bank/bank.go

This exercise demonstrates pointer receivers, slices and error handling.

The BankAccount structure stores:

Account number

Account holder name

Current balance

Transaction history

Available operations:

Deposit money.

Withdraw money.

Check balance.

View transaction history.

Sample session:

=== BANK ACCOUNT ===

--- BANK MENU ---
1. Deposit
2. Withdraw
3. Balance
4. Transaction history
5. Back

Choose an option: 1
Enter deposit amount: 5000
Deposit successful!

Choose an option: 2
Enter withdrawal amount: 2000
Withdrawal successful!

Choose an option: 3
Balance: 13000.00 tenge

Choose an option: 4
deposit: 5000.00 tenge
withdraw: 2000.00 tenge