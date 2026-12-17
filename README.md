# Assignment 1 — Go Basics

Sapan Miras

From the extracted assignment1 directory, use Go 1.21 or later. The module path github.com/sapanmiras/assignment1 identifies the local packages. No GitHub account or external libraries are needed.

    go run .

Enter a menu number and press Return. Use 0 in Library or Bank to go back and 0 in the main menu to exit. Books and transactions stay in memory until exit. Shapes and Company print examples and return automatically.

## Sample sessions

Each arrow below means "press Return, then enter the next value". Repeated menu lines are omitted.

### 1. Library

Choose 1 → 1 → B1 → Go Basics → A Lee → 4 → 2 → B1 → 4 → 3 → B1 → 0.

    Book added.
    B1 | Go Basics | A Lee
    Book borrowed.
    No available books.
    Book returned.

### 2. Shapes

Choose 2.

    Rectangle  area: 12.00  perimeter: 14.00
    Circle     area: 3.14  perimeter: 6.28
    Square     area: 4.00  perimeter: 8.00
    Triangle   area: 6.00  perimeter: 12.00

### 3. Company

Choose 3. The order of employees can vary because Go iterates over a map.

    1 | Amina | Full-time | Monthly salary: 350000.00
    2 | Arman | Part-time | 2500.00 per hour x 60.00 hours = 150000.00

### 4. Bank

Starting with zero balance, choose 4 → 1 → 100 → 2 → 101 → 2 → 40 → 3 → 4 → 0.

    Deposit successful.
    Error: insufficient funds
    Withdrawal successful.
    Balance: 60.00
    1. Deposit 100.00 | Balance: 100.00
    2. Withdrawal 40.00 | Balance: 60.00

## Checks

    go vet ./...
    git log --oneline
