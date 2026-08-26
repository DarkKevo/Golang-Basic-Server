package main

import (
	users_repository "darkkevo-crud/src/userService/adapters/drivens"
	user_routes "darkkevo-crud/src/userService/adapters/drivers"
	users_core "darkkevo-crud/src/userService/app"
	"log"

	"github.com/gin-gonic/gin"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func main() {

	db, err := gorm.Open(sqlite.Open("app.db"), &gorm.Config{})
	if err != nil {
		log.Fatal("Error al conectar a la base de datos")
	}

	// GORM lee los tags de UserGORM y crea la tabla 'users' con sus columnas, índices y autoincrementales
	err = db.AutoMigrate(&users_repository.UserGORM{})
	if err != nil {
		log.Fatal("Error al migrar la tabla de usuarios: ", err)
	}

	// 1. Instanciás el Repositorio pasándole la conexión a la base de datos (db)
	userRepo := users_repository.NewGormUserRepository(db)

	// 2. Instanciás el Core pasándole el repositorio
	userCore := users_core.NewUsersCore(userRepo)

	// 3. Instanciás el Handler de Gin pasándole el Core
	userHandler := user_routes.NewUserHandler(userCore)

	// 4. Creás un grupo de rutas en Gin y registrás los endpoints

	s := gin.Default()

	api := s.Group("/api/v1")
	userHandler.RegisterRoutes(api)

	s.Run(":3000")
}
