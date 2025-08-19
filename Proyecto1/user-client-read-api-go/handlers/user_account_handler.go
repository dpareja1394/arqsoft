package handlers

import (
	"github.com/gin-gonic/gin"
	"net/http"
	"strconv"
	"user-client-read-api-go/config"
	"user-client-read-api-go/repositories"
)

type UserAccountHandler struct {
	userAccountRepository repositories.UserAccountRepository
}

func NewUserAccountHandler() UserAccountHandler {
	database := config.DB
	return UserAccountHandler{
		userAccountRepository: repositories.NewUserAccountRepository(database),
	}
}

// GetUserClientAccounts maneja la obtención de todas las cuentas de usuario
func (h *UserAccountHandler) GetUserClientAccounts(c *gin.Context) {
	userAccounts, err := h.userAccountRepository.GetUserClientAccounts()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, userAccounts)
}

// GetUserAccountById maneja la obtención de una cuenta por ID
func (h *UserAccountHandler) GetUserAccountById(c *gin.Context) {
	id := c.Param("user-id")
	idUint, err := strconv.ParseUint(id, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID format"})
		return
	}
	userAccount, err := h.userAccountRepository.GetUserAccountById(uint(idUint))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, userAccount)
}

// GetUserAccountByEmail
func (h *UserAccountHandler) GetUserAccountByEmail(c *gin.Context) {
	email := c.Param("email")
	if email == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid email format"})
		return
	}
	userAccount, err := h.userAccountRepository.GetUserAccountByEmail(email)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, userAccount)
}
