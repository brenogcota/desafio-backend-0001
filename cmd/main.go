package main

import (
	"library-system/internal/handlers"

	"github.com/gin-gonic/gin"
)

func main() {
	r := gin.Default()

	// books routes
	r.GET("/books", handlers.GetBooks)
	r.POST("/books", handlers.AddBook)
	r.PATCH("/books/:id", handlers.UpdateAvailableBooks)

	// loans routes
	r.POST("/books/:id/loans", handlers.BorrowBook)
	r.GET("/loans", handlers.GetLoans)
	r.GET("/loans/overdue", handlers.ListOverdueLoans)
	r.POST("/loans/:id/return", handlers.ReturnBook)
	r.POST("/loans/:id/renew", handlers.RenewLoan)
	r.GET("/loans/:id/overdue", handlers.CheckOverdue)

	r.Run() // Default listens on :8080
}
