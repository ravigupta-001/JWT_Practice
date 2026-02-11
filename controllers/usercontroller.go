package controllers

import (
	"fmt"
	"jwt_practice/initializers"
	"jwt_practice/models"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v4"
	"golang.org/x/crypto/bcrypt"
)

func Signup(c *gin.Context) {
	// get the email password from req body
	var body struct {
		Email    string
		Password string
	}
	e := c.Bind(&body)
	if e != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "failed to read body",
		})
		return
	}

	//  hash the password
	hash, err := bcrypt.GenerateFromPassword([]byte(body.Password), 10)

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "failed to hash password ",
		})
		return
	}

	user := models.User{Email: body.Email, Password: string(hash)}

	result := initializers.DB.Create(&user)

	if result.Error != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "failed to crteate user ",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"msg": "User Registered Successfully",
	})
	return
}

func Login(c *gin.Context) {
	// request body struct
	var body struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}

	// parse JSON body
	if err := c.BindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "failed to read body",
		})
		return
	}

	// find user by email
	var user models.User
	result := initializers.DB.Where("email = ?", body.Email).First(&user)
	if result.Error != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "No record with this email",
		})
		return
	}

	// compare passwords
	err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(body.Password))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Password doesn't match",
		})
		return
	}

	// create JWT token
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"sub": user.ID,
		"exp": time.Now().Add(24 * time.Hour).Unix(), // 1 day expiry (better practice)
	})

	tokenString, err := token.SignedString([]byte("JWTSECRET"))
	if err != nil {
		fmt.Println("this is the error", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Error occurred while creating token",
		})
		return
	}

	// success response
	c.JSON(http.StatusOK, gin.H{
		"message": "User successfully logged in",
		"token":   tokenString,
	})
}
