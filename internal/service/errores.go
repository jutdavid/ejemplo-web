package service

import "errors"

var (
	ErrNombreVacio           = errors.New("el campo nombre es obligatorio")
	ErrPrecioNegativo        = errors.New("el precio no puede ser negativo")
	ErrNoEncontrado          = errors.New("entidad no encontrada")
	ErrEmailEnUso            = errors.New("el email ya está registrado")
	ErrCredencialesInvalidas = errors.New("Email o contraseña incorrectos")
)
