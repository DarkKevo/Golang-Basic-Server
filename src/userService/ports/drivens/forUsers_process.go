package drivens_port_users

import (
	"context"
	entities_user "darkkevo-crud/src/userService/entities"
)

type ForUsersProcess interface {
	Save(ctx context.Context, user entities_user.User) (entities_user.User, error)
	FindAll(ctx context.Context, page int, limit int) ([]entities_user.User, error)
	FindByID(ctx context.Context, id int) (entities_user.User, error)
	Delete(ctx context.Context, id int) error
	Update(ctx context.Context, user entities_user.User, id int) (entities_user.User, error)
	FindByEmail(ctx context.Context, email string) (entities_user.User, error)
}
