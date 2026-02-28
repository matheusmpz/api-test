package controllers

import (
    "database/sql"
    "log"
    "net/http"

    "go-ping/models"

    "github.com/gin-gonic/gin"
    "golang.org/x/crypto/bcrypt"
)

type UserController struct {
    DB *sql.DB
}

func (ctrl *UserController) Login(ctx *gin.Context) {
    var user models.User

    if err := ctx.BindJSON(&user); err != nil {
        ctx.JSON(http.StatusBadRequest, gin.H{"error": "Dados inválidos"})
        return
    }

    if user.Email == "" || user.Password == "" {
        ctx.JSON(http.StatusBadRequest, gin.H{"error": "Email e senha são obrigatórios"})
        return
    }

    var storedPassword string
    err := ctrl.DB.QueryRow(
        "SELECT password FROM users WHERE email = $1",
        user.Email,
    ).Scan(&storedPassword)

    if err != nil {
        if err == sql.ErrNoRows {
            ctx.JSON(http.StatusUnauthorized, gin.H{"error": "Credenciais inválidas"})
        } else {
            log.Println("Erro no banco:", err)
            ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Erro no servidor"})
        }
        return
    }

    err = bcrypt.CompareHashAndPassword([]byte(storedPassword), []byte(user.Password))
    if err != nil {
        ctx.JSON(http.StatusUnauthorized, gin.H{"error": "Credenciais inválidas"})
        return
    }

    ctx.JSON(http.StatusOK, gin.H{"message": "Login realizado com sucesso"})
}