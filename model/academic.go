package model

import "time"

type AttendanceStatus string

const (
	StatusPresent AttendanceStatus = "PRESENT"
	StatusAbsent  AttendanceStatus = "ABSENT"
	StatusLate    AttendanceStatus = "LATE"
	StatusExcused AttendanceStatus = "EXCUSED"
)

type AttendanceRecordInput struct {
	StudentID string           `json:"student_id" binding:"required"`
	Status    AttendanceStatus `json:"status" binding:"required"`
	Comment   string           `json:"comment"`
}

type SubmitAttendanceRequest struct {
	CourseID string                  `json:"course_id" binding:"required"`
	Records  []AttendanceRecordInput `json:"records" binding:"required"`
}

type SaveTextbookRequest struct {
	CourseID        string     `json:"course_id" binding:"required"`
	Title           string     `json:"title" binding:"required"`
	Content         string     `json:"content" binding:"required"`
	HomeworkContent string     `json:"homework_content"`
	HomeworkDueDate *time.Time `json:"homework_due_date"`
	AttachmentURLs  []string   `json:"attachment_urls"`
}
