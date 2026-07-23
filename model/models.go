package model

import (
	"time"

	"gorm.io/gorm"
)

type Staff struct {
	ID        uint   `gorm:"primaryKey" json:"id"`
	FirstName string `gorm:"type:varchar(100);not null" json:"first_name"`
	LastName  string `gorm:"type:varchar(100);not null" json:"last_name"`
	Email     string `gorm:"type:varchar(150);unique;not null" json:"email"`
	Phone     string `gorm:"type:varchar(30)" json:"phone"`
	Role      string `gorm:"type:varchar(50);not null" json:"role"`
	// Clé étrangère vers le groupe de rôles / permissions
	GroupID   *uint          `json:"group_id"`
	Group     *RoleGroup     `gorm:"foreignKey:GroupID" json:"group,omitempty"` // Association GORM Belongs To
	IsActive  bool           `gorm:"default:true" json:"is_active"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

type Class struct {
	ID                 uint    `gorm:"primaryKey" json:"id"`
	Name               string  `gorm:"type:varchar(50);not null" json:"name"`
	BaseMonthlyFee     float64 `gorm:"type:decimal(12,2);not null" json:"base_monthly_fee"`
	BaseInscriptionFee float64 `gorm:"type:decimal(12,2);not null" json:"base_inscription_fee"`
	Teachers           []Staff `gorm:"many2many:class_teachers;" json:"teachers,omitempty"`
}

type Student struct {
	ID           uint      `gorm:"primaryKey" json:"id"`
	FirstName    string    `gorm:"type:varchar(100);not null" json:"first_name"`
	LastName     string    `gorm:"type:varchar(100);not null" json:"last_name"`
	DateOfBirth  time.Time `gorm:"type:date;not null" json:"date_of_birth"`
	PlaceOfBirth string
	ParentName   string `gorm:"type:varchar(150);not null" json:"parent_name"`
	ParentPhone  string `gorm:"type:varchar(30);not null" json:"parent_phone"`
	ParentEmail  string `gorm:"type:varchar(150)" json:"parent_email"`
	Address      string `gorm:"type:text" json:"address"`
	Gender       string `gorm:"type:varchar(10)" json:"gender"`
	AcademicYear string `gorm:"type:varchar(15)" json:"academic_year"`
	Operateur    string `gorm:"type:varchar(15)" json:"operateur"`
	Status       string `json:"status"`
}

type Inscription struct {
	ID                   uint      `gorm:"primaryKey" json:"id"`
	StudentID            uint      `gorm:"not null;uniqueIndex:idx_student_year" json:"student_id"`
	Student              Student   `gorm:"foreignKey:StudentID"`
	ClassID              uint      `gorm:"not null" json:"class_id"`
	Class                Class     `gorm:"foreignKey:ClassID"`
	AcademicYear         string    `gorm:"type:varchar(20);not null;uniqueIndex:idx_student_year" json:"academic_year"`
	InscriptionDate      time.Time `json:"inscription_date"`
	Status               string    `gorm:"type:varchar(20);default:'ACTIVE'" json:"status"`
	CustomInscriptionFee *float64  `gorm:"type:decimal(12,2)" json:"custom_inscription_fee,omitempty"`
	CustomMonthlyFee     *float64  `gorm:"type:decimal(12,2)" json:"custom_monthly_fee,omitempty"`
}

type CashAccount struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	Name        string    `gorm:"type:varchar(100);not null" json:"name"`
	AccountType string    `gorm:"type:varchar(30);not null" json:"account_type"` // CASH, BANK, MOBILE_MONEY
	Balance     float64   `gorm:"type:decimal(15,2);default:0.00" json:"balance"`
	IsDefault   bool      `gorm:"default:false" json:"is_default"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type StudentPayment struct {
	ID              uint        `gorm:"primaryKey" json:"id"`
	InscriptionID   uint        `json:"inscription_id"`
	Inscription     Inscription `gorm:"foreignKey:InscriptionID"`
	CashAccountID   uint        `json:"cash_account_id"`
	CashAccount     CashAccount `gorm:"foreignKey:CashAccountID"`
	PaymentType     string      `gorm:"type:varchar(30);not null" json:"payment_type"` // INSCRIPTION, MONTHLY_FEE
	MonthNumber     *int        `json:"month_number,omitempty"`
	AmountPaid      float64     `gorm:"type:decimal(12,2);not null" json:"amount_paid"`
	PaymentMethod   string      `gorm:"type:varchar(30);not null" json:"payment_method"` // CASH, WAVE, CHECK
	ReferenceNumber string      `gorm:"type:varchar(100)" json:"reference_number,omitempty"`
	CollectedBy     uint        `json:"collected_by"`
	PaymentDate     time.Time   `json:"payment_date"`
}

type Expense struct {
	ID              uint                `gorm:"primaryKey" json:"id"`
	CashAccountID   uint                `json:"cash_account_id"`
	CashAccount     CashAccount         `gorm:"foreignKey:CashAccountID"`
	Title           string              `gorm:"type:varchar(150);not null" json:"title"`
	Category        string              `gorm:"type:varchar(50);not null" json:"category"`
	Amount          float64             `gorm:"type:decimal(12,2);not null" json:"amount"`
	ExpenseDate     time.Time           `gorm:"not null" json:"expense_date"`
	RecordedBy      uint                `json:"recorded_by"`
	PaymentMethod   string              `gorm:"type:varchar(30);not null" json:"payment_method"`
	ReferenceNumber string              `gorm:"type:varchar(100)" json:"reference_number,omitempty"`
	Description     string              `gorm:"type:text" json:"description,omitempty"`
	Attachments     []ExpenseAttachment `gorm:"foreignKey:ExpenseID" json:"attachments,omitempty"`
	CreatedAt       time.Time           `json:"created_at"`
}

type ExpenseAttachment struct {
	ID         uint      `gorm:"primaryKey" json:"id"`
	ExpenseID  uint      `json:"expense_id"`
	FileName   string    `gorm:"type:varchar(255);not null" json:"file_name"`
	FileURL    string    `gorm:"type:text;not null" json:"file_url"`
	FileType   string    `gorm:"type:varchar(50)" json:"file_type"`
	UploadedAt time.Time `json:"uploaded_at"`
}

type CashTransactionLog struct {
	ID               uint      `gorm:"primaryKey" json:"id"`
	CashAccountID    uint      `json:"cash_account_id"`
	TransactionType  string    `gorm:"type:varchar(10);not null" json:"transaction_type"` // DEBIT, CREDIT
	Amount           float64   `gorm:"type:decimal(15,2);not null" json:"amount"`
	PreviousBalance  float64   `gorm:"type:decimal(15,2);not null" json:"previous_balance"`
	NewBalance       float64   `gorm:"type:decimal(15,2);not null" json:"new_balance"`
	RelatedPaymentID *uint     `json:"related_payment_id,omitempty"`
	RelatedExpenseID *uint     `json:"related_expense_id,omitempty"`
	CreatedAt        time.Time `json:"created_at"`
	Description      string
}

type SchoolInfo struct {
	ID        string    `gorm:"primaryKey;type:varchar(50)" json:"id"`
	Name      string    `gorm:"type:varchar(150);not null" json:"name"`
	Telephone string    `gorm:"type:varchar(50)" json:"telephone"`
	Email     string    `gorm:"type:varchar(150)" json:"email"`
	RCCM      string    `gorm:"type:varchar(100)" json:"rccm"`
	Ninea     string    `gorm:"type:varchar(100)" json:"ninea"`
	Adresse   string    `gorm:"type:text" json:"adresse"`
	Logo      string    `gorm:"type:varchar(255)" json:"logo"` // URL publique de ton S3/R2
	Operation string    `gorm:"type:varchar(100)" json:"operation"`
	UpdatedAt time.Time `json:"updated_at"`
}

// Operator représente une action ou permission fine
type Operator struct {
	ID        string    `gorm:"primaryKey;type:varchar(100)" json:"id"`  // Ex: "student:write"
	Name      string    `gorm:"type:varchar(150);not null" json:"name"`  // Ex: "Créer un élève"
	Module    string    `gorm:"type:varchar(50);not null" json:"module"` // Ex: "SCOLARITE"
	CreatedAt time.Time `json:"created_at"`
}

// RoleGroup représente un rôle ou un groupe d'utilisateurs
type RoleGroup struct {
	ID          uint       `gorm:"primaryKey" json:"id"`
	Name        string     `gorm:"type:varchar(100);not null" json:"name"`
	Description string     `gorm:"type:text" json:"description"`
	IsSystem    bool       `gorm:"default:false" json:"is_system"`
	Operators   []Operator `gorm:"many2many:group_operators;joinForeignKey:GroupID;joinReferences:OperatorID" json:"operators,omitempty"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}
