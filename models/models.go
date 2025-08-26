package models

import (
	"time"
)

// --- Migrations Table ---

// Migration represents the 'migrations' table.
type Migration struct {
	ID        int    `gorm:"primaryKey;autoIncrement;column:id"`
	Migration string `gorm:"column:migration;not null"`
	Batch     int    `gorm:"column:batch;not null"`
}

// TableName overrides the table name used by GORM.
func (Migration) TableName() string {
	return "migrations"
}

// --- User-related tables ---

// User represents the 'users' table.
type User struct {
	ID              int       `gorm:"primaryKey;autoIncrement;column:id"`
	Username        string    `gorm:"unique;not null;column:username"`
	Email           string    `gorm:"unique;not null;column:email"`
	EmailVerifiedAt time.Time `gorm:"column:email_verified_at;type:datetime"`
	Password        string    `gorm:"not null;column:password"`
	RememberToken   string    `gorm:"column:remember_token"`
	CreatedAt       time.Time `gorm:"column:created_at"`
	UpdatedAt       time.Time `gorm:"column:updated_at"`
}

// TableName overrides the table name used by GORM.
func (User) TableName() string {
	return "users"
}

// PasswordResetToken represents the 'password_reset_tokens' table.
type PasswordResetToken struct {
	Email     string    `gorm:"primaryKey;column:email;not null"`
	Token     string    `gorm:"column:token;not null"`
	CreatedAt time.Time `gorm:"column:created_at;type:datetime"`
}

// TableName overrides the table name used by GORM.
func (PasswordResetToken) TableName() string {
	return "password_reset_tokens"
}

// Session represents the 'sessions' table.
type Session struct {
	ID          string `gorm:"primaryKey;column:id"`
	UserID      int    `gorm:"index;column:user_id"`
	IPAddress   string `gorm:"column:ip_address"`
	UserAgent   string `gorm:"column:user_agent"`
	Payload     string `gorm:"not null;column:payload"`
	LastActivity int    `gorm:"not null;index;column:last_activity"`
}

// TableName overrides the table name used by GORM.
func (Session) TableName() string {
	return "sessions"
}

// --- Cache-related tables ---

// Cache represents the 'cache' table.
type Cache struct {
	Key        string `gorm:"primaryKey;column:key;not null"`
	Value      string `gorm:"not null;column:value"`
	Expiration int    `gorm:"not null;column:expiration"`
}

// TableName overrides the table name used by GORM.
func (Cache) TableName() string {
	return "cache"
}

// CacheLock represents the 'cache_locks' table.
type CacheLock struct {
	Key        string `gorm:"primaryKey;column:key;not null"`
	Owner      string `gorm:"not null;column:owner"`
	Expiration int    `gorm:"not null;column:expiration"`
}

// TableName overrides the table name used by GORM.
func (CacheLock) TableName() string {
	return "cache_locks"
}

// --- Job-related tables ---

// Job represents the 'jobs' table.
type Job struct {
	ID         int    `gorm:"primaryKey;autoIncrement;column:id"`
	Queue      string `gorm:"not null;index;column:queue"`
	Payload    string `gorm:"not null;column:payload"`
	Attempts   int    `gorm:"not null;column:attempts"`
	ReservedAt int    `gorm:"column:reserved_at"`
	AvailableAt int    `gorm:"not null;column:available_at"`
	CreatedAt  int    `gorm:"not null;column:created_at"`
}

// TableName overrides the table name used by GORM.
func (Job) TableName() string {
	return "jobs"
}

// JobBatch represents the 'job_batches' table.
type JobBatch struct {
	ID           string `gorm:"primaryKey;column:id"`
	Name         string `gorm:"not null;column:name"`
	TotalJobs    int    `gorm:"not null;column:total_jobs"`
	PendingJobs  int    `gorm:"not null;column:pending_jobs"`
	FailedJobs   int    `gorm:"not null;column:failed_jobs"`
	FailedJobIDs string `gorm:"not null;column:failed_job_ids"`
	Options      string `gorm:"column:options"`
	CancelledAt  int    `gorm:"column:cancelled_at"`
	CreatedAt    int    `gorm:"not null;column:created_at"`
	FinishedAt   int    `gorm:"column:finished_at"`
}

// TableName overrides the table name used by GORM.
func (JobBatch) TableName() string {
	return "job_batches"
}

// FailedJob represents the 'failed_jobs' table.
type FailedJob struct {
	ID         int       `gorm:"primaryKey;autoIncrement;column:id"`
	UUID       string    `gorm:"unique;not null;column:uuid"`
	Connection string    `gorm:"not null;column:connection"`
	Queue      string    `gorm:"not null;column:queue"`
	Payload    string    `gorm:"not null;column:payload"`
	Exception  string    `gorm:"not null;column:exception"`
	FailedAt   time.Time `gorm:"not null;column:failed_at"`
}

// TableName overrides the table name used by GORM.
func (FailedJob) TableName() string {
	return "failed_jobs"
}

// --- Staff-related table ---

// Staff represents the 'staff' table.
type Staff struct {
	ID        int       `gorm:"primaryKey;autoIncrement;column:id"`
	Nama      string    `gorm:"not null;column:nama"`
	Jabatan   string    `gorm:"not null;column:jabatan"`
	Foto      string    `gorm:"not null;column:foto"`
	CreatedAt time.Time `gorm:"column:created_at"`
	UpdatedAt time.Time `gorm:"column:updated_at"`
}

// TableName overrides the table name used by GORM.
func (Staff) TableName() string {
	return "staff"
}

// --- Personal Access Tokens table ---

// PersonalAccessToken represents the 'personal_access_tokens' table.
type PersonalAccessToken struct {
	ID            int       `gorm:"primaryKey;autoIncrement;column:id"`
	TokenableType string    `gorm:"not null;column:tokenable_type"`
	TokenableID   int       `gorm:"not null;column:tokenable_id"`
	Name          string    `gorm:"not null;column:name"`
	Token         string    `gorm:"unique;not null;column:token"`
	Abilities     string    `gorm:"column:abilities"`
	LastUsedAt    time.Time `gorm:"column:last_used_at"`
	ExpiresAt     time.Time `gorm:"column:expires_at"`
	CreatedAt     time.Time `gorm:"column:created_at"`
	UpdatedAt     time.Time `gorm:"column:updated_at"`
}

// TableName overrides the table name used by GORM.
func (PersonalAccessToken) TableName() string {
	return "personal_access_tokens"
}

// --- Informasi Publik table ---

// InformasiPublik represents the 'informasi_publiks' table.
type InformasiPublik struct {
	ID             int       `gorm:"primaryKey;autoIncrement;column:id"`
	Informasi      string    `gorm:"column:informasi"`
	Judul          string    `gorm:"column:judul"`
	Dibuat         string    `gorm:"column:dibuat"`
	TanggalDokumen string    `gorm:"column:tanggal_dokumen"`
	Ukuran         string    `gorm:"column:ukuran"`
	URL            string    `gorm:"column:url"`
	CreatedAt      time.Time `gorm:"column:created_at"`
	UpdatedAt      time.Time `gorm:"column:updated_at"`
}

// TableName overrides the table name used by GORM.
func (InformasiPublik) TableName() string {
	return "informasi_publiks"
}
