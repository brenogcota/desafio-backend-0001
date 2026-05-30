package store

import "library-system/internal/models"

var Books = []models.Book{
	{ID: "1", Title: "The Great Gatsby", Author: "F. Scott Fitzgerald", ISBN: "978-0743273565", AVAILABLE_BOOKS: 5},
	{ID: "2", Title: "To Kill a Mockingbird", Author: "Harper Lee", ISBN: "978-0061120084", AVAILABLE_BOOKS: 3},
	{ID: "3", Title: "1984", Author: "George Orwell", ISBN: "978-0451524935", AVAILABLE_BOOKS: 4},
	{ID: "4", Title: "Pride and Prejudice", Author: "Jane Austen", ISBN: "978-1503290563", AVAILABLE_BOOKS: 2},
	{ID: "5", Title: "The Catcher in the Rye", Author: "J.D. Salinger", ISBN: "978-0316769488", AVAILABLE_BOOKS: 6},
}

var Students = []models.Student{
	{ID: "1", Name: "Alice Johnson", RegistrationNumber: "REG12345"},
	{ID: "2", Name: "Bob Smith", RegistrationNumber: "REG67890"},
	{ID: "3", Name: "Charlie Brown", RegistrationNumber: "REG54321"},
}

var Loans []models.Loan
