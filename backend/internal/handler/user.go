package handler

import (
	"fitnessapi/internal/config"
	"fitnessapi/internal/model"
	"fitnessapi/internal/service"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

func Login(cfg config.Config) gin.HandlerFunc {
	return func(c *gin.Context) {
		token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{"sub": "1", "exp": time.Now().Add(24 * time.Hour).Unix()})
		signed, err := token.SignedString([]byte(cfg.JWTSecret))
		if err != nil {
			c.Error(err)
			return
		}
		c.JSON(http.StatusOK, gin.H{"token": signed})
	}
}

type UserHandler struct{ svc service.UserService }

func NewUserHandler(svc service.UserService) UserHandler {
	return UserHandler{svc: svc}
}

func (h UserHandler) Get(c *gin.Context) {
	userID, _ := strconv.Atoi(c.DefaultQuery("user_id", "1"))
	user, err := h.svc.Find(uint(userID))
	if err != nil {
		c.Error(err)
		return
	}
	c.JSON(http.StatusOK, user)
}

func (h UserHandler) Update(c *gin.Context) {
	userID, _ := strconv.Atoi(c.DefaultQuery("user_id", "1"))
	user, err := h.svc.Find(uint(userID))
	if err != nil {
		c.Error(err)
		return
	}
	var req model.User
	if err := c.ShouldBindJSON(&req); err != nil {
		c.Error(err)
		return
	}
	user.Name = req.Name
	user.Age = req.Age
	user.FriendKey = req.FriendKey
	if err := h.svc.Update(&user); err != nil {
		c.Error(err)
		return
	}
	c.JSON(http.StatusOK, user)
}
