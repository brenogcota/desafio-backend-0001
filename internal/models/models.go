package models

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
