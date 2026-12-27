# DECISIONS – Assignment 1

## 1. Why does Library use a map and BankAccount use a slice?

In `library/library.go`, the Library structure uses `map[string]Book` because every book has a unique ID. This makes it easy to find a book directly using its ID in methods such as `BorrowBook` and `ReturnBook`. In `bank.go`, the BankAccount structure uses `[]transactions` because transactions should be stored as a history in the order they happen. If I would swap these collections, finding books would become less convenient, and transaction history would lose its natural order if stored in a map

## 2. Name one method that must have a pointer receiver

In `bank.go`, the `Deposit` and `Withdraw` methods use pointer receivers: `func (b *BankAccount) Deposit(...)` and `func (b *BankAccount) Withdraw(...)`. They need pointer receivers because they modify the account balance and add new transactions to the slice. With a value receiver, the method would work with a copy of the BankAccount, so changes to the balance would not affect the original account. I checked this by depositing and withdrawing money and then calling `GetBalance()` to see that the original balance had changed

## 3. How does ListEmployees print the correct details for each employee?

In `company.go`, the Company structure stores employees in `map[uint64]Employee`. The Employee interface requires every employee type to implement the `GetDetails() string` method. Both `FullTimeEmployee` and `PartTimeEmployee` implement this method and return different information about themselves. In `ListEmployees()`, the program simply calls `e.GetDetails()` without checking the concrete employee type. Go automatically calls the correct implementation depending on the employee stored in the map

## 4. How would you change the library to list books in the order they were added?

I would keep the existing map in `library.go` because it is useful for finding books by ID. I would try to add another field, like`bookOrder []string`, to the Library structure to store book ids in insertion order. In the `AddBook()` method, I would append the new book ID to this slice after successfully adding the book to the map. Then I would update `ListBooks()` to loop through `bookOrder` and get each book from the map, checking whether it is available. This would preserve the original insertion order while keeping fast book lookup by id


## Checkpoint – week 2 practice, 17.12.2026

Alnur, SE-2506. On my own (no partner): I wrote my answers first and checked them against my own code.

### Summary

- Ping-pong: answered 6 card(s) (✓ 5, ~ 0, ✗ 1), in writing.
- Bug forecast (on my own): 3 of 3 symptoms forecast right.
- Change race: Employees in order – 3/3 tests in 8:19.
- Recall: 5 of 5 answers about my code exactly right.

### Official check (A1 handout)

| #   | Check                | Result | Note                                                                                                                                                                               |
| --- | -------------------- | ------ | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| 1   | go run, menu, go vet | Passed | I run both commands. After "go run . " all demos run successfully, after "go vet" the output was empty                                                                             |
| 2   | Library errors       | Passed | After adding booking "B1" and trying to add it again, it sends me an error that indicates a dublicate. When trying to borrow a book that was never added it sends me another error |
| 3   | Shapes 3-4-5         | Passed | The triangle prints correct info. Area: 6.00; perim: 12.00;                                                                                                                        |
| 4   | Bank edge cases      | Passed | It sends an error when trying to deposit 0. It sends another error when trying to withdraw more money than you have. History shows only successful operations                      |

- The clearest name, and why: GetBalance() - return avaiable balance on bank account
- The least clear name, and why: I don't have any vague names in my code

#### Requirements sweep

| ID  | Requirement                                                                       | Result | Note |
| --- | --------------------------------------------------------------------------------- | ------ | ---- |
| P1  | Four lowercase packages; only main.go has package main                            | OK     | –    |
| P2  | go run . works and go vet ./... is clean                                          | OK     | –    |
| L1  | Book has ID (string), Title, Author, IsBorrowed (bool)                            | OK     | –    |
| L2  | Library keeps a map[string]Book; NewLibrary() *Library makes the map              | OK     | –    |
| L3  | AddBook refuses a duplicate ID                                                    | OK     | –    |
| L4  | BorrowBook refuses a missing or already borrowed book                             | OK     | –    |
| L5  | ReturnBook refuses a missing or not borrowed book                                 | OK     | –    |
| L6  | ListAvailableBooks shows only books that are not borrowed                         | OK     | –    |
| L7  | Menu: Add, Borrow, Return, List available, Back                                   | OK     | –    |
| S1  | Shape interface with Area() and Perimeter() (float64)                             | OK     | –    |
| S2  | Rectangle, Circle, Square, Triangle implement Shape; triangle uses Heron          | OK     | –    |
| S3  | One []Shape loop prints type, area, perimeter with 2 decimals                     | OK     | –    |
| C1  | Employee interface with GetDetails() string                                       | OK     | –    |
| C2  | FullTimeEmployee and PartTimeEmployee both implement Employee                     | OK     | –    |
| C3  | Company keeps map[uint64]Employee; NewCompany() *Company                          | OK     | –    |
| C4  | AddEmployee refuses a duplicate ID                                                | OK     | –    |
| C5  | ListEmployees prints the details of every employee                                | OK     | –    |
| B1  | BankAccount has AccountNumber, HolderName, Balance (float64), a transaction slice | OK     | –    |
| B2  | Deposit refuses 0 and negative amounts                                            | OK     | –    |
| B3  | Withdraw refuses 0, negative and more than the balance                            | OK     | –    |
| B4  | GetBalance() returns the balance                                                  | OK     | –    |
| B5  | Only successful operations go into the history                                    | OK     | –    |
| B6  | Menu: Deposit, Withdraw, Balance, Transaction history, Back                       | OK     | –    |

### Fix before Sunday 23:59

Nothing found in class.

### Ping-pong cards I answered

| Card                  | Req. | Topic                 | Result | My prediction                                                                                                 | Did what A1 asks |
| --------------------- | ---- | --------------------- | ------ | ------------------------------------------------------------------------------------------------------------- | ---------------- |
| go vet                | P2   | Packages and names    | ✓      | go vet wouldnt print anything at first, but after adding the "fmt.Printf("%d\n", "x")" it will print an error | –                |
| Zero and minus        | B2   | Errors and edge cases | ✓      | it will fail and return an error                                                                              | –                |
| Same list twice?      | L6   | Maps                  | ✗      | B1, B2, B3, B4                                                                                                | –                |
| x = append(x, …)      | B5   | Slices and append     | ✓      | –                                                                                                             | –                |
| One loop, four shapes | S3   | Interfaces            | ✓      | –                                                                                                             | –                |
| Same ID twice         | L3   | Errors and edge cases | ✓      | This book already exists                                                                                      | –                |

### Bug forecast – on my own

| Bug                | My forecast                                                                                                      | What I saw                                                                                         | Result |
| ------------------ | ---------------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------- | ------ |
| Upside-down list   | this will print the books that are borrowed instead of the books that are availible                              | I saw that the books that were borrowed                                                            | ✓      |
| Wrong key          | This will search the duplicate books by their tittle instead of id                                               | I saw that it checks tittle and not id                                                             | ✓      |
| Friendly overdraft | This will change the condition of withdraw, allowing the function only if the amount is smaller than balance+100 | It checks the condition incorrectly. Allowing withdraws only if amount if smaller than balance+100 | ✓      |

### Recall – my code from memory

| Question                                                                       | My answer                                       | Result |
| ------------------------------------------------------------------------------ | ----------------------------------------------- | ------ |
| The exact name and type of the field where BankAccount keeps its transactions. | Transactions  []transactions                    | ✓      |
| The exact error message when you borrow a book that does not exist.            | "Book is not found"                             | ✓      |
| Which of your BankAccount methods have a pointer receiver?                     | Deposit, Withdraw, GetBalance, ListTransactions | ✓      |
| How does your Shapes loop print the type name (Rectangle, Circle…)?            | by using "%T"                                   | ✓      |
| Key type and value type of the map in Company.                                 | key type: uint64, value type: Employee          | ✓      |

### To revise before the Defence Quiz

- Nothing marked weak today.

### What I changed after the checkpoint

(Write it here after you fix things, then commit.)