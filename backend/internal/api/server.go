package api

import (
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"careerpilot/backend/internal/ai"
	"careerpilot/backend/internal/models"
	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type Server struct {
	db        *gorm.DB
	generator ai.Generator
	jwtSecret []byte
}

func New(db *gorm.DB, generator ai.Generator, jwtSecret string) *Server {
	return &Server{db: db, generator: generator, jwtSecret: []byte(jwtSecret)}
}

func (s *Server) Router() *gin.Engine {
	router := gin.New()
	router.Use(gin.Recovery())
	router.Use(func(c *gin.Context) {
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 1<<20)
		c.Next()
	})
	router.GET("/health", func(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"status": "ok"}) })

	api := router.Group("/api")
	api.POST("/auth/register", s.register)
	api.POST("/auth/login", s.login)
	protected := api.Group("")
	protected.Use(s.authenticate())
	protected.POST("/resume/analyze", s.analyzeResume)
	protected.POST("/jobs/match", s.matchJobs)
	protected.POST("/skills/gaps", s.skillGaps)
	protected.POST("/assistant", s.assistant)
	protected.POST("/interview", s.interview)
	protected.POST("/roadmap", s.roadmap)
	protected.GET("/applications", s.listApplications)
	protected.POST("/applications", s.createApplication)
	protected.PUT("/applications/:id", s.updateApplication)
	protected.DELETE("/applications/:id", s.deleteApplication)
	protected.GET("/dashboard", s.dashboard)
	return router
}

func (s *Server) register(c *gin.Context) {
	var input struct {
		Name     string `json:"name" binding:"required"`
		Email    string `json:"email" binding:"required,email"`
		Password string `json:"password" binding:"required,min=8"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "name, valid email, and password (at least 8 characters) are required"})
		return
	}
	if len([]byte(input.Password)) > 72 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "password must be at most 72 bytes"})
		return
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(input.Password), bcrypt.DefaultCost)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not create account"})
		return
	}
	user := models.User{
		Name:         strings.TrimSpace(input.Name),
		Email:        strings.ToLower(strings.TrimSpace(input.Email)),
		PasswordHash: string(hash),
	}
	if user.Name == "" || user.Email == "" || s.db.Create(&user).Error != nil {
		c.JSON(http.StatusConflict, gin.H{"error": "account could not be created"})
		return
	}
	token, err := s.token(user)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not create session"})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"token": token, "user": gin.H{"id": user.ID, "name": user.Name, "email": user.Email}})
}

func (s *Server) login(c *gin.Context) {
	var input struct {
		Email    string `json:"email" binding:"required,email"`
		Password string `json:"password" binding:"required"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "valid email and password are required"})
		return
	}
	var user models.User
	err := s.db.Where("email = ?", strings.ToLower(strings.TrimSpace(input.Email))).First(&user).Error
	if err != nil || bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(input.Password)) != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid email or password"})
		return
	}
	token, err := s.token(user)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not create session"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"token": token, "user": gin.H{"id": user.ID, "name": user.Name, "email": user.Email}})
}

func (s *Server) token(user models.User) (string, error) {
	claims := jwt.MapClaims{
		"sub": user.ID,
		"exp": time.Now().Add(24 * time.Hour).Unix(),
		"iat": time.Now().Unix(),
	}
	return jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(s.jwtSecret)
}

func (s *Server) authenticate() gin.HandlerFunc {
	return func(c *gin.Context) {
		header := strings.TrimSpace(c.GetHeader("Authorization"))
		if !strings.HasPrefix(header, "Bearer ") {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "authorization header required"})
			return
		}
		token, err := jwt.Parse(strings.TrimPrefix(header, "Bearer "), func(token *jwt.Token) (any, error) {
			if token.Method != jwt.SigningMethodHS256 {
				return nil, errors.New("unexpected signing method")
			}
			return s.jwtSecret, nil
		})
		if err != nil || token == nil || !token.Valid {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "invalid or expired token"})
			return
		}
		claims, ok := token.Claims.(jwt.MapClaims)
		if !ok {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "invalid token claims"})
			return
		}
		userID, ok := claims["sub"].(float64)
		if !ok || userID < 1 {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "invalid token claims"})
			return
		}
		c.Set("userID", uint(userID))
		c.Next()
	}
}

func (s *Server) generate(c *gin.Context, prompt string) {
	result, err := s.generator.Generate(c.Request.Context(), prompt)
	if err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"error": "AI service is unavailable"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"result": result})
}

func (s *Server) analyzeResume(c *gin.Context) {
	var in struct {
		Resume string `json:"resume_text" binding:"required"`
	}
	if c.ShouldBindJSON(&in) != nil || len(in.Resume) > 30000 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "resume_text is required and must be at most 30000 characters"})
		return
	}
	s.generate(c, "Analyze this resume. Summarize the candidate's qualifications, experience, and strengths; list extracted skills and actionable improvements. Be specific and constructive.\n\nResume:\n"+in.Resume)
}

func (s *Server) matchJobs(c *gin.Context) {
	var in struct {
		Resume string `json:"resume_text" binding:"required"`
		Job    string `json:"job_description" binding:"required"`
	}
	if c.ShouldBindJSON(&in) != nil || len(in.Resume)+len(in.Job) > 40000 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "resume_text and job_description are required (40000 characters maximum combined)"})
		return
	}
	s.generate(c, "Compare the candidate resume with the job description. Give a fit score from 0 to 100, matching qualifications, missing requirements, and improvement suggestions.\n\nResume:\n"+in.Resume+"\n\nJob description:\n"+in.Job)
}

func (s *Server) skillGaps(c *gin.Context) {
	var in struct {
		Current string `json:"current_skills" binding:"required"`
		Target  string `json:"target_role" binding:"required"`
	}
	if c.ShouldBindJSON(&in) != nil || len(in.Current)+len(in.Target) > 20000 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "current_skills and target_role are required (20000 characters maximum combined)"})
		return
	}
	s.generate(c, "Identify skill gaps for the target role. Prioritize missing skills and suggest practical ways to learn them.\n\nCurrent skills:\n"+in.Current+"\n\nTarget role:\n"+in.Target)
}

func (s *Server) assistant(c *gin.Context) {
	var in struct {
		Message string `json:"message" binding:"required"`
	}
	if c.ShouldBindJSON(&in) != nil || len(in.Message) > 10000 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "message is required and must be at most 10000 characters"})
		return
	}
	s.generate(c, "You are CareerPilot, a practical and supportive career assistant. Answer clearly and do not invent facts.\n\nUser:\n"+in.Message)
}

func (s *Server) interview(c *gin.Context) {
	var in struct {
		Role   string `json:"role" binding:"required"`
		Answer string `json:"answer"`
	}
	if c.ShouldBindJSON(&in) != nil || len(in.Role)+len(in.Answer) > 12000 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "role is required (12000 characters maximum combined)"})
		return
	}
	prompt := "Act as an interview coach. Provide one relevant interview question for the role and briefly explain what a strong answer should cover.\n\nRole:\n" + in.Role
	if in.Answer != "" {
		prompt = "Evaluate this interview answer for the role. Give specific feedback and a stronger example answer.\n\nRole:\n" + in.Role + "\n\nAnswer:\n" + in.Answer
	}
	s.generate(c, prompt)
}

func (s *Server) roadmap(c *gin.Context) {
	var in struct {
		Goal   string `json:"career_goal" binding:"required"`
		Skills string `json:"current_skills"`
	}
	if c.ShouldBindJSON(&in) != nil || len(in.Goal)+len(in.Skills) > 12000 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "career_goal is required (12000 characters maximum combined)"})
		return
	}
	s.generate(c, "Create a personalized career roadmap with phased milestones, practical projects, and learning resources. Account for current skills.\n\nCareer goal:\n"+in.Goal+"\n\nCurrent skills:\n"+in.Skills)
}

func (s *Server) listApplications(c *gin.Context) {
	var applications []models.Application
	if err := s.db.Where("user_id = ?", c.GetUint("userID")).Order("applied_at DESC").Find(&applications).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not load applications"})
		return
	}
	c.JSON(http.StatusOK, applications)
}

func (s *Server) createApplication(c *gin.Context) {
	var application models.Application
	if c.ShouldBindJSON(&application) != nil || strings.TrimSpace(application.Company) == "" || strings.TrimSpace(application.Role) == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "company and role are required"})
		return
	}
	if !validStatus(application.Status) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "status must be Applied, Interview, Offer, or Rejected"})
		return
	}
	application.UserID = c.GetUint("userID")
	application.Company = strings.TrimSpace(application.Company)
	application.Role = strings.TrimSpace(application.Role)
	if application.AppliedAt.IsZero() {
		application.AppliedAt = time.Now().UTC()
	}
	if err := s.db.Create(&application).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not save application"})
		return
	}
	c.JSON(http.StatusCreated, application)
}

func (s *Server) updateApplication(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid application id"})
		return
	}
	var input struct {
		Company string `json:"company" binding:"required"`
		Role    string `json:"role" binding:"required"`
		Status  string `json:"status" binding:"required"`
		JobURL  string `json:"job_url"`
		Notes   string `json:"notes"`
	}
	if c.ShouldBindJSON(&input) != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "company, role, and valid status are required"})
		return
	}
	input.Company = strings.TrimSpace(input.Company)
	input.Role = strings.TrimSpace(input.Role)
	if input.Company == "" || input.Role == "" || !validStatus(input.Status) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "company, role, and valid status are required"})
		return
	}
	result := s.db.Model(&models.Application{}).Where("id = ? AND user_id = ?", id, c.GetUint("userID")).Updates(map[string]any{
		"company": input.Company, "role": input.Role,
		"status": input.Status, "job_url": input.JobURL, "notes": input.Notes,
	})
	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not update application"})
		return
	}
	if result.RowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "application not found"})
		return
	}
	c.Status(http.StatusNoContent)
}

func (s *Server) deleteApplication(c *gin.Context) {
	result := s.db.Where("id = ? AND user_id = ?", c.Param("id"), c.GetUint("userID")).Delete(&models.Application{})
	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not delete application"})
		return
	}
	if result.RowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "application not found"})
		return
	}
	c.Status(http.StatusNoContent)
}

func (s *Server) dashboard(c *gin.Context) {
	query := s.db.Model(&models.Application{}).Where("user_id = ?", c.GetUint("userID"))
	var total, interviews, offers int64
	if err := query.Count(&total).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not load dashboard"})
		return
	}
	if err := query.Where("status = ?", "Interview").Count(&interviews).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not load dashboard"})
		return
	}
	if err := query.Where("status = ?", "Offer").Count(&offers).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not load dashboard"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"applications": total, "interviews": interviews, "offers": offers})
}

func validStatus(status string) bool {
	switch status {
	case "Applied", "Interview", "Offer", "Rejected":
		return true
	default:
		return false
	}
}

func HTTPServer(address string, handler http.Handler) *http.Server {
	return &http.Server{Addr: address, Handler: handler, ReadHeaderTimeout: 5 * time.Second}
}
