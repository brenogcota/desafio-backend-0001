package main

import (
	"net/http"
	"slices"
	"time"

	"github.com/gin-gonic/gin"
)

type Book struct {
	ID              string `json:"id"`
	Title           string `json:"title"`
	Author          string `json:"author"`
	ISBN            string `json:"isbn"`
	AVAILABLE_BOOKS int    `json:"available_books"`
}

type Student struct {
	ID                 string `json:"id"`
	Name               string `json:"name"`
	RegistrationNumber string `json:"registration_number"`
}

type Loan struct {
	ID        string `json:"id"`
	BookID    string `json:"book_id"`
	StudentID string `json:"student_id"`
	LoanDate  string `json:"loan_date"`
	DueDate   string `json:"due_date"`
}

type UpdateBookRequest struct {
	Change int `json:"change"`
}

type BorrowRequest struct {
	StudentID string `json:"student_id"`
}

var books []Book = []Book{
	{ID: "1", Title: "The Great Gatsby", Author: "F. Scott Fitzgerald", ISBN: "978-0743273565", AVAILABLE_BOOKS: 5},
	{ID: "2", Title: "To Kill a Mockingbird", Author: "Harper Lee", ISBN: "978-0061120084", AVAILABLE_BOOKS: 3},
	{ID: "3", Title: "1984", Author: "George Orwell", ISBN: "978-0451524935", AVAILABLE_BOOKS: 4},
	{ID: "4", Title: "Pride and Prejudice", Author: "Jane Austen", ISBN: "978-1503290563", AVAILABLE_BOOKS: 2},
	{ID: "5", Title: "The Catcher in the Rye", Author: "J.D. Salinger", ISBN: "978-0316769488", AVAILABLE_BOOKS: 6},
}

var students []Student = []Student{
	{ID: "1", Name: "Alice Johnson", RegistrationNumber: "REG12345"},
	{ID: "2", Name: "Bob Smith", RegistrationNumber: "REG67890"},
	{ID: "3", Name: "Charlie Brown", RegistrationNumber: "REG54321"},
}

var loans []Loan

func getBooks(c *gin.Context) {
	c.JSON(http.StatusOK, books)
}

func updateAvailableBooks(c *gin.Context) {
	bookID := c.Param("id")

	var updateRequest UpdateBookRequest
	if err := c.BindJSON(&updateRequest); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	for i, book := range books {
		if book.ID == bookID {
			books[i].AVAILABLE_BOOKS += updateRequest.Change
			c.JSON(http.StatusOK, books[i])
			return
		}
	}

	c.JSON(http.StatusNotFound, gin.H{"error": "book not found"})
}

func addBook(c *gin.Context) {
	var newBook Book
	if err := c.BindJSON(&newBook); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	books = append(books, newBook)
	c.JSON(http.StatusCreated, newBook)
}

func borrowBook(c *gin.Context) {
	bookID := c.Param("id")

	var body BorrowRequest
	if err := c.BindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var loan Loan
	loan.ID = "loan_" + body.StudentID + "_" + bookID + "_" + time.Now().Format("20060102150405")
	loan.BookID = bookID
	loan.StudentID = body.StudentID
	loan.LoanDate = time.Now().Format("2006-01-02")
	loan.DueDate = time.Now().AddDate(0, 0, 20).Format("2006-01-02")

	for i, book := range books {
		if book.ID == bookID {
			if books[i].AVAILABLE_BOOKS > 0 {
				books[i].AVAILABLE_BOOKS -= 1

				loans = append(loans, loan)
				c.JSON(http.StatusOK, gin.H{
					"message": "book borrowed successfully",
					"loan":    loan,
				})
				return
			} else {
				c.JSON(http.StatusBadRequest, gin.H{"error": "no available copies to borrow"})
				return
			}
		}
	}

	c.JSON(http.StatusNotFound, gin.H{"error": "book not found"})
}

func returnBook(c *gin.Context) {
	loanID := c.Param("id")

	for i, loan := range loans {
		if loan.ID == loanID {
			for j, book := range books {
				if book.ID == loan.BookID {
					books[j].AVAILABLE_BOOKS += 1
					break
				}
			}

			loans = slices.Delete(loans, i, i+1)
			c.JSON(http.StatusOK, gin.H{"message": "book returned successfully"})
			return
		}
	}

	c.JSON(http.StatusNotFound, gin.H{"error": "loan not found"})
}

func renewLoan(c *gin.Context) {
	loanID := c.Param("id")

	for i, loan := range loans {
		if loan.ID == loanID {
			loans[i].DueDate = time.Now().AddDate(0, 0, 20).Format("2006-01-02")
			c.JSON(http.StatusOK, gin.H{
				"message": "loan renewed successfully",
				"loan":    loans[i],
			})
			return
		}
	}

	c.JSON(http.StatusNotFound, gin.H{"error": "loan not found"})
}

func checkOverdue(c *gin.Context) {
	loanID := c.Param("id")

	for _, loan := range loans {
		if loan.ID == loanID {
			dueDate, err := time.Parse("2006-01-02", loan.DueDate)
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": "invalid due date format"})
				return
			}

			isOverdue := time.Now().After(dueDate)
			c.JSON(http.StatusOK, gin.H{
				"loan_id":    loan.ID,
				"due_date":   loan.DueDate,
				"is_overdue": isOverdue,
			})
			return
		}
	}

	c.JSON(http.StatusNotFound, gin.H{"error": "loan not found"})
}

func listOverdueLoans(c *gin.Context) {
	var overdueLoans []Loan

	for _, loan := range loans {
		dueDate, err := time.Parse("2006-01-02", loan.DueDate)
		if err != nil {
			continue
		}

		if time.Now().After(dueDate) {
			overdueLoans = append(overdueLoans, loan)
		}
	}

	c.JSON(http.StatusOK, overdueLoans)
}

func getLoans(c *gin.Context) {
	c.JSON(http.StatusOK, loans)
}

func main() {
	r := gin.Default()

	// books routes
	r.GET("/books", getBooks)
	r.POST("/books", addBook)
	r.PATCH("/books/:id", updateAvailableBooks)

	// loans routes
	r.POST("/books/:id/loans", borrowBook)
	r.GET("/loans", getLoans)
	r.GET("/loans/overdue", listOverdueLoans)
	r.POST("/loans/:id/return", returnBook)
	r.POST("/loans/:id/renew", renewLoan)
	r.GET("/loans/:id/overdue", checkOverdue)

	r.Run() // Default listens on :8080
}
