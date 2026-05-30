package dto

// Requests
type UpdateBookRequest struct {
	Change int `json:"change"`
}

type BorrowRequest struct {
	StudentID string `json:"student_id"`
}

type CreateBookRequest struct {
	ID              string `json:"id"`
	Title           string `json:"title"`
	Author          string `json:"author"`
	ISBN            string `json:"isbn"`
	AvailableCopies int    `json:"available_copies"`
}

// Responses
type MessageResponse struct {
	Message string `json:"message"`
}

type BorrowResponse struct {
	Message string       `json:"message"`
	Loan    LoanResponse `json:"loan"`
}

type RenewResponse struct {
	Message string       `json:"message"`
	Loan    LoanResponse `json:"loan"`
}

type LoanResponse struct {
	ID        string `json:"id"`
	BookID    string `json:"book_id"`
	StudentID string `json:"student_id"`
	LoanDate  string `json:"loan_date"`
	DueDate   string `json:"due_date"`
}

type OverdueCheckResponse struct {
	LoanID    string `json:"loan_id"`
	DueDate   string `json:"due_date"`
	IsOverdue bool   `json:"is_overdue"`
}

type ErrorResponse struct {
	Error string `json:"error"`
}
