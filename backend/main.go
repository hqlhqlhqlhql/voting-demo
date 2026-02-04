package main

import (
	"github.com/gin-gonic/gin"
	"github.com/gin-contrib/cors"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"os"
)

var db *gorm.DB

// Poll 投票表
type Poll struct {
	ID      uint        `json:"id" gorm:"primaryKey"`
	Title   string      `json:"title" gorm:"not null"`
	Options []PollOption `json:"options" gorm:"foreignKey:PollID;constraint:OnDelete:CASCADE"`
}

// PollOption 投票选项表
type PollOption struct {
	ID        uint `json:"id" gorm:"primaryKey"`
	PollID    uint `json:"poll_id" gorm:"not null"`
	Content   string `json:"content" gorm:"not null"`
	VoteCount int    `json:"vote_count" gorm:"default:0"`
}

// VoteRequest 投票请求
type VoteRequest struct {
	Username string `json:"username" binding:"required"`
	OptionID uint   `json:"optionId" binding:"required"`
}

// CreatePollRequest 创建投票请求
type CreatePollRequest struct {
	Title   string   `json:"title" binding:"required"`
	Options []string `json:"options" binding:"required,min=2,max=4"`
}

// Response 统一响应格式
type Response struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Data    any    `json:"data,omitempty"`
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
	db.AutoMigrate(&Poll{}, &PollOption{})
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
		api.GET("/polls", getPolls)
		api.GET("/polls/:id", getPollDetail)
		api.POST("/polls", createPoll)
		api.POST("/polls/:id/vote", vote)
		api.DELETE("/polls/:id", deletePoll)
	}

	r.Run(":8080")
}

// getPolls 获取投票列表
func getPolls(c *gin.Context) {
	var polls []Poll
	if err := db.Preload("Options").Find(&polls).Error; err != nil {
		c.JSON(500, Response{Code: 500, Message: "获取投票列表失败"})
		return
	}
	c.JSON(200, Response{Code: 0, Message: "ok", Data: polls})
}

// getPollDetail 获取投票详情
func getPollDetail(c *gin.Context) {
	id := c.Param("id")
	var poll Poll
	if err := db.Preload("Options").First(&poll, id).Error; err != nil {
		c.JSON(404, Response{Code: 404, Message: "投票不存在"})
		return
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

	poll := Poll{
		Title: req.Title,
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
	var req VoteRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, Response{Code: 400, Message: "请求参数错误"})
		return
	}

	// 检查投票是否存在
	var poll Poll
	if err := db.First(&poll, id).Error; err != nil {
		c.JSON(404, Response{Code: 404, Message: "投票不存在"})
		return
	}

	// 检查选项是否存在并增加票数
	var option PollOption
	if err := db.Where("poll_id = ? AND id = ?", id, req.OptionID).First(&option).Error; err != nil {
		c.JSON(404, Response{Code: 404, Message: "选项不存在"})
		return
	}

	if err := db.Model(&option).Update("vote_count", option.VoteCount+1).Error; err != nil {
		c.JSON(500, Response{Code: 500, Message: "投票失败"})
		return
	}

	// 返回更新后的投票详情
	db.Preload("Options").First(&poll, id)
	c.JSON(200, Response{Code: 0, Message: "投票成功", Data: poll})
}

// deletePoll 删除投票
func deletePoll(c *gin.Context) {
	id := c.Param("id")
	if err := db.Delete(&Poll{}, id).Error; err != nil {
		c.JSON(500, Response{Code: 500, Message: "删除失败"})
		return
	}
	c.JSON(200, Response{Code: 0, Message: "删除成功"})
}
