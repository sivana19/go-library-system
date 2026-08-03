package main

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
)

// ---------------------------------------------------------
// STRUCTS
// A struct is just a custom data type that groups related
// fields together — like a "shape" for your data.
// ---------------------------------------------------------

type Book struct {
	ID     int
	Title  string
	Author string
	Status string // "Available" or "Borrowed"
}

type Member struct {
	ID            int
	Name          string
	BorrowedBooks []Book // a slice = Go's version of a resizable list
}

// ---------------------------------------------------------
// INTERFACE
// An interface says "any type that has THESE methods counts
// as a LibraryManager." It doesn't contain code itself —
// it's a contract that a concrete type (below) must fulfill.
// ---------------------------------------------------------

type LibraryManager interface {
	AddBook(book Book)
	RemoveBook(bookID int)
	BorrowBook(bookID int, memberID int) error
	ReturnBook(bookID int, memberID int) error
	ListAvailableBooks() []Book
	ListBorrowedBooks(memberID int) []Book
}

// ---------------------------------------------------------
// IMPLEMENTATION
// Library is the concrete type that actually implements
// the LibraryManager interface. It stores books and members
// in maps (key -> value lookups, keyed by ID here).
// ---------------------------------------------------------

type Library struct {
	Books   map[int]Book
	Members map[int]Member
}

// NewLibrary is a "constructor" — a normal function that
// builds and returns a ready-to-use *Library.
func NewLibrary() *Library {
	return &Library{
		Books:   make(map[int]Book),
		Members: make(map[int]Member),
	}
}

func (l *Library) AddBook(book Book) {
	book.Status = "Available"
	l.Books[book.ID] = book
}

func (l *Library) RemoveBook(bookID int) {
	delete(l.Books, bookID)
}

func (l *Library) BorrowBook(bookID int, memberID int) error {
	book, ok := l.Books[bookID]
	if !ok {
		return errors.New("book not found")
	}
	if book.Status == "Borrowed" {
		return errors.New("book is already borrowed")
	}
	member, ok := l.Members[memberID]
	if !ok {
		return errors.New("member not found")
	}

	book.Status = "Borrowed"
	l.Books[bookID] = book

	member.BorrowedBooks = append(member.BorrowedBooks, book)
	l.Members[memberID] = member

	return nil
}

func (l *Library) ReturnBook(bookID int, memberID int) error {
	member, ok := l.Members[memberID]
	if !ok {
		return errors.New("member not found")
	}

	index := -1
	for i, b := range member.BorrowedBooks {
		if b.ID == bookID {
			index = i
			break
		}
	}
	if index == -1 {
		return errors.New("this member did not borrow this book")
	}

	// remove the book from the member's slice
	member.BorrowedBooks = append(member.BorrowedBooks[:index], member.BorrowedBooks[index+1:]...)
	l.Members[memberID] = member

	book, ok := l.Books[bookID]
	if !ok {
		return errors.New("book not found in library")
	}
	book.Status = "Available"
	l.Books[bookID] = book

	return nil
}

func (l *Library) ListAvailableBooks() []Book {
	var available []Book
	for _, book := range l.Books {
		if book.Status == "Available" {
			available = append(available, book)
		}
	}
	return available
}

func (l *Library) ListBorrowedBooks(memberID int) []Book {
	member, ok := l.Members[memberID]
	if !ok {
		return []Book{}
	}
	return member.BorrowedBooks
}

// Extra helper, not in the spec, but needed so we can
// actually register members before they borrow books.
func (l *Library) AddMember(member Member) {
	l.Members[member.ID] = member
}

// ---------------------------------------------------------
// CONSOLE MENU (main function)
// This is the entry point — where the program starts.
// It loops, asks the user what to do, and calls the right
// Library method based on their choice.
// ---------------------------------------------------------

func main() {
	var manager LibraryManager = NewLibrary() // using the interface type on purpose
	library := manager.(*Library)             // type assertion, so we can call AddMember too

	reader := bufio.NewReader(os.Stdin)

	for {
		fmt.Println("\n===== Library Management System =====")
		fmt.Println("1. Add Book")
		fmt.Println("2. Remove Book")
		fmt.Println("3. Add Member")
		fmt.Println("4. Borrow Book")
		fmt.Println("5. Return Book")
		fmt.Println("6. List Available Books")
		fmt.Println("7. List Borrowed Books (by member)")
		fmt.Println("8. Exit")
		fmt.Print("Choose an option: ")

		choice := readLine(reader)

		switch choice {
		case "1":
			id := readInt(reader, "Book ID: ")
			title := readString(reader, "Title: ")
			author := readString(reader, "Author: ")
			manager.AddBook(Book{ID: id, Title: title, Author: author})
			fmt.Println("Book added.")

		case "2":
			id := readInt(reader, "Book ID to remove: ")
			manager.RemoveBook(id)
			fmt.Println("Book removed.")

		case "3":
			id := readInt(reader, "Member ID: ")
			name := readString(reader, "Name: ")
			library.AddMember(Member{ID: id, Name: name})
			fmt.Println("Member added.")

		case "4":
			bookID := readInt(reader, "Book ID: ")
			memberID := readInt(reader, "Member ID: ")
			if err := manager.BorrowBook(bookID, memberID); err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Book borrowed successfully.")
			}

		case "5":
			bookID := readInt(reader, "Book ID: ")
			memberID := readInt(reader, "Member ID: ")
			if err := manager.ReturnBook(bookID, memberID); err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Book returned successfully.")
			}

		case "6":
			books := manager.ListAvailableBooks()
			if len(books) == 0 {
				fmt.Println("No available books.")
			}
			for _, b := range books {
				fmt.Printf("ID: %d | %s by %s\n", b.ID, b.Title, b.Author)
			}

		case "7":
			memberID := readInt(reader, "Member ID: ")
			books := manager.ListBorrowedBooks(memberID)
			if len(books) == 0 {
				fmt.Println("No borrowed books for this member.")
			}
			for _, b := range books {
				fmt.Printf("ID: %d | %s by %s\n", b.ID, b.Title, b.Author)
			}

		case "8":
			fmt.Println("Goodbye!")
			return

		default:
			fmt.Println("Invalid option, try again.")
		}
	}
}

// ---------------------------------------------------------
// Small input helpers, kept separate so main() stays readable
// ---------------------------------------------------------

func readLine(reader *bufio.Reader) string {
	text, _ := reader.ReadString('\n')
	return strings.TrimSpace(text)
}

func readString(reader *bufio.Reader, prompt string) string {
	fmt.Print(prompt)
	return readLine(reader)
}

func readInt(reader *bufio.Reader, prompt string) int {
	for {
		fmt.Print(prompt)
		text := readLine(reader)
		n, err := strconv.Atoi(text)
		if err != nil {
			fmt.Println("Please enter a valid number.")
			continue
		}
		return n
	}
}