# DECISIONS – Assignment 1

## 1. Why does Library use a map and BankAccount use a slice?

In `library/library.go`, the Library structure uses `map[string]Book` because every book has a unique ID. This makes it easy to find a book directly using its ID in methods such as `BorrowBook` and `ReturnBook`. In `bank.go`, the BankAccount structure uses `[]transactions` because transactions should be stored as a history in the order they happen. If I would swap these collections, finding books would become less convenient, and transaction history would lose its natural order if stored in a map

## 2. Name one method that must have a pointer receiver

In `bank.go`, the `Deposit` and `Withdraw` methods use pointer receivers: `func (b *BankAccount) Deposit(...)` and `func (b *BankAccount) Withdraw(...)`. They need pointer receivers because they modify the account balance and add new transactions to the slice. With a value receiver, the method would work with a copy of the BankAccount, so changes to the balance would not affect the original account. I checked this by depositing and withdrawing money and then calling `GetBalance()` to see that the original balance had changed

## 3. How does ListEmployees print the correct details for each employee?

In `company.go`, the Company structure stores employees in `map[uint64]Employee`. The Employee interface requires every employee type to implement the `GetDetails() string` method. Both `FullTimeEmployee` and `PartTimeEmployee` implement this method and return different information about themselves. In `ListEmployees()`, the program simply calls `e.GetDetails()` without checking the concrete employee type. Go automatically calls the correct implementation depending on the employee stored in the map

## 4. How would you change the library to list books in the order they were added?

I would keep the existing map in `library.go` because it is useful for finding books by ID. I would try to add another field, like`bookOrder []string`, to the Library structure to store book ids in insertion order. In the `AddBook()` method, I would append the new book ID to this slice after successfully adding the book to the map. Then I would update `ListBooks()` to loop through `bookOrder` and get each book from the map, checking whether it is available. This would preserve the original insertion order while keeping fast book lookup by id