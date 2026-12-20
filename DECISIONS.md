# DECISIONS

## 1. Map in Library, slice in BankAccount

In `library/library.go` the `Library` struct keeps books in `map[string]Book`, where the key is the book ID. With a map I can find a book by its ID directly: lookup in a hash table is O(1) on average, while in a slice I would have to loop over all books every time, which is O(n). It also makes the duplicate check in `AddBook` one line. In `bank/bank.go` transactions go one after another, so a slice fits: `append` adds each new operation to the end and the history keeps its order. If I swapped them, `BorrowBook` and `ReturnBook` would need a loop to find a book, and the transaction history in a map would come out in a random order every time, because Go does not keep any order when iterating over a map.

## 2. Pointer receiver

`Deposit` in `bank/bank.go` must have a pointer receiver: `func (a *BankAccount) Deposit(amount float64) error`. With a value receiver `(a BankAccount)`, Go passes a copy of the account into the method. The method adds the amount to the balance of the copy and appends the transaction to the copy's slice, and then the copy is thrown away. So after a deposit the balance stays the same as before (0 for a new account) and the history stays empty. I expect this result; to check it, I would remove the `*`, run `go run .`, make a deposit of 100 in the Bank menu and look at the balance.

## 3. ListEmployees and the Employee interface

In `company/company.go` the `Company` map has the type `map[uint64]Employee`, where `Employee` is an interface with one method, `GetDetails()`. `FullTimeEmployee` and `PartTimeEmployee` both implement it, so there is one idea with two implementations for two different types. This is polymorphism. An interface value stores both the concrete type and the value, so when `ListEmployees` calls `GetDetails()`, Go calls the method of the type that is actually stored inside (dynamic dispatch). That is why `ListEmployees` does not need an `if` or a type switch.

## 4. Change request: list books in the order they were added

A map does not keep the order of insertion, so I would add a slice next to it. In the `Library` struct I would add a field `order []string` that stores book IDs. In `AddBook`, after a book is added successfully, I would append its ID to `order`. In `ListAvailableBooks` I would loop over `order` instead of the map, take each book from `l.books[id]` and add it to the result if it is not borrowed. I would keep the map, because `BorrowBook`, `ReturnBook` and the duplicate check in `AddBook` still need the O(1) lookup by ID.

## 5. Checkpoint

I did a self-check. I ran all five checks from the assignment: `go run .` starts and the top menu works, `go vet ./...` reports nothing; adding book B1 twice gives an error and borrowing B7, which does not exist, gives an error; the 3-4-5 triangle prints area 6.00 and perimeter 12.00; in the Bank a deposit of 0 and a withdrawal above the balance are refused and the history shows only successful operations. All checks passed, so I did not change anything after them. The clearest name in my code is `ListAvailableBooks`, because the name says exactly what it returns. The least clear name is `b`, because it is just one letter and from the name alone you can't tell what is stored in it.
