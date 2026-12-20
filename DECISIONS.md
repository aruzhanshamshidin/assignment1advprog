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

I could not come to the week 2 practice, so this was a self-check. I ran the five checks: `go run .` starts and `go vet ./...` prints nothing; adding B1 twice gives "book with ID B1 already exists" and borrowing B7 gives "book B7 not found"; the 3-4-5 triangle prints area 6.00 and perimeter 12.00; deposit 0 and withdraw 500 with balance 100 are both refused, and the history shows only the successful operations. For check 5, the clearest name is `AddBook` (it says exactly what it does) and the least clear name was `sc` (the scanner variable in `library/menu.go` and `bank/menu.go`). After the self-check I renamed `sc` to `scanner` in both files and committed it.
