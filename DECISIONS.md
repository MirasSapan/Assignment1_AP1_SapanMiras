# Design decisions

AI-assisted draft for review by Sapan Miras.

## 1. Books and transactions

In library/library.go, Library.books uses a string ID as the key, so AddBook can detect a duplicate with one lookup. A slice would require scanning the books for the same ID. In bank/bank.go, Deposit and Withdraw append each successful transaction to a slice, keeping repeated payments in order. A map keyed by amount could overwrite repeated payments, and iterating over a Go map would not guarantee chronological order.

## 2. Updating an account

Deposit in bank/bank.go uses a *BankAccount receiver because the caller needs to see the new Balance and the updated Transactions slice. A value receiver would update the balance and slice header on a copy. In a separate copy of the package, Codex changed only Deposit to a value receiver and ran TestHistory from bank/bank_test.go. The test reported “after deposit: got 0.00, want 100.00”. The same test passed with the pointer receiver.

## 3. Employee details

In company/company.go, both FullTimeEmployee and PartTimeEmployee implement GetDetails() string. That lets Company.employees hold both types as Employee values in one map. ListEmployees sorts the IDs and calls GetDetails on the interface value at each ID. Go selects the method for the stored concrete type, so Amina's line shows a monthly salary and Arman's shows hours and hourly pay.

## 4. Proposed change for insertion order

In library/library.go, I would add a bookOrder []string field to Library and keep the books map for ID lookups. AddBook would append the ID only after accepting a new book. ListAvailableBooks would walk bookOrder, fetch each book from the map and skip borrowed books. BorrowBook and ReturnBook would leave bookOrder unchanged so a returned book would regain its original position.

## 5. Checkpoint

A classmate review is still pending. During an automated check, Codex confirmed that go run . opened the menu, go vet ./... produced no diagnostics, and Library rejected a duplicate B1 and a loan for missing B7. The 3–4–5 triangle printed area 6.00 and perimeter 12.00, and neither a zero deposit nor an overdraft appeared in the bank history. In the naming review, ListAvailableBooks was clear because it names the filter, while t in bankMenu gave no clue about the value it held. Codex renamed t to transaction in main.go and reran the checks.
