package users_repository

import (
	"context"
	entities_user "darkkevo-crud/src/userService/entities"
	drivens_port_users "darkkevo-crud/src/userService/ports/drivens"

	"gorm.io/gorm"
)

type UserGORM struct {
	ID       int    `gorm:"primaryKey;autoIncrement;autoIncrementIncrement:1"`
	Nombre   string `gorm:"not null;size:30;"`
	Apellido string `gorm:"not null;size:30;"`
	Correo   string `gorm:"not null;size:90;uniqueIndex"`
	Clave    string `gorm:"not null;size:255;"`
	Rol      string `gorm:"not null;size:30;default:'user'"`
}

type GormRepository struct {
	db *gorm.DB
}

func NewGormUserRepository(db *gorm.DB) drivens_port_users.ForUsersProcess {
	return &GormRepository{db: db}
}

func (r *GormRepository) Save(ctx context.Context, user entities_user.User) (entities_user.User, error) {
	UserModel := UserGORM{
		Nombre:   user.Nombre,
		Apellido: user.Apellido,
		Correo:   user.Correo,
		Clave:    user.Clave,
		Rol:      user.Rol,
	}
	err := r.db.WithContext(ctx).Create(&UserModel).Error
	if err != nil {
		return entities_user.User{}, err
	}
	user.ID = UserModel.ID
	return user, nil
}

func (r *GormRepository) FindAll(ctx context.Context, page int, limit int) ([]entities_user.User, error) {
	var users []UserGORM
	err := r.db.WithContext(ctx).Limit(limit).Offset((page - 1) * limit).Find(&users).Error

	//En Go, cuando hay un error y la función devuelve un slice, se retorna `nil` como slice vacío y la variable `err`:
	if err != nil {
		return nil, err
	}

	var usersArray []entities_user.User
	for _, user := range users {
		usersArray = append(usersArray, entities_user.User{
			ID:       user.ID,
			Nombre:   user.Nombre,
			Apellido: user.Apellido,
			Correo:   user.Correo,
			Clave:    user.Clave,
			Rol:      user.Rol,
		})
	}

	return usersArray, nil
}

func (r *GormRepository) FindByID(ctx context.Context, id int) (entities_user.User, error) {
	var user UserGORM
	err := r.db.WithContext(ctx).First(&user, id).Error
	if err != nil {
		return entities_user.User{}, err
	}
	FoundUser := entities_user.User{
		ID:       user.ID,
		Nombre:   user.Nombre,
		Apellido: user.Apellido,
		Correo:   user.Correo,
		Clave:    user.Clave,
		Rol:      user.Rol,
	}
	return FoundUser, nil
}

func (r *GormRepository) FindByEmail(ctx context.Context, email string) (entities_user.User, error) {
	var user UserGORM
	err := r.db.WithContext(ctx).Where("correo = ?", email).First(&user).Error
	if err != err {
		return entities_user.User{}, err
	}
	FoundUser := entities_user.User{
		ID:       user.ID,
		Nombre:   user.Nombre,
		Apellido: user.Apellido,
		Correo:   user.Correo,
		Clave:    user.Clave,
		Rol:      user.Rol,
	}
	return FoundUser, nil
}

func (r *GormRepository) Delete(ctx context.Context, id int) error {
	err := r.db.WithContext(ctx).Delete(&UserGORM{}, id).Error
	if err != nil {
		return err
	}
	return nil
}

//1. El comportamiento por defecto de GORM con Structs (¡Magia automática!)

//Cuando le pasás un **struct** a `.Updates(userModel)`:
//* **GORM ignora automáticamente los campos que estén vacíos (Zero Values).**
//* Es decir: si el usuario solo mandó `Nombre: "Carlos"` y todos los demás campos están vacíos (`""`), GORM genera este SQL:
//```sql
//UPDATE users SET nombre = 'Carlos' WHERE id = 5;
//¡No te pisa el apellido, ni el correo, ni la clave porque están vacíos en el /////struct!

func (r *GormRepository) Update(ctx context.Context, user entities_user.User, id int) (entities_user.User, error) {
	UserModel := UserGORM{
		Nombre:   user.Nombre,
		Apellido: user.Apellido,
		Correo:   user.Correo,
		Clave:    user.Clave,
		Rol:      user.Rol,
	}
	err := r.db.WithContext(ctx).Model(&UserGORM{}).Where("id = ?", id).Updates(UserModel).Error
	if err != nil {
		return entities_user.User{}, err
	}
	return user, nil
}
