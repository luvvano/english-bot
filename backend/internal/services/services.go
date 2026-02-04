package services

// Services holds all service instances
type Services struct {
	DB        *DB
	Chains    *ChainService
	Lessons   *LessonService
	Tests     *TestService
	Questions *QuestionService
	Users     *UserService
	Admins    *AdminService
	Upload    *UploadService
}

func NewServices(db *DB) *Services {
	// Initialize JWT
	InitJWT("")

	return &Services{
		DB:        db,
		Chains:    NewChainService(db),
		Lessons:   NewLessonService(db),
		Tests:     NewTestService(db),
		Questions: NewQuestionService(db),
		Users:     NewUserService(db),
		Admins:    NewAdminService(db),
		Upload:    NewUploadService(),
	}
}

// ChainService handles chain operations
type ChainService struct {
	db *DB
}

func NewChainService(db *DB) *ChainService {
	return &ChainService{db: db}
}

// LessonService handles lesson operations
type LessonService struct {
	db *DB
}

func NewLessonService(db *DB) *LessonService {
	return &LessonService{db: db}
}

// TestService handles test operations
type TestService struct {
	db *DB
}

func NewTestService(db *DB) *TestService {
	return &TestService{db: db}
}

// UserService handles user operations
type UserService struct {
	db *DB
}

func NewUserService(db *DB) *UserService {
	return &UserService{db: db}
}

// AdminService handles admin authentication
type AdminService struct {
	db *DB
}

func NewAdminService(db *DB) *AdminService {
	return &AdminService{db: db}
}

// UploadService handles file uploads
type UploadService struct{}

func NewUploadService() *UploadService {
	return &UploadService{}
}
