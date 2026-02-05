package main

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"os"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gin-contrib/cors"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

var db *gorm.DB
var jwtSecret = []byte("your-secret-key-change-in-production") // 生产环境需要改成环境变量

// JWT Claims
type Claims struct {
	UserID   uint   `json:"user_id"`
	Username string `json:"username"`
	Role     string `json:"role"`
	jwt.RegisteredClaims
}

// User 用户表
type User struct {
	ID        uint   `json:"id" gorm:"primaryKey"`
	Username  string `json:"username" gorm:"uniqueIndex;size:50;not null"`
	Password  string `json:"-" gorm:"not null"` // json:"-" 不返回密码
	Role      string `json:"role" gorm:"default:'user';size:10"` // admin 或 user
	CreatedAt int64  `json:"created_at" gorm:"autoCreateTime:milli"`
}

// Poll 投票表
type Poll struct {
	ID          uint         `json:"id" gorm:"primaryKey"`
	Title       string       `json:"title" gorm:"size:200;not null"`
	OwnerID     uint         `json:"owner_id" gorm:"not null"`
	Token       string       `json:"token" gorm:"uniqueIndex;size:32;not null"` // 访问令牌
	ShowResult  bool         `json:"show_result" gorm:"default:true"`           // 是否公开结果
	MaxChoices  int          `json:"max_choices" gorm:"default:1"`              // 最多可选几项，1表示单选
	Owner       *User        `json:"owner,omitempty" gorm:"foreignKey:OwnerID"`
	Options     []PollOption `json:"options" gorm:"foreignKey:PollID;constraint:OnDelete:CASCADE"`
	VoteRecords []VoteRecord `json:"vote_records,omitempty" gorm:"foreignKey:PollID;constraint:OnDelete:CASCADE"`
}

// PollOption 投票选项表
type PollOption struct {
	ID        uint `json:"id" gorm:"primaryKey"`
	PollID    uint `json:"poll_id" gorm:"not null"`
	Content   string `json:"content" gorm:"size:200;not null"`
	VoteCount int    `json:"vote_count" gorm:"default:0"`
}

// VoteRecord 投票记录表
type VoteRecord struct {
	ID        uint  `json:"id" gorm:"primaryKey"`
	PollID    uint  `json:"poll_id" gorm:"not null"`
	OptionID  uint  `json:"option_id" gorm:"not null"`
	UserID    uint  `json:"user_id" gorm:"not null"`
	User      *User `json:"user,omitempty" gorm:"foreignKey:UserID"`
	CreatedAt int64 `json:"created_at" gorm:"autoCreateTime:milli"`
}

// 请求结构
type RegisterRequest struct {
	Username string `json:"username" binding:"required,min=3,max=20"`
	Password string `json:"password" binding:"required,min=6"`
}

type LoginRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

type CreatePollRequest struct {
	Title      string   `json:"title" binding:"required"`
	Options    []string `json:"options" binding:"required,min=2,max=10"`
	ShowResult bool     `json:"show_result"` // 是否公开结果
	MaxChoices int      `json:"max_choices"` // 最多可选几项，默认1
}

type VoteRequest struct {
	OptionIDs []uint `json:"optionIds" binding:"required,min=1"`
}

// Response 统一响应格式
type Response struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Data    any    `json:"data,omitempty"`
}

// 生成 32 位随机 Token
func generateToken() string {
	b := make([]byte, 16)
	rand.Read(b)
	return hex.EncodeToString(b)
}

// 密码加密
func hashPassword(password string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), 14)
	return string(bytes), err
}

// 验证密码
func checkPassword(password, hash string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	return err == nil
}

// 生成 JWT Token
func generateJWT(userID uint, username, role string) (string, error) {
	claims := Claims{
		UserID:   userID,
		Username: username,
		Role:     role,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(7 * 24 * time.Hour)), // 7 天过期
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(jwtSecret)
}

// 验证 JWT Token
func validateJWT(tokenString string) (*Claims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(token *jwt.Token) (interface{}, error) {
		return jwtSecret, nil
	})

	if err != nil {
		return nil, err
	}

	if claims, ok := token.Claims.(*Claims); ok && token.Valid {
		return claims, nil
	}

	return nil, fmt.Errorf("invalid token")
}

func initDB() {
	// 数据目录：本地使用 ./data，Docker 使用 /app/data
	dataDir := "./data"
	if _, err := os.Stat("/.dockerenv"); err == nil {
		dataDir = "/app/data"
	}
	os.MkdirAll(dataDir, 0755)

	var err error
	dbPath := dataDir + "/voting.db"
	db, err = gorm.Open(sqlite.Open(dbPath), &gorm.Config{})
	if err != nil {
		panic("Failed to connect to database: " + err.Error())
	}

	// 自动迁移
	db.AutoMigrate(&User{}, &Poll{}, &PollOption{}, &VoteRecord{})

	// 创建初始管理员账户（如果不存在）
	var admin User
	result := db.Where("username = ?", "admin").First(&admin)
	if result.Error == gorm.ErrRecordNotFound {
		hashedPwd, _ := hashPassword("admin123")
		admin = User{
			Username: "admin",
			Password: hashedPwd,
			Role:     "admin",
		}
		db.Create(&admin)
		fmt.Println("初始管理员账户已创建: admin / admin123")
	}
}

// 认证中间件
func authMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.JSON(401, Response{Code: 401, Message: "未登录"})
			c.Abort()
			return
		}

		tokenString := authHeader
		if len(authHeader) > 7 && authHeader[:7] == "Bearer " {
			tokenString = authHeader[7:]
		}

		claims, err := validateJWT(tokenString)
		if err != nil {
			c.JSON(401, Response{Code: 401, Message: "Token 无效"})
			c.Abort()
			return
		}

		// 将用户信息存入上下文
		c.Set("user_id", claims.UserID)
		c.Set("username", claims.Username)
		c.Set("role", claims.Role)
		c.Next()
	}
}

// 管理员中间件
func adminMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		role := c.GetString("role")
		if role != "admin" {
			c.JSON(403, Response{Code: 403, Message: "权限不足"})
			c.Abort()
			return
		}
		c.Next()
	}
}

func main() {
	initDB()

	r := gin.Default()

	// CORS 中间件
	r.Use(cors.New(cors.Config{
		AllowAllOrigins:  true,
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
		AllowCredentials: false,
	}))

	// 路由
	api := r.Group("/api")
	{
		// 认证相关（公开）
		auth := api.Group("/auth")
		{
			auth.POST("/register", register)
			auth.POST("/login", login)
			auth.GET("/me", authMiddleware(), getCurrentUser)
		}

		// 投票相关
		polls := api.Group("/polls")
		{
			polls.GET("", authMiddleware(), getMyPolls)           // 获取我的投票列表
			polls.POST("", authMiddleware(), createPoll)         // 创建投票
			polls.GET("/token/:token", getPollByToken)           // 通过 Token 获取投票（公开）
			polls.GET("/:id", authMiddleware(), getPollDetail)   // 获取投票详情
			polls.POST("/:id/vote", authMiddleware(), vote)      // 投票
			polls.DELETE("/:id", authMiddleware(), deletePoll)   // 删除投票
			polls.GET("/:id/results", authMiddleware(), getPollResults) // 获取投票结果
			polls.GET("/:id/records", authMiddleware(), getPollRecords)  // 获取投票记录
		}

		// 管理员相关
		admin := api.Group("/admin")
		admin.Use(authMiddleware())
		admin.Use(adminMiddleware())
		{
			admin.GET("/stats", getStats)
			admin.GET("/users", getUsers)
			admin.DELETE("/users/:id", deleteUser)
			admin.DELETE("/polls/all", deleteAllPolls)
		}
	}

	r.Run(":8080")
}

// ============= 认证相关 =============

// register 用户注册
func register(c *gin.Context) {
	var req RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, Response{Code: 400, Message: "请求参数错误"})
		return
	}

	// 检查用户名是否存在
	var existingUser User
	if err := db.Where("username = ?", req.Username).First(&existingUser).Error; err == nil {
		c.JSON(400, Response{Code: 400, Message: "用户名已存在"})
		return
	}

	// 加密密码
	hashedPassword, err := hashPassword(req.Password)
	if err != nil {
		c.JSON(500, Response{Code: 500, Message: "密码加密失败"})
		return
	}

	// 创建用户
	user := User{
		Username: req.Username,
		Password: hashedPassword,
		Role:     "user",
	}

	if err := db.Create(&user).Error; err != nil {
		c.JSON(500, Response{Code: 500, Message: "注册失败"})
		return
	}

	// 生成 JWT
	token, _ := generateJWT(user.ID, user.Username, user.Role)

	c.JSON(200, Response{
		Code:    0,
		Message: "注册成功",
		Data: gin.H{
			"token": token,
			"user":  user,
		},
	})
}

// login 用户登录
func login(c *gin.Context) {
	var req LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, Response{Code: 400, Message: "请求参数错误"})
		return
	}

	// 查找用户
	var user User
	if err := db.Where("username = ?", req.Username).First(&user).Error; err != nil {
		c.JSON(400, Response{Code: 400, Message: "用户名或密码错误"})
		return
	}

	// 验证密码
	if !checkPassword(req.Password, user.Password) {
		c.JSON(400, Response{Code: 400, Message: "用户名或密码错误"})
		return
	}

	// 生成 JWT
	token, err := generateJWT(user.ID, user.Username, user.Role)
	if err != nil {
		c.JSON(500, Response{Code: 500, Message: "生成 Token 失败"})
		return
	}

	c.JSON(200, Response{
		Code:    0,
		Message: "登录成功",
		Data: gin.H{
			"token": token,
			"user":  user,
		},
	})
}

// getCurrentUser 获取当前用户信息
func getCurrentUser(c *gin.Context) {
	userID := c.GetUint("user_id")

	var user User
	if err := db.First(&user, userID).Error; err != nil {
		c.JSON(404, Response{Code: 404, Message: "用户不存在"})
		return
	}

	c.JSON(200, Response{Code: 0, Message: "ok", Data: user})
}

// ============= 投票相关 =============

// getMyPolls 获取我的投票列表（管理员可看所有）
func getMyPolls(c *gin.Context) {
	userID := c.GetUint("user_id")
	role := c.GetString("role")

	var polls []Poll
	var err error

	// 管理员获取所有投票，普通用户只获取自己的
	if role == "admin" {
		err = db.Preload("Owner").Preload("Options").Find(&polls).Error
	} else {
		err = db.Where("owner_id = ?", userID).Preload("Options").Find(&polls).Error
	}

	if err != nil {
		c.JSON(500, Response{Code: 500, Message: "获取投票列表失败"})
		return
	}

	c.JSON(200, Response{Code: 0, Message: "ok", Data: polls})
}

// getPollByToken 通过 Token 获取投票（公开接口）
func getPollByToken(c *gin.Context) {
	token := c.Param("token")

	var poll Poll
	if err := db.Where("token = ?", token).Preload("Options").Preload("Owner").First(&poll).Error; err != nil {
		c.JSON(404, Response{Code: 404, Message: "投票不存在"})
		return
	}

	// 如果不公开结果，返回时不包含投票记录
	if !poll.ShowResult {
		for i := range poll.Options {
			poll.Options[i].VoteCount = 0
		}
	}

	c.JSON(200, Response{Code: 0, Message: "ok", Data: poll})
}

// getPollDetail 获取投票详情
func getPollDetail(c *gin.Context) {
	id := c.Param("id")
	userID := c.GetUint("user_id")
	userRole := c.GetString("role")

	var poll Poll
	if err := db.Preload("Options").Preload("Owner").First(&poll, id).Error; err != nil {
		c.JSON(404, Response{Code: 404, Message: "投票不存在"})
		return
	}

	// 只有主人或管理员可以看到完整信息
	if poll.OwnerID != userID && userRole != "admin" {
		// 不是主人，隐藏投票结果
		if !poll.ShowResult {
			for i := range poll.Options {
				poll.Options[i].VoteCount = 0
			}
		}
		poll.VoteRecords = nil // 不返回投票记录
	}

	c.JSON(200, Response{Code: 0, Message: "ok", Data: poll})
}

// createPoll 创建投票
func createPoll(c *gin.Context) {
	var req CreatePollRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, Response{Code: 400, Message: "请求参数错误"})
		return
	}

	userID := c.GetUint("user_id")

	// 验证 max_choices
	maxChoices := req.MaxChoices
	if maxChoices <= 0 {
		maxChoices = 1 // 默认单选
	}
	if maxChoices > len(req.Options) {
		maxChoices = len(req.Options) // 不能超过选项数量
	}

	// 生成唯一 Token
	token := generateToken()
	for db.Where("token = ?", token).First(&Poll{}).Error == nil {
		token = generateToken() // 如果重复，重新生成
	}

	poll := Poll{
		Title:      req.Title,
		OwnerID:    userID,
		Token:      token,
		ShowResult: req.ShowResult,
		MaxChoices: maxChoices,
	}

	// 创建选项
	for _, opt := range req.Options {
		poll.Options = append(poll.Options, PollOption{
			Content: opt,
		})
	}

	if err := db.Create(&poll).Error; err != nil {
		c.JSON(500, Response{Code: 500, Message: "创建投票失败"})
		return
	}

	c.JSON(200, Response{Code: 0, Message: "创建成功", Data: poll})
}

// vote 投票
func vote(c *gin.Context) {
	id := c.Param("id")
	userID := c.GetUint("user_id")
	userRole := c.GetString("role")

	var req VoteRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, Response{Code: 400, Message: "请求参数错误"})
		return
	}

	// 检查投票是否存在
	var poll Poll
	if err := db.Preload("Options").First(&poll, id).Error; err != nil {
		c.JSON(404, Response{Code: 404, Message: "投票不存在"})
		return
	}

	// 管理员不能投票
	if userRole == "admin" {
		c.JSON(400, Response{Code: 400, Message: "管理员不能投票"})
		return
	}

	// 检查选项数量是否超过限制
	if len(req.OptionIDs) > poll.MaxChoices {
		c.JSON(400, Response{Code: 400, Message: fmt.Sprintf("最多只能选择 %d 项", poll.MaxChoices)})
		return
	}

	// 检查是否有重复的选项
	uniqueOptionIDs := make(map[uint]bool)
	for _, optID := range req.OptionIDs {
		if uniqueOptionIDs[optID] {
			c.JSON(400, Response{Code: 400, Message: "不能重复选择同一个选项"})
			return
		}
		uniqueOptionIDs[optID] = true
	}

	// 检查选项是否都存在
	for _, optID := range req.OptionIDs {
		var option PollOption
		if err := db.Where("poll_id = ? AND id = ?", id, optID).First(&option).Error; err != nil {
			c.JSON(404, Response{Code: 404, Message: fmt.Sprintf("选项 %d 不存在", optID)})
			return
		}
	}

	// 检查用户已经投了几票
	var existingRecords []VoteRecord
	db.Where("poll_id = ? AND user_id = ?", id, userID).Find(&existingRecords)
	votedCount := len(existingRecords)

	// 如果是单选且已投过票，返回错误
	if poll.MaxChoices == 1 && votedCount > 0 {
		c.JSON(400, Response{Code: 400, Message: "您已经投过票了"})
		return
	}

	// 如果是多选，检查是否超过限制
	if poll.MaxChoices > 1 && votedCount >= poll.MaxChoices {
		c.JSON(400, Response{Code: 400, Message: fmt.Sprintf("您已经投了 %d 票，最多只能投 %d 票", votedCount, poll.MaxChoices)})
		return
	}

	// 开始事务
	tx := db.Begin()

	// 增加票数并记录投票
	for _, optID := range req.OptionIDs {
		// 检查是否已经投过这个选项
		var alreadyVoted bool
		for _, record := range existingRecords {
			if record.OptionID == optID {
				alreadyVoted = true
				break
			}
		}

		if alreadyVoted {
			continue // 跳过已投的选项
		}

		// 增加票数
		if err := tx.Model(&PollOption{}).Where("id = ?", optID).Update("vote_count", gorm.Expr("vote_count + 1")).Error; err != nil {
			tx.Rollback()
			c.JSON(500, Response{Code: 500, Message: "投票失败"})
			return
		}

		// 记录投票
		record := VoteRecord{
			PollID:   poll.ID,
			OptionID: optID,
			UserID:   userID,
		}
		if err := tx.Create(&record).Error; err != nil {
			tx.Rollback()
			c.JSON(500, Response{Code: 500, Message: "记录投票失败"})
			return
		}
	}

	tx.Commit()

	// 返回更新后的投票详情
	db.Preload("Options").Preload("Owner").First(&poll, id)
	c.JSON(200, Response{Code: 0, Message: "投票成功", Data: poll})
}

// deletePoll 删除投票
func deletePoll(c *gin.Context) {
	id := c.Param("id")
	userID := c.GetUint("user_id")
	userRole := c.GetString("role")

	var poll Poll
	if err := db.First(&poll, id).Error; err != nil {
		c.JSON(404, Response{Code: 404, Message: "投票不存在"})
		return
	}

	// 只有主人或管理员可以删除
	if poll.OwnerID != userID && userRole != "admin" {
		c.JSON(403, Response{Code: 403, Message: "权限不足"})
		return
	}

	if err := db.Delete(&poll).Error; err != nil {
		c.JSON(500, Response{Code: 500, Message: "删除失败"})
		return
	}

	c.JSON(200, Response{Code: 0, Message: "删除成功"})
}

// getPollResults 获取投票结果（仅主人）
func getPollResults(c *gin.Context) {
	id := c.Param("id")
	userID := c.GetUint("user_id")
	userRole := c.GetString("role")

	var poll Poll
	if err := db.First(&poll, id).Error; err != nil {
		c.JSON(404, Response{Code: 404, Message: "投票不存在"})
		return
	}

	// 只有主人或管理员可以查看
	if poll.OwnerID != userID && userRole != "admin" {
		c.JSON(403, Response{Code: 403, Message: "权限不足"})
		return
	}

	if err := db.Preload("Options").First(&poll, id).Error; err != nil {
		c.JSON(500, Response{Code: 500, Message: "获取结果失败"})
		return
	}

	c.JSON(200, Response{Code: 0, Message: "ok", Data: poll})
}

// getPollRecords 获取投票记录（仅主人）
func getPollRecords(c *gin.Context) {
	id := c.Param("id")
	userID := c.GetUint("user_id")
	userRole := c.GetString("role")

	var poll Poll
	if err := db.First(&poll, id).Error; err != nil {
		c.JSON(404, Response{Code: 404, Message: "投票不存在"})
		return
	}

	// 只有主人或管理员可以查看
	if poll.OwnerID != userID && userRole != "admin" {
		c.JSON(403, Response{Code: 403, Message: "权限不足"})
		return
	}

	var records []VoteRecord
	if err := db.Where("poll_id = ?", id).Preload("User").Find(&records).Error; err != nil {
		c.JSON(500, Response{Code: 500, Message: "获取记录失败"})
		return
	}

	c.JSON(200, Response{Code: 0, Message: "ok", Data: records})
}

// ============= 管理员相关 =============

// getStats 获取统计数据
func getStats(c *gin.Context) {
	var pollCount, userCount, voteCount int64

	db.Model(&Poll{}).Count(&pollCount)
	db.Model(&User{}).Count(&userCount)
	db.Model(&VoteRecord{}).Count(&voteCount)

	c.JSON(200, Response{
		Code:    0,
		Message: "ok",
		Data: gin.H{
			"poll_count":  pollCount,
			"user_count":  userCount,
			"vote_count":  voteCount,
		},
	})
}

// getUsers 获取所有用户列表
func getUsers(c *gin.Context) {
	var users []User
	if err := db.Find(&users).Error; err != nil {
		c.JSON(500, Response{Code: 500, Message: "获取用户列表失败"})
		return
	}

	c.JSON(200, Response{Code: 0, Message: "ok", Data: users})
}

// deleteUser 删除用户
func deleteUser(c *gin.Context) {
	id := c.Param("id")

	var user User
	if err := db.First(&user, id).Error; err != nil {
		c.JSON(404, Response{Code: 404, Message: "用户不存在"})
		return
	}

	// 不能删除自己
	currentUserID := c.GetUint("user_id")
	if user.ID == currentUserID {
		c.JSON(400, Response{Code: 400, Message: "不能删除自己"})
		return
	}

	if err := db.Delete(&user).Error; err != nil {
		c.JSON(500, Response{Code: 500, Message: "删除失败"})
		return
	}

	c.JSON(200, Response{Code: 0, Message: "删除成功"})
}

// deleteAllPolls 删除所有投票
func deleteAllPolls(c *gin.Context) {
	if err := db.Where("1 = 1").Delete(&Poll{}).Error; err != nil {
		c.JSON(500, Response{Code: 500, Message: "删除失败"})
		return
	}

	c.JSON(200, Response{Code: 0, Message: "删除成功"})
}
