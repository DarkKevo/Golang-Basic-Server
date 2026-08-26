package drivers_port_users

import (
	"context"
	entities_user "darkkevo-crud/src/userService/entities"
)

type ForUsersPort interface {
	CrearUsuario(ctx context.Context, user entities_user.User) (entities_user.User, error)
	ListarUsuarios(ctx context.Context, page int, limit int) ([]entities_user.User, error)
	BuscarUsuario(ctx context.Context, id int) (entities_user.User, error)
	EliminarUsuario(ctx context.Context, id int) error
	ActualizarUsuario(ctx context.Context, user entities_user.User, id int) (entities_user.User, error)
}
