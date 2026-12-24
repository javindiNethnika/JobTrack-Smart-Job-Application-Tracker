package models

import "time"

type JobStatus string

const (
	StatusApplied     JobStatus = "Applied"
	StatusShortlisted JobStatus = "Shortlisted"
	StatusInterview   JobStatus = "Interview"
	StatusRejected    JobStatus = "Rejected"
	StatusOffered     JobStatus = "Offered"
)

type InterviewType string

const (
	InterviewPhone     InterviewType = "phone"
	InterviewTechnical InterviewType = "technical"
	InterviewHR        InterviewType = "HR"
	InterviewOnsite    InterviewType = "onsite"
)

type ReminderType string

const (
	ReminderInterview ReminderType = "interview"
	ReminderFollowUp  ReminderType = "follow-up"
)

type User struct {
	ID           uint   `gorm:"primaryKey"`
	Name         string `gorm:"size:120;not null"`
	Email        string `gorm:"size:254;not null;uniqueIndex"`
	PasswordHash string `gorm:"not null"`
	CreatedAt    time.Time
	UpdatedAt    time.Time
	Jobs         []Job
	CVs          []CV
	Reminders    []Reminder
}

type Job struct {
	ID         uint   `gorm:"primaryKey"`
	UserID     uint   `gorm:"not null;index"`
	Company    string `gorm:"size:200;not null"`
	Title      string `gorm:"size:200;not null"`
	Location   string `gorm:"size:200"`
	JobURL     string `gorm:"size:2048"`
	SalaryMin  *int64
	SalaryMax  *int64
	Notes      string    `gorm:"type:text"`
	AppliedAt  time.Time `gorm:"not null"`
	Status     JobStatus `gorm:"size:32;not null;default:Applied"`
	CVID       *uint
	CreatedAt  time.Time
	UpdatedAt  time.Time
	User       User
	CV         *CV
	Interviews []Interview
	History    []StatusHistory
}

type StatusHistory struct {
	ID        uint `gorm:"primaryKey"`
	JobID     uint `gorm:"not null;index"`
	OldStatus *JobStatus
	NewStatus JobStatus `gorm:"size:32;not null"`
	ChangedAt time.Time `gorm:"not null;index"`
	Job       Job
}

type Interview struct {
	ID          uint          `gorm:"primaryKey"`
	JobID       uint          `gorm:"not null;index"`
	ScheduledAt time.Time     `gorm:"not null;index"`
	Type        InterviewType `gorm:"size:32;not null"`
	Location    string        `gorm:"size:500"`
	MeetingLink string        `gorm:"size:2048"`
	Notes       string        `gorm:"type:text"`
	CreatedAt   time.Time
	UpdatedAt   time.Time
	Job         Job
}

type Reminder struct {
	ID        uint         `gorm:"primaryKey"`
	UserID    uint         `gorm:"not null;index"`
	JobID     uint         `gorm:"not null;index;uniqueIndex:idx_reminders_job_type_due"`
	Type      ReminderType `gorm:"size:32;not null;uniqueIndex:idx_reminders_job_type_due"`
	DueAt     time.Time    `gorm:"not null;uniqueIndex:idx_reminders_job_type_due"`
	Message   string       `gorm:"size:500;not null"`
	IsRead    bool         `gorm:"not null;default:false"`
	CreatedAt time.Time
	UpdatedAt time.Time
	User      User
	Job       Job
}

type CV struct {
	ID         uint      `gorm:"primaryKey"`
	UserID     uint      `gorm:"not null;index"`
	Name       string    `gorm:"size:255;not null"`
	FilePath   string    `gorm:"size:1024;not null;uniqueIndex"`
	UploadedAt time.Time `gorm:"not null"`
	CreatedAt  time.Time
	UpdatedAt  time.Time
	User       User
	Jobs       []Job
}
