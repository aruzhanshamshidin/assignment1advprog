# Decisions

## 1. Why a map in Library and a slice in BankAccount?

In `library/library.go` the books are in `map[string]Book` because every operation starts from a book ID: `AddBook` checks `l.books[b.ID]` to find duplicates, and `BorrowBook` and `ReturnBook` find the book by ID directly. A transaction history in `bank/bank.go` is a `[]Transaction` because order matters: the newest transaction is appended at the end and the history menu prints them in that order. If I swapped them, the library would need a loop over all books for every borrow, and the bank history would have no natural key and would print in random order, because a Go map has no fixed order.

## 2. A method that must have a pointer receiver

`Deposit` in `bank/bank.go` must be `func (a *BankAccount)`. With a value receiver, Go gives the method a copy of the account, so `a.Balance += amount` and the `append` to `Transactions` change only the copy. I checked it by removing the `*`: the program printed "Done." after a deposit of 100, but the balance stayed 0.00 and the history was empty. After I put the `*` back, the balance became 100.00.

## 3. Two kinds of employees in one map

`Company` has `map[uint64]Employee`, where `Employee` is an interface with only `GetDetails() string`. `FullTimeEmployee` and `PartTimeEmployee` both have this method, so both fit in the map. `ListEmployees` in `company/company.go` just calls `GetDetails()` on every value. Go looks at the real type stored inside the interface at run time and calls that type's method, so the function never checks the type.

## 4. Change request: list available books in the order they were added

A Go map does not remember the order, and my code sorts by ID instead. I would add a field `order []string` to the `Library` struct. `AddBook` would append the new ID to `l.order` after it is stored in the map. `ListAvailableBooks` would loop over `l.order`, take each book from `l.books[id]` and skip the borrowed ones. The `sort.Slice` part would be removed because the slice already has the right order.

## 5. Checkpoint

## Checkpoint – week 2 practice, 20.12.2026

Aruzhan Shamshidin, se-2502. Reviewer: baga.

### Summary

- Ping-pong: answered 3 card(s) (✓ 3, ~ 0, ✗ 0), asked or judged 3.
- Sabotage: found the bug in 1:56, 2 hint(s) – Deposit loses its star.
- Change race: Employees in order – 3/3 tests in 5:32.
- Recall: 5 of 5 answers about my code exactly right.

### Official check (A1 handout)

| #   | Check                | Result | Note |
| --- | -------------------- | ------ | ---- |
| 1   | go run, menu, go vet | Passed | –    |
| 2   | Library errors       | Passed | –    |
| 3   | Shapes 3-4-5         | Passed | –    |
| 4   | Bank edge cases      | Passed | –    |

- The clearest name, and why: ReturnBook the book is back
- The least clear name, and why: printhistory why its needed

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

| Card                     | Req. | Topic                 | Result | My prediction                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                   | Did what A1 asks |
| ------------------------ | ---- | --------------------- | ------ | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ---------------- |
| A book that is not there | L4   | Errors and edge cases | ✓      | Borrow with ID X9 (never added): Expected output: Error: book not found Return with ID B1 (exists, not borrowed): Expected output: Error: book is not borrowed Actual output after running both: Borrow X9: Error: book not found — matched prediction. Return B1: Error: book is not borrowed — matched prediction.                                                                                                                                                                                                                            | –                |
| Who prints the error?    | L4   | Errors and edge cases | ✓      | –                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                               | –                |
| go vet                   | P2   | Packages and names    | ✓      | Before running anything, my prediction is that go vet ./... will print nothing (no warnings or errors) for the clean project, because all format verbs and package usages look correct. After adding fmt.Printf("%d\n", "x") to main and running go vet ./... again, I predict it will report a format mismatch error saying that Printf format %d expects an integer argument, not a string (something like fmt.Printf format %d has arg "x" of wrong type string). After removing that line, go vet ./... should go back to printing nothing. | yes              |

### Recall – my code from memory

| Question                                                                       | My answer                                                                                                                                               | Result |
| ------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------------------------------------------------------------------- | ------ |
| The exact name and type of the field where BankAccount keeps its transactions. | Transactions, type []Transaction (a slice of Transaction structs).                                                                                      | ✓      |
| The exact error message when you borrow a book that does not exist.            | book B7 not found (the typed ID goes in place of B7).                                                                                                   | ✓      |
| Which of your BankAccount methods have a pointer receiver?                     | Deposit, Withdraw and GetBalance, all declared as (a *BankAccount). Deposit and Withdraw need the pointer because they change Balance and Transactions. | ✓      |
| How does your Shapes loop print the type name (Rectangle, Circle…)?            | strings.TrimPrefix(fmt.Sprintf("%T", s), "shapes."). %T prints the type with its package (shapes.Rectangle), and TrimPrefix removes shapes.             | ✓      |
| Key type and value type of the map in Company.                                 | map[uint64]Employee: the key is uint64 and the value is the Employee interface                                                                          | ✓      |

### To revise before the Defence Quiz

- Nothing marked weak today.

After the checkpoint I made two changes. First, I renamed the unclear name `sc` to `scanner` in `bank/menu.go` and `library/menu.go` (18 places), so the name says what the variable is. Second, `gofmt -l .` showed that `shapes/shapes.go` was not formatted, so I ran `gofmt -w .` to fix it. After both changes `gofmt -l .` and `go vet ./...` print nothing, and `go run .` still works. I committed the changes.