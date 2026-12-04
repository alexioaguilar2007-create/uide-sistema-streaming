// Package sistema implementa las operaciones de StreamUIDE con datos ficticios.
package sistema

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// Estado contiene los datos serializables; se valida antes de modificar el estado.
type Estado struct {
	Titulos  []Titulo  `json:"titulos"`
	Usuarios []Usuario `json:"usuarios"`
}

// Repositorio permite cambiar la persistencia sin modificar las operaciones.
type Repositorio interface {
	Cargar() (Estado, error)
	Guardar(Estado) error
}
type ArchivoJSON struct{ Ruta string }

func (a ArchivoJSON) Cargar() (Estado, error) {
	var e Estado
	b, err := os.ReadFile(a.Ruta)
	if errors.Is(err, os.ErrNotExist) {
		return e, nil
	}
	if err != nil {
		return e, err
	}
	if err = json.Unmarshal(b, &e); err != nil {
		return e, fmt.Errorf("archivo de datos inválido: %w", err)
	}
	return e, nil
}
func (a ArchivoJSON) Guardar(e Estado) error {
	b, err := json.MarshalIndent(e, "", "  ")
	if err != nil {
		return err
	}
	// Primero escribimos en un archivo temporal para evitar dejar un JSON incompleto.
	f, err := os.CreateTemp(filepath.Dir(a.Ruta), ".streamuide-*.tmp")
	if err != nil {
		return err
	}
	nombre := f.Name()
	defer os.Remove(nombre)
	if _, err = f.Write(b); err != nil {
		f.Close()
		return err
	}
	if err = f.Close(); err != nil {
		return err
	}
	return os.Rename(nombre, a.Ruta)
}

type Sistema struct {
	datos Estado
	repo  Repositorio
}

func Nuevo(r Repositorio) (*Sistema, error) {
	e, err := r.Cargar()
	if err != nil {
		return nil, err
	}
	if err := validarEstado(e); err != nil {
		return nil, err
	}
	return &Sistema{datos: e, repo: r}, nil
}
func (s *Sistema) Titulos() []Titulo { return append([]Titulo(nil), s.datos.Titulos...) }
func (s *Sistema) Usuarios() []Usuario {
	b, _ := json.Marshal(s.datos.Usuarios)
	var copia []Usuario
	_ = json.Unmarshal(b, &copia)
	return copia
}
func (s *Sistema) guardar(copia Estado) error {
	if err := validarEstado(copia); err != nil {
		return err
	}
	if err := s.repo.Guardar(copia); err != nil {
		return fmt.Errorf("no se guardaron los cambios: %w", err)
	}
	s.datos = copia
	return nil
}
func (s *Sistema) copia() Estado {
	b, _ := json.Marshal(s.datos)
	var c Estado
	_ = json.Unmarshal(b, &c)
	return c
}
func (s *Sistema) AgregarTitulo(t Titulo) error {
	t.id = strings.TrimSpace(t.id)
	t.nombre = strings.TrimSpace(t.nombre)
	t.genero = strings.TrimSpace(t.genero)
	if t.id == "" || t.nombre == "" || t.genero == "" || t.anio < 1888 || t.anio > 2100 || t.duracion <= 0 {
		return errors.New("datos del título inválidos")
	}
	c := s.copia()
	for _, v := range c.Titulos {
		if v.id == t.id {
			return ErrDuplicado
		}
	}
	t.activo = true
	c.Titulos = append(c.Titulos, t)
	return s.guardar(c)
}
func (s *Sistema) AgregarUsuario(id, nombre string) error {
	id = strings.TrimSpace(id)
	nombre = strings.TrimSpace(nombre)
	if id == "" || nombre == "" {
		return errors.New("ID y nombre son obligatorios")
	}
	c := s.copia()
	for _, u := range c.Usuarios {
		if u.id == id {
			return ErrDuplicado
		}
	}
	c.Usuarios = append(c.Usuarios, Usuario{id: id, nombre: nombre})
	return s.guardar(c)
}
func (s *Sistema) Buscar(q string) []Titulo {
	var out []Titulo
	q = strings.ToLower(strings.TrimSpace(q))
	for _, v := range s.datos.Titulos {
		if v.activo && (strings.Contains(strings.ToLower(v.nombre), q) || strings.Contains(strings.ToLower(v.genero), q)) {
			out = append(out, v)
		}
	}
	return out
}

// EditarTitulo actualiza los datos de un título existente sin cambiar su identidad.
func (s *Sistema) EditarTitulo(t Titulo) error {
	t.nombre = strings.TrimSpace(t.nombre)
	t.genero = strings.TrimSpace(t.genero)
	if t.nombre == "" || t.genero == "" || t.anio < 1888 || t.anio > 2100 || t.duracion <= 0 {
		return errors.New("datos del título inválidos")
	}
	c := s.copia()
	for i, anterior := range c.Titulos {
		if anterior.id == t.id {
			t.activo = anterior.activo
			c.Titulos[i] = t
			return s.guardar(c)
		}
	}
	return errors.New("título no encontrado")
}
func (s *Sistema) Desactivar(id string) error {
	c := s.copia()
	for i, t := range c.Titulos {
		if t.id == id {
			c.Titulos[i].activo = false
			return s.guardar(c)
		}
	}
	return errors.New("título no encontrado")
}
func (s *Sistema) Favorito(usuario, titulo string, agregar bool) error {
	c := s.copia()
	ui := -1
	for i, u := range c.Usuarios {
		if u.id == usuario {
			ui = i
			break
		}
	}
	if ui < 0 {
		return errors.New("usuario no encontrado")
	}
	if agregar {
		encontrado := false
		for _, t := range c.Titulos {
			if t.id == titulo && t.activo {
				encontrado = true
			}
		}
		if !encontrado {
			return errors.New("título activo no encontrado")
		}
	}
	for i, id := range c.Usuarios[ui].favoritos {
		if id == titulo {
			if agregar {
				return ErrDuplicado
			}
			c.Usuarios[ui].favoritos = append(c.Usuarios[ui].favoritos[:i], c.Usuarios[ui].favoritos[i+1:]...)
			return s.guardar(c)
		}
	}
	if !agregar {
		return errors.New("favorito no encontrado")
	}
	c.Usuarios[ui].favoritos = append(c.Usuarios[ui].favoritos, titulo)
	return s.guardar(c)
}
