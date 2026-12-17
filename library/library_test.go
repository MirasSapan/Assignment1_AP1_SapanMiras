package library

import "testing"

func TestBookCycle(t *testing.T) {
	l := NewLibrary()
	book := Book{ID: "B1", Title: "Go Basics", Author: "A Lee"}
	if err := l.AddBook(book); err != nil {
		t.Fatal(err)
	}
	if l.AddBook(Book{ID: "B1"}) == nil {
		t.Fatal("duplicate accepted")
	}
	if l.BorrowBook("B7") == nil || l.ReturnBook("B7") == nil {
		t.Fatal("unknown ID accepted")
	}
	if l.ReturnBook("B1") == nil {
		t.Fatal("returned an available book")
	}
	if l.BorrowBook("B1") != nil || l.BorrowBook("B1") == nil || len(l.ListAvailableBooks()) != 0 {
		t.Fatal("incorrect loan state")
	}
	if err := l.ReturnBook("B1"); err != nil {
		t.Fatal(err)
	}
	books := l.ListAvailableBooks()
	if len(books) != 1 || books[0] != book {
		t.Fatalf("got %v", books)
	}
}
