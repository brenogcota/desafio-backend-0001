package handlers

import (
	"net/http"
	"slices"
	"time"

	"library-system/internal/dto"
	"library-system/internal/models"
	"library-system/internal/store"

	"github.com/gin-gonic/gin"
)

func GetBooks(c *gin.Context) {
	c.JSON(http.StatusOK, store.Books)
}

func UpdateAvailableBooks(c *gin.Context) {
	bookID := c.Param("id")

	var updateRequest dto.UpdateBookRequest
	if err := c.BindJSON(&updateRequest); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	for i, book := range store.Books {
		if book.ID == bookID {
			store.Books[i].AVAILABLE_BOOKS += updateRequest.Change
			c.JSON(http.StatusOK, store.Books[i])
			return
		}
	}

	c.JSON(http.StatusNotFound, gin.H{"error": "book not found"})
}

func AddBook(c *gin.Context) {
	var newBook models.Book
	if err := c.BindJSON(&newBook); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	store.Books = append(store.Books, newBook)
	c.JSON(http.StatusCreated, newBook)
}

func BorrowBook(c *gin.Context) {
	bookID := c.Param("id")

	var body dto.BorrowRequest
	if err := c.BindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var loan models.Loan
	loan.ID = "loan_" + body.StudentID + "_" + bookID + "_" + time.Now().Format("20060102150405")
	loan.BookID = bookID
	loan.StudentID = body.StudentID
	loan.LoanDate = time.Now().Format("2006-01-02")
	loan.DueDate = time.Now().AddDate(0, 0, 20).Format("2006-01-02")

	for i, book := range store.Books {
		if book.ID == bookID {
			if store.Books[i].AVAILABLE_BOOKS > 0 {
				store.Books[i].AVAILABLE_BOOKS -= 1

				store.Loans = append(store.Loans, loan)
				c.JSON(http.StatusOK, dto.BorrowResponse{
					Message: "book borrowed successfully",
					Loan:    toLoanResponse(loan),
				})
				return
			} else {
				c.JSON(http.StatusBadRequest, dto.ErrorResponse{Error: "no available copies to borrow"})
				return
			}
		}
	}

	c.JSON(http.StatusNotFound, dto.ErrorResponse{Error: "book not found"})
}

func ReturnBook(c *gin.Context) {
	loanID := c.Param("id")

	for i, loan := range store.Loans {
		if loan.ID == loanID {
			for j, book := range store.Books {
				if book.ID == loan.BookID {
					store.Books[j].AVAILABLE_BOOKS += 1
					break
				}
			}

			store.Loans = slices.Delete(store.Loans, i, i+1)
			c.JSON(http.StatusOK, dto.MessageResponse{Message: "book returned successfully"})
			return
		}
	}

	c.JSON(http.StatusNotFound, dto.ErrorResponse{Error: "loan not found"})
}

func RenewLoan(c *gin.Context) {
	loanID := c.Param("id")

	for i, loan := range store.Loans {
		if loan.ID == loanID {
			store.Loans[i].DueDate = time.Now().AddDate(0, 0, 20).Format("2006-01-02")
			c.JSON(http.StatusOK, dto.RenewResponse{
				Message: "loan renewed successfully",
				Loan:    toLoanResponse(store.Loans[i]),
			})
			return
		}
	}

	c.JSON(http.StatusNotFound, dto.ErrorResponse{Error: "loan not found"})
}

func CheckOverdue(c *gin.Context) {
	loanID := c.Param("id")

	for _, loan := range store.Loans {
		if loan.ID == loanID {
			dueDate, err := time.Parse("2006-01-02", loan.DueDate)
			if err != nil {
				c.JSON(http.StatusInternalServerError, dto.ErrorResponse{Error: "invalid due date format"})
				return
			}

			isOverdue := time.Now().After(dueDate)
			c.JSON(http.StatusOK, dto.OverdueCheckResponse{
				LoanID:    loan.ID,
				DueDate:   loan.DueDate,
				IsOverdue: isOverdue,
			})
			return
		}
	}

	c.JSON(http.StatusNotFound, dto.ErrorResponse{Error: "loan not found"})
}

func ListOverdueLoans(c *gin.Context) {
	var overdueLoans []dto.LoanResponse

	for _, loan := range store.Loans {
		dueDate, err := time.Parse("2006-01-02", loan.DueDate)
		if err != nil {
			continue
		}

		if time.Now().After(dueDate) {
			overdueLoans = append(overdueLoans, toLoanResponse(loan))
		}
	}

	c.JSON(http.StatusOK, overdueLoans)
}

func GetLoans(c *gin.Context) {
	var loanResponses []dto.LoanResponse
	for _, loan := range store.Loans {
		loanResponses = append(loanResponses, toLoanResponse(loan))
	}
	c.JSON(http.StatusOK, loanResponses)
}

func toLoanResponse(loan models.Loan) dto.LoanResponse {
	return dto.LoanResponse{
		ID:        loan.ID,
		BookID:    loan.BookID,
		StudentID: loan.StudentID,
		LoanDate:  loan.LoanDate,
		DueDate:   loan.DueDate,
	}
}
