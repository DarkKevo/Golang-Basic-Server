package shared_errors

import "errors"

var (
	ErrEmailAlreadyExists = errors.New("el correo ya se encuentra registrado")
	ErrUserNotFound       = errors.New("usuario no encontrado")
	ErrInvalidCredentials = errors.New("credenciales inválidas")
	ErrInvalidID          = errors.New("el id proporcionado no es válido")
)
