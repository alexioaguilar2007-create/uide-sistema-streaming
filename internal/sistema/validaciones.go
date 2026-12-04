package sistema

import "fmt"

// validarEstado usa mapas para comprobar unicidad y referencias antes de guardar o cargar.
func validarEstado(e Estado) error {
	titulos := make(map[string]bool)
	usuarios := make(map[string]bool)
	for _, t := range e.Titulos {
		if _, err := NuevoTitulo(t.id, t.nombre, t.genero, t.anio, t.duracion); err != nil {
			return fmt.Errorf("título %s: %w", t.id, err)
		}
		if titulos[t.id] {
			return fmt.Errorf("título %s: %w", t.id, ErrDuplicado)
		}
		titulos[t.id] = true
	}
	for _, u := range e.Usuarios {
		if u.id == "" || u.nombre == "" {
			return ErrDatoInvalido
		}
		if usuarios[u.id] {
			return fmt.Errorf("usuario %s: %w", u.id, ErrDuplicado)
		}
		usuarios[u.id] = true
		vistos := make(map[string]bool)
		for _, id := range u.favoritos {
			if !titulos[id] {
				return fmt.Errorf("favorito %s sin título: %w", id, ErrDatoInvalido)
			}
			if vistos[id] {
				return fmt.Errorf("favorito %s: %w", id, ErrDuplicado)
			}
			vistos[id] = true
		}
	}
	return nil
}
