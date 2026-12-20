# Assignment 1 - Go Basics

A small Go module with four packages: `library`, `shapes`, `company` and `bank`.
`main.go` shows a top-level menu where you choose which exercise to run.

## How to run

1. Install Go (check with `go version`).
2. Open a terminal in the `assignment1` folder.
3. Run:

``` 
go run .
```

Check the code with:

```
gofmt -l .
go vet ./...
```

(`gofmt -l .` prints nothing when all files are formatted.)

## Project structure

```
assignment1/
├── go.mod
├── main.go          top-level menu
├── library/         Book, Library, menu
├── shapes/          Shape interface, Rectangle, Circle, Square, Triangle
├── company/         Employee interface, FullTimeEmployee, PartTimeEmployee, Company
├── bank/            BankAccount, Transaction, menu
├── README.md
├── DECISIONS.md
└── AI_USAGE.md
```

## Sample sessions

Text after `>` or after a prompt like `ID:` is typed by the user.

### Exercise 1 - Library

```
=== Main menu ===
1 Library, 2 Shapes, 3 Company, 4 Bank, 0 Exit
> 1

=== Library ===
1. Add book 2. Borrow 3. Return 4. List available 0. Back
> 1
ID: B1
Title: The Go Programming Language
Author: Donovan
Book added.
> 1
ID: B1
Title: Copy
Author: Someone
Error: book with ID B1 already exists
> 2
ID: B7
Error: book B7 not found
> 2
ID: B1
Book borrowed.
> 4
No available books.
> 3
ID: B1
Book returned.
> 4
B1 | The Go Programming Language | Donovan
> 0
```

### Exercise 2 - Shapes

```
> 2
Rectangle area: 12.00 perimeter: 14.00
Circle area: 3.14 perimeter: 6.28
Square area: 4.00 perimeter: 8.00
Triangle area: 6.00 perimeter: 12.00
```

### Exercise 3 - Company

```
> 3
Error: employee with ID 1 already exists
Full-time | ID: 1 | Name: Aigerim | Monthly salary: 500000.00
Part-time | ID: 2 | Name: Dana | Rate: 2500.00 | Hours: 60.0 | Pay: 150000.00
```

### Exercise 4 - Bank

```
> 4

=== Bank (KZ001, Student) ===
1. Deposit 2. Withdraw 3. Balance 4. History 0. Back
> 1
Amount: 0
Error: deposit amount must be greater than 0
> 1
Amount: 100
Done.
> 2
Amount: 500
Error: not enough money: balance is 100.00
> 2
Amount: 30
Done.
> 3
Balance: 70.00
> 4
1. deposit 100.00
2. withdraw 30.00
> 0
```
