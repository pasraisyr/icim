package models

import (
	"time"
)

// We define our models to explicitly map to the Django database table names.
// Also, we skip AutoMigrate because the tables are already managed/created by Django.

// --- Users & Roles ---

type CustomUser struct {
	ID          uint      `gorm:"primaryKey;column:id" json:"id"`
	Password    string    `gorm:"column:password" json:"-"`
	LastLogin   *time.Time `gorm:"column:last_login" json:"last_login"`
	IsSuperuser bool      `gorm:"column:is_superuser" json:"is_superuser"`
	Username    string    `gorm:"column:username" json:"username"`
	FirstName   string    `gorm:"column:first_name" json:"first_name"`
	LastName    string    `gorm:"column:last_name" json:"last_name"`
	Email       string    `gorm:"column:email" json:"email"`
	IsStaff     bool      `gorm:"column:is_staff" json:"is_staff"`
	IsActive    bool      `gorm:"column:is_active" json:"is_active"`
	DateJoined  time.Time `gorm:"column:date_joined" json:"date_joined"`
	UserType    string    `gorm:"column:user_type" json:"user_type"`
	UpdatedAt   time.Time `gorm:"column:updated_at" json:"updated_at"`
}

func (CustomUser) TableName() string {
	return "icims_backend_customuser"
}

type SA struct {
	ID        uint      `gorm:"primaryKey;column:id" json:"id"`
	AdminID   uint      `gorm:"column:admin_id;unique" json:"admin_id"`
	UpdatedAt time.Time `gorm:"column:updated_at" json:"updated_at"`
	Admin     CustomUser `gorm:"foreignKey:AdminID" json:"admin,omitempty"`
}

func (SA) TableName() string {
	return "icims_backend_sa"
}

type Staff struct {
	ID          uint      `gorm:"primaryKey;column:id" json:"id"`
	AdminID     uint      `gorm:"column:admin_id;unique" json:"admin_id"`
	PhoneNumber *string   `gorm:"column:phone_number" json:"phone_number"`
	Status      *string   `gorm:"column:status" json:"status"`
	JoinDate    *time.Time `gorm:"column:joinDate" json:"joinDate"` // Case matches Django exactly? Verify if it's joinDate or join_date in db. Django often uses the field name exact or appends _id. Let's assume exact for field name.
	Position    string    `gorm:"column:position" json:"position"`
	UpdatedAt   time.Time `gorm:"column:updated_at" json:"updated_at"`
	Admin       CustomUser `gorm:"foreignKey:AdminID" json:"admin,omitempty"`
}

func (Staff) TableName() string {
	return "icims_backend_staff"
}

type Agent struct {
	ID        uint      `gorm:"primaryKey;column:id" json:"id"`
	AdminID   uint      `gorm:"column:admin_id;unique" json:"admin_id"`
	AgentType int       `gorm:"column:agent_type" json:"agent_type"`
	UpdatedAt time.Time `gorm:"column:updated_at" json:"updated_at"`
	Admin     CustomUser `gorm:"foreignKey:AdminID" json:"admin,omitempty"`
}

func (Agent) TableName() string {
	return "icims_backend_agent"
}

type Client struct {
	ID             uint      `gorm:"primaryKey;column:id" json:"id"`
	AdminID        uint      `gorm:"column:admin_id;unique" json:"admin_id"`
	PhoneNumber    *string   `gorm:"column:phone_number" json:"phone_number"`
	Status         *string   `gorm:"column:status" json:"status"`
	Address        *string   `gorm:"column:address" json:"address"`
	StudentIC      *string   `gorm:"column:studentIC" json:"studentIC"`
	GuardianName   *string   `gorm:"column:guardianName" json:"guardianName"`
	GuardianIC     *string   `gorm:"column:guardianIC" json:"guardianIC"`
	GuardianPhone  *string   `gorm:"column:guardianPhone" json:"guardianPhone"`
	Level          *string   `gorm:"column:level" json:"level"`
	EnrollmentDate *time.Time `gorm:"column:enrollmentDate" json:"enrollmentDate"`
	Registerar     *string   `gorm:"column:registerar" json:"registerar"`
	UpdatedAt      time.Time `gorm:"column:updated_at" json:"updated_at"`
	Admin          CustomUser `gorm:"foreignKey:AdminID" json:"admin,omitempty"`
}

func (Client) TableName() string {
	return "icims_backend_client"
}

// --- Academic Models ---

type Subject struct {
	ID        uint      `gorm:"primaryKey;column:id" json:"id"`
	Name      string    `gorm:"column:name" json:"name"`
	Status    string    `gorm:"column:status" json:"status"`
	UpdatedAt time.Time `gorm:"column:updated_at" json:"updated_at"`
}

func (Subject) TableName() string {
	return "icims_backend_subject"
}

type Elements struct {
	ID        uint      `gorm:"primaryKey;column:id" json:"id"`
	Element   string    `gorm:"column:element" json:"element"`
	Data      *string   `gorm:"column:data;type:jsonb" json:"data"` // JSONField in Django mapped to jsonb
	UpdatedAt time.Time `gorm:"column:updated_at" json:"updated_at"`
}

func (Elements) TableName() string {
	return "icims_backend_elements"
}

type Classrooms struct {
	ID          uint      `gorm:"primaryKey;column:id" json:"id"`
	Name        string    `gorm:"column:name" json:"name"`
	Level       string    `gorm:"column:level" json:"level"`
	ScheduleDay *string   `gorm:"column:scheduleDay;type:jsonb" json:"scheduleDay"`
	StartTime   string    `gorm:"column:startTime;type:time" json:"startTime"` // String to represent time, can use specific time struct if needed
	EndTime     string    `gorm:"column:endTime;type:time" json:"endTime"`
	Price       float64   `gorm:"column:price" json:"price"`
	Statuse     string    `gorm:"column:statuse" json:"statuse"`
	UpdatedAt   time.Time `gorm:"column:updated_at" json:"updated_at"`
	Subjects    []Subject `gorm:"many2many:icims_backend_classrooms_subjects;" json:"subjects,omitempty"`
}

func (Classrooms) TableName() string {
	return "icims_backend_classrooms"
}

// --- Payment Models ---

type OtherPayments struct {
	ID        uint      `gorm:"primaryKey;column:id" json:"id"`
	Name      string    `gorm:"column:name" json:"name"`
	Price     float64   `gorm:"column:price" json:"price"`
	Status    bool      `gorm:"column:status" json:"status"`
	UpdatedAt time.Time `gorm:"column:updated_at" json:"updated_at"`
}

func (OtherPayments) TableName() string {
	return "icims_backend_otherpayments"
}

type Payments struct {
	ID               uint        `gorm:"primaryKey;column:id" json:"id"`
	StudentID        uint        `gorm:"column:student_id_id" json:"student_id"`
	ClassPackageID   *uint       `gorm:"column:class_package_id" json:"class_package_id"`
	PaymentMethod    string      `gorm:"column:payment_method" json:"payment_method"`
	PaymentReference string      `gorm:"column:payment_reference" json:"payment_reference"`
	PaymentReceipt   string      `gorm:"column:payment_receipt" json:"payment_receipt"`
	SelectedPayments *string     `gorm:"column:selected_payments;type:jsonb" json:"selected_payments"`
	TotalPayment     float64     `gorm:"column:total_payment;type:numeric" json:"total_payment"`
	SubmittedAt      time.Time   `gorm:"column:submitted_at" json:"submitted_at"`
	Student          Client      `gorm:"foreignKey:StudentID" json:"student,omitempty"`
	ClassPackage     *Classrooms `gorm:"foreignKey:ClassPackageID" json:"class_package,omitempty"`
}

func (Payments) TableName() string {
	return "icims_backend_payments"
}

// --- Allocations and Attendance ---

type TeacherAllocation struct {
	ID          uint      `gorm:"primaryKey;column:id" json:"id"`
	StaffID     uint      `gorm:"column:staff_id_id" json:"staff_id"`
	ClassroomID uint      `gorm:"column:classroom_id_id" json:"classroom_id"`
	UpdatedAt   time.Time `gorm:"column:updated_at" json:"updated_at"`
	Staff       Staff     `gorm:"foreignKey:StaffID" json:"staff,omitempty"`
	Classroom   Classrooms `gorm:"foreignKey:ClassroomID" json:"classroom,omitempty"`
	Subjects    []Subject `gorm:"many2many:icims_backend_teacherallocation_subjects;" json:"subjects,omitempty"`
}

func (TeacherAllocation) TableName() string {
	return "icims_backend_teacherallocation"
}

type StudentAllocation struct {
	ID          uint      `gorm:"primaryKey;column:id" json:"id"`
	StudentID   uint      `gorm:"column:student_id_id" json:"student_id"`
	ClassroomID uint      `gorm:"column:classroom_id_id" json:"classroom_id"`
	UpdatedAt   time.Time `gorm:"column:updated_at" json:"updated_at"`
	Student     Client    `gorm:"foreignKey:StudentID" json:"student,omitempty"`
	Classroom   Classrooms `gorm:"foreignKey:ClassroomID" json:"classroom,omitempty"`
}

func (StudentAllocation) TableName() string {
	return "icims_backend_studentallocation"
}

type Attendance struct {
	ID          uint      `gorm:"primaryKey;column:id" json:"id"`
	StudentID   uint      `gorm:"column:student_id_id" json:"student_id"`
	TeacherID   uint      `gorm:"column:teacher_id_id" json:"teacher_id"`
	ClassroomID uint      `gorm:"column:classroom_id_id" json:"classroom_id"`
	Status      *string   `gorm:"column:status" json:"status"`
	Date        time.Time `gorm:"column:date;type:date" json:"date"`
	UpdatedAt   time.Time `gorm:"column:updated_at" json:"updated_at"`
	Student     Client    `gorm:"foreignKey:StudentID" json:"student,omitempty"`
	Teacher     Staff     `gorm:"foreignKey:TeacherID" json:"teacher,omitempty"`
	Classroom   Classrooms `gorm:"foreignKey:ClassroomID" json:"classroom,omitempty"`
}

func (Attendance) TableName() string {
	return "icims_backend_attendance"
}

// --- Media/Gallery ---

type Gallery struct {
	ID          uint      `gorm:"primaryKey;column:id" json:"id"`
	Title       string    `gorm:"column:title" json:"title"`
	Image       string    `gorm:"column:image" json:"image"`
	Description *string   `gorm:"column:description" json:"description"`
	Order       int       `gorm:"column:order" json:"order"`
	Status      bool      `gorm:"column:status" json:"status"`
	UpdatedAt   time.Time `gorm:"column:updated_at" json:"updated_at"`
	CreatedAt   time.Time `gorm:"column:created_at" json:"created_at"`
}

func (Gallery) TableName() string {
	return "icims_backend_gallery"
}
