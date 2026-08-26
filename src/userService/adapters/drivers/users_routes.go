package user_routes

import (
	shared_errors "darkkevo-crud/src/shared/errors"
	entities_user "darkkevo-crud/src/userService/entities"
	drivers_port_users "darkkevo-crud/src/userService/ports/drivers"
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type CreateUserDTO struct {
	Nombre   string `json:"nombre" binding:"required"`
	Apellido string `json:"apellido" binding:"required"`
	Correo   string `json:"correo" binding:"required,email"`
	Clave    string `json:"clave" binding:"required,min=6"`
	Rol      string `json:"rol" binding:"omitempty"`
}

type UpdateUserDTO struct {
	Nombre   string `json:"nombre" binding:"omitempty"`
	Apellido string `json:"apellido" binding:"omitempty"`
	Correo   string `json:"correo" binding:"omitempty,email"`
	Clave    string `json:"clave" binding:"omitempty,min=6"`
	Rol      string `json:"rol" binding:"omitempty"`
}

type UserHandler struct {
	service drivers_port_users.ForUsersPort
}

func NewUserHandler(service drivers_port_users.ForUsersPort) *UserHandler {
	return &UserHandler{
		service: service,
	}
}

func (h *UserHandler) RegisterRoutes(rg *gin.RouterGroup) {
	rg.POST("/users", h.CreateUser)
	rg.GET("/users", h.ListarUsuarios)
	rg.GET("/users/:id", h.BuscarUsuario)
	rg.PUT("/users/:id", h.ActualizarUsuario)
	rg.DELETE("/users/:id", h.EliminarUsuario)
}

func (h *UserHandler) CreateUser(c *gin.Context) {
	var req CreateUserDTO
	err := c.ShouldBindJSON(&req)
	if err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	userEntity := entities_user.User{
		Nombre:   req.Nombre,
		Apellido: req.Apellido,
		Correo:   req.Correo,
		Clave:    req.Clave,
		Rol:      req.Rol,
	}

	createdUser, err := h.service.CrearUsuario(c.Request.Context(), userEntity)
	if err != nil {
		if errors.Is(err, shared_errors.ErrEmailAlreadyExists) {
			c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Error interno del servidor",
		})
		return
	}
	c.JSON(http.StatusCreated, gin.H{
		"data": createdUser,
	})
}

func (h *UserHandler) ListarUsuarios(c *gin.Context) {
	pageStr := c.DefaultQuery("page", "1")
	limitStr := c.DefaultQuery("limit", "10")

	pageInt, err := strconv.Atoi(pageStr)
	if err != nil {
		pageInt = 1
	}
	limitInt, err := strconv.Atoi(limitStr)
	if err != nil {
		limitInt = 10
	}

	users, err := h.service.ListarUsuarios(c.Request.Context(), pageInt, limitInt)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": users})
}

func (h *UserHandler) BuscarUsuario(c *gin.Context) {
	id := c.Param("id")

	idInt, err := strconv.Atoi(id)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID inválido"})
		return
	}

	user, err := h.service.BuscarUsuario(c.Request.Context(), idInt)
	if err != nil {
		if errors.Is(err, shared_errors.ErrUserNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error interno del servidor"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": user})
}

func (h *UserHandler) ActualizarUsuario(c *gin.Context) {
	id := c.Param("id")

	idInt, err := strconv.Atoi(id)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID inválido"})
		return
	}

	var editUser UpdateUserDTO
	err = c.ShouldBindJSON(&editUser)
	if err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	userEntity := entities_user.User{
		Nombre:   editUser.Nombre,
		Apellido: editUser.Apellido,
		Correo:   editUser.Correo,
		Clave:    editUser.Clave,
		Rol:      editUser.Rol,
	}

	user, err := h.service.ActualizarUsuario(c.Request.Context(), userEntity, idInt)
	if err != nil {
		if errors.Is(err, shared_errors.ErrUserNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
			return
		} else if errors.Is(err, shared_errors.ErrEmailAlreadyExists) {
			c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error interno del servidor"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": user})
}

func (h *UserHandler) EliminarUsuario(c *gin.Context) {
	id := c.Param("id")

	idInt, err := strconv.Atoi(id)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID invalido"})
		return
	}

	err = h.service.EliminarUsuario(c.Request.Context(), idInt)
	if err != nil {
		if errors.Is(err, shared_errors.ErrUserNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "Usuario no encontrado"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error interno del servidor"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": "Usuario eliminado"})
}
