# Assignment 1 – Go Basics

## How to run

```
cd assignment1
go run .
go vet ./...
```

Top menu: `1` Library, `2` Shapes, `3` Company, `4` Bank, `0` Exit.

## Structure

| Folder     | Package | What it does |
|------------|---------|--------------|
| `main.go`  | main    | top-level menu |
| `library/` | library | `Book`, `Library` (map by ID), add / borrow / return / list, menu |
| `shapes/`  | shapes  | `Shape` interface, Rectangle, Circle, Square, Triangle (Heron's formula) |
| `company/` | company | `Employee` interface, full-time / part-time employees, `Company` (map by ID) |
| `bank/`    | bank    | `BankAccount`, deposit / withdraw, transaction slice, menu |

## Sample sessions

### 1. Library

```
Library:
1. Add book  2. Borrow  3. Return  4. List available  0. Back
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
```

### 2. Shapes

```
=== Shapes ===
Rectangle  area: 12.00  perimeter: 14.00
Circle     area: 3.14  perimeter: 6.28
Square     area: 4.00  perimeter: 8.00
Triangle   area: 6.00  perimeter: 12.00
```

### 3. Company

```
=== Company ===
Error: employee with ID 2 already exists
[1] Aliya, full-time, salary 450000.00/month
[2] Daniyar, part-time, 3000.00/h x 40.0 h = 120000.00
[3] Madina, full-time, salary 520000.00/month
```

### 4. Bank

```
=== Bank: Amir (KZ001) ===
1. Deposit  2. Withdraw  3. Balance  4. Transaction history  0. Back
> 1
Amount: 0
Error: deposit amount must be greater than 0
> 1
Amount: 100
Deposited 100.00
> 2
Amount: 500
Error: insufficient funds
> 2
Amount: 30
Withdrew 30.00
> 4
1. deposit      100.00  balance: 100.00
2. withdraw      30.00  balance: 70.00
```
