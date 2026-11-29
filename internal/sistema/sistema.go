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
type Titulo struct {
	ID       string `json:"id"`
	Nombre   string `json:"nombre"`
	Genero   string `json:"genero"`
	Anio     int    `json:"anio"`
	Duracion int    `json:"duracion"`
	Activo   bool   `json:"activo"`
}
type Usuario struct {
	ID        string   `json:"id"`
	Nombre    string   `json:"nombre"`
	Favoritos []string `json:"favoritos"`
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
	t.ID = strings.TrimSpace(t.ID)
	t.Nombre = strings.TrimSpace(t.Nombre)
	t.Genero = strings.TrimSpace(t.Genero)
	if t.ID == "" || t.Nombre == "" || t.Genero == "" || t.Anio < 1888 || t.Anio > 2100 || t.Duracion <= 0 {
		return errors.New("datos del título inválidos")
	}
	c := s.copia()
	for _, v := range c.Titulos {
		if v.ID == t.ID {
			return errors.New("el ID de título ya existe")
		}
	}
	t.Activo = true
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
		if u.ID == id {
			return errors.New("el ID de usuario ya existe")
		}
	}
	c.Usuarios = append(c.Usuarios, Usuario{ID: id, Nombre: nombre})
	return s.guardar(c)
}
func (s *Sistema) Buscar(q string) []Titulo {
	var out []Titulo
	q = strings.ToLower(strings.TrimSpace(q))
	for _, v := range s.datos.Titulos {
		if v.Activo && (strings.Contains(strings.ToLower(v.Nombre), q) || strings.Contains(strings.ToLower(v.Genero), q)) {
			out = append(out, v)
		}
	}
	return out
}

// EditarTitulo actualiza los datos de un título existente sin cambiar su identidad.
func (s *Sistema) EditarTitulo(t Titulo) error {
	t.Nombre = strings.TrimSpace(t.Nombre)
	t.Genero = strings.TrimSpace(t.Genero)
	if t.Nombre == "" || t.Genero == "" || t.Anio < 1888 || t.Anio > 2100 || t.Duracion <= 0 {
		return errors.New("datos del título inválidos")
	}
	c := s.copia()
	for i, anterior := range c.Titulos {
		if anterior.ID == t.ID {
			t.Activo = anterior.Activo
			c.Titulos[i] = t
			return s.guardar(c)
		}
	}
	return errors.New("título no encontrado")
}
func (s *Sistema) Desactivar(id string) error {
	c := s.copia()
	for i, t := range c.Titulos {
		if t.ID == id {
			c.Titulos[i].Activo = false
			return s.guardar(c)
		}
	}
	return errors.New("título no encontrado")
}
func (s *Sistema) Favorito(usuario, titulo string, agregar bool) error {
	c := s.copia()
	ui := -1
	for i, u := range c.Usuarios {
		if u.ID == usuario {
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
			if t.ID == titulo && t.Activo {
				encontrado = true
			}
		}
		if !encontrado {
			return errors.New("título activo no encontrado")
		}
	}
	for i, id := range c.Usuarios[ui].Favoritos {
		if id == titulo {
			if agregar {
				return errors.New("el favorito ya existe")
			}
			c.Usuarios[ui].Favoritos = append(c.Usuarios[ui].Favoritos[:i], c.Usuarios[ui].Favoritos[i+1:]...)
			return s.guardar(c)
		}
	}
	if !agregar {
		return errors.New("favorito no encontrado")
	}
	c.Usuarios[ui].Favoritos = append(c.Usuarios[ui].Favoritos, titulo)
	return s.guardar(c)
}
