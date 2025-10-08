package main

import (
	"net/http"
	"pam-vault/vault"

	"github.com/gin-gonic/gin"
)

func main() {
	r := gin.Default()

	// Root route
	r.GET("/", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"message": "PAM Credential Vault API running"})
	})

	// Store credential
	r.POST("/store", func(c *gin.Context) {
		var cred vault.Credential
		if err := c.BindJSON(&cred); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		if err := vault.AddCredential(cred); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusOK, gin.H{"message": "Credential stored securely"})
	})

	// Get credential by ID
	r.GET("/get/:id", func(c *gin.Context) {
		id := c.Param("id")
		cred, err := vault.GetCredential(id)
		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, cred)
	})

	r.Run(":8080")
}
