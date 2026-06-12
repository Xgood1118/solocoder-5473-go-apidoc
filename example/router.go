package example

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

type UserStatus string

const (
	UserStatusActive   UserStatus = "active"
	UserStatusInactive UserStatus = "inactive"
	UserStatusBanned   UserStatus = "banned"
)

type User struct {
	ID        int64     `json:"id" binding:"required"`
	Name      string    `json:"name" binding:"required,min=2,max=50"`
	Email     string    `json:"email" binding:"required,email"`
	Phone     string    `json:"phone" binding:"omitempty"`
	Age       int       `json:"age" binding:"omitempty,min=0,max=150"`
	Status    UserStatus `json:"status"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type CreateUserRequest struct {
	Name  string `json:"name" binding:"required,min=2,max=50"`
	Email string `json:"email" binding:"required,email"`
	Phone string `json:"phone" binding:"omitempty"`
	Age   int    `json:"age" binding:"omitempty,min=0,max=150"`
}

type UpdateUserRequest struct {
	Name  *string `json:"name" binding:"omitempty,min=2,max=50"`
	Email *string `json:"email" binding:"omitempty,email"`
	Phone *string `json:"phone" binding:"omitempty"`
	Age   *int    `json:"age" binding:"omitempty,min=0,max=150"`
}

type Pagination struct {
	Page     int `form:"page" binding:"min=1"`
	PageSize int `form:"page_size" binding:"min=1,max=100"`
}

type UserListResponse struct {
	Total int64  `json:"total"`
	List  []User `json:"list"`
	Page  int    `json:"page"`
	Size  int    `json:"size"`
}

type ErrorResponse struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

type OrderStatus string

const (
	OrderStatusPending OrderStatus = "pending"
	OrderStatusPaid    OrderStatus = "paid"
	OrderStatusShipped OrderStatus = "shipped"
	OrderStatusDone    OrderStatus = "done"
)

type Order struct {
	ID          int64       `json:"id"`
	UserID      int64       `json:"user_id"`
	ProductName string      `json:"product_name"`
	Amount      float64     `json:"amount"`
	Status      OrderStatus `json:"status"`
	CreatedAt   time.Time   `json:"created_at"`
}

func SetupRouter(r *gin.Engine) {
	r.POST("/users", CreateUser)
	r.GET("/users", ListUsers)
	r.GET("/users/:id", GetUser)
	r.PUT("/users/:id", UpdateUser)
	r.DELETE("/users/:id", DeleteUser)
	r.GET("/users/:id/orders", GetUserOrders)
}

// CreateUser 创建用户
// @Summary 创建新用户
// @Description 根据提供的信息创建一个新的用户账号
// @Tags 用户管理
// @Accept json
// @Produce json
// @Param user body CreateUserRequest true "用户信息"
// @Success 201 {object} User "创建成功的用户信息"
// @Failure 400 {object} ErrorResponse "请求参数错误"
// @Failure 500 {object} ErrorResponse "服务器内部错误"
// @Router /users [post]
func CreateUser(c *gin.Context) {
	var req CreateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Code:    400,
			Message: "Invalid request parameters",
		})
		return
	}

	user := User{
		ID:        1,
		Name:      req.Name,
		Email:     req.Email,
		Phone:     req.Phone,
		Age:       req.Age,
		Status:    UserStatusActive,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	c.JSON(http.StatusCreated, user)
}

// ListUsers 获取用户列表
// @Summary 获取用户列表
// @Description 分页获取所有用户信息
// @Tags 用户管理
// @Produce json
// @Param page query int false "页码，默认1"
// @Param page_size query int false "每页数量，默认10"
// @Param status query string false "用户状态过滤" Enums(active, inactive, banned)
// @Success 200 {object} UserListResponse "用户列表数据"
// @Failure 500 {object} ErrorResponse "服务器内部错误"
// @Router /users [get]
func ListUsers(c *gin.Context) {
	var p Pagination
	if err := c.ShouldBindQuery(&p); err != nil {
		p.Page = 1
		p.PageSize = 10
	}

	users := []User{
		{
			ID:        1,
			Name:      "张三",
			Email:     "zhangsan@example.com",
			Phone:     "13800138001",
			Age:       25,
			Status:    UserStatusActive,
			CreatedAt: time.Now().AddDate(0, 0, -7),
			UpdatedAt: time.Now(),
		},
		{
			ID:        2,
			Name:      "李四",
			Email:     "lisi@example.com",
			Phone:     "13800138002",
			Age:       30,
			Status:    UserStatusActive,
			CreatedAt: time.Now().AddDate(0, 0, -14),
			UpdatedAt: time.Now(),
		},
	}

	c.JSON(http.StatusOK, UserListResponse{
		Total: int64(len(users)),
		List:  users,
		Page:  p.Page,
		Size:  p.PageSize,
	})
}

// GetUser 获取用户详情
// @Summary 获取用户详情
// @Description 根据用户ID获取用户的详细信息
// @Tags 用户管理
// @Produce json
// @Param id path int true "用户ID"
// @Success 200 {object} User "用户详情"
// @Failure 404 {object} ErrorResponse "用户不存在"
// @Failure 500 {object} ErrorResponse "服务器内部错误"
// @Router /users/{id} [get]
func GetUser(c *gin.Context) {
	id := c.Param("id")

	user := User{
		ID:        1,
		Name:      "张三",
		Email:     "zhangsan@example.com",
		Phone:     "13800138001",
		Age:       25,
		Status:    UserStatusActive,
		CreatedAt: time.Now().AddDate(0, 0, -7),
		UpdatedAt: time.Now(),
	}

	_ = id
	c.JSON(http.StatusOK, user)
}

// UpdateUser 更新用户信息
// @Summary 更新用户信息
// @Description 根据用户ID更新用户信息
// @Tags 用户管理
// @Accept json
// @Produce json
// @Param id path int true "用户ID"
// @Param user body UpdateUserRequest true "更新的用户信息"
// @Success 200 {object} User "更新后的用户信息"
// @Failure 400 {object} ErrorResponse "请求参数错误"
// @Failure 404 {object} ErrorResponse "用户不存在"
// @Failure 500 {object} ErrorResponse "服务器内部错误"
// @Router /users/{id} [put]
func UpdateUser(c *gin.Context) {
	id := c.Param("id")

	var req UpdateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Code:    400,
			Message: "Invalid request parameters",
		})
		return
	}

	user := User{
		ID:        1,
		Name:      "张三",
		Email:     "zhangsan@example.com",
		Phone:     "13800138001",
		Age:       26,
		Status:    UserStatusActive,
		CreatedAt: time.Now().AddDate(0, 0, -7),
		UpdatedAt: time.Now(),
	}

	if req.Name != nil {
		user.Name = *req.Name
	}
	if req.Email != nil {
		user.Email = *req.Email
	}
	if req.Phone != nil {
		user.Phone = *req.Phone
	}
	if req.Age != nil {
		user.Age = *req.Age
	}

	_ = id
	c.JSON(http.StatusOK, user)
}

// DeleteUser 删除用户
// @Summary 删除用户
// @Description 根据用户ID删除用户
// @Tags 用户管理
// @Produce json
// @Param id path int true "用户ID"
// @Success 204 "删除成功"
// @Failure 404 {object} ErrorResponse "用户不存在"
// @Failure 500 {object} ErrorResponse "服务器内部错误"
// @Router /users/{id} [delete]
func DeleteUser(c *gin.Context) {
	id := c.Param("id")
	_ = id
	c.Status(http.StatusNoContent)
}

// GetUserOrders 获取用户订单列表
// @Summary 获取用户订单列表
// @Description 获取指定用户的所有订单
// @Tags 用户管理,订单管理
// @Produce json
// @Param id path int true "用户ID"
// @Success 200 {array} Order "订单列表"
// @Failure 500 {object} ErrorResponse "服务器内部错误"
// @Router /users/{id}/orders [get]
func GetUserOrders(c *gin.Context) {
	id := c.Param("id")

	orders := []Order{
		{
			ID:          1001,
			UserID:      1,
			ProductName: "商品A",
			Amount:      99.99,
			Status:      OrderStatusPaid,
			CreatedAt:   time.Now().AddDate(0, 0, -3),
		},
		{
			ID:          1002,
			UserID:      1,
			ProductName: "商品B",
			Amount:      199.99,
			Status:      OrderStatusShipped,
			CreatedAt:   time.Now().AddDate(0, 0, -1),
		},
	}

	_ = id
	c.JSON(http.StatusOK, orders)
}
