package users_core

import (
	"context"
	"darkkevo-crud/src/shared/bcrypt"
	shared_errors "darkkevo-crud/src/shared/errors"
	entities_user "darkkevo-crud/src/userService/entities"
	drivens_port_users "darkkevo-crud/src/userService/ports/drivens"
	drivers_port_users "darkkevo-crud/src/userService/ports/drivers"
)

type UsersCore struct {
	repo drivens_port_users.ForUsersProcess
}

func NewUsersCore(repo drivens_port_users.ForUsersProcess) drivers_port_users.ForUsersPort {
	return &UsersCore{repo: repo}
}

// TDO HASHEO DE CLAVE
func (u *UsersCore) CrearUsuario(ctx context.Context, user entities_user.User) (entities_user.User, error) {
	sameMail, err := u.repo.FindByEmail(ctx, user.Correo)
	if err != nil {
		return entities_user.User{}, err
	}
	if sameMail.ID != 0 {
		return entities_user.User{}, shared_errors.ErrEmailAlreadyExists
	}

	hashedPassword, err := bcrypt.HashPassword(user.Clave)
	if err != nil {
		return entities_user.User{}, err
	}

	user.Clave = hashedPassword

	createdUser, err := u.repo.Save(ctx, user)
	if err != nil {
		return entities_user.User{}, err
	}
	return createdUser, nil
}

func (u *UsersCore) ListarUsuarios(ctx context.Context, page int, limit int) ([]entities_user.User, error) {
	users, err := u.repo.FindAll(ctx, page, limit)
	if err != nil {
		return nil, err
	}
	return users, nil
}

func (u *UsersCore) BuscarUsuario(ctx context.Context, id int) (entities_user.User, error) {
	user, err := u.repo.FindByID(ctx, id)
	if err != nil {
		return entities_user.User{}, shared_errors.ErrUserNotFound
	}
	if user.ID == 0 {
		return entities_user.User{}, shared_errors.ErrUserNotFound
	}
	return user, nil
}

func (u *UsersCore) EliminarUsuario(ctx context.Context, id int) error {

	exist, err := u.repo.FindByID(ctx, id)
	if err != nil {
		return err
	}

	if exist.ID == 0 {
		return shared_errors.ErrUserNotFound
	}

	err = u.repo.Delete(ctx, id)
	if err != nil {
		return err
	}
	return nil
}

func (u *UsersCore) ActualizarUsuario(ctx context.Context, user entities_user.User, id int) (entities_user.User, error) {

	exist, err := u.repo.FindByID(ctx, id)
	if err != nil {
		return entities_user.User{}, err
	}

	if exist.ID == 0 {
		return entities_user.User{}, shared_errors.ErrUserNotFound
	}

	sameMail, err := u.repo.FindByEmail(ctx, user.Correo)
	if err != nil {
		return entities_user.User{}, err
	}

	if sameMail.ID != 0 && sameMail.ID != id {
		return entities_user.User{}, shared_errors.ErrEmailAlreadyExists
	}

	if user.Clave != "" {
		hashed, err := bcrypt.HashPassword(user.Clave)
		if err != nil {
			return entities_user.User{}, err
		}
		user.Clave = hashed
	}

	updatedUser, err := u.repo.Update(ctx, user, id)
	if err != nil {
		return entities_user.User{}, err
	}
	return updatedUser, nil
}
