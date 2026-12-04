package sistema

import (
	"encoding/json"
	"errors"
	"strings"
)

var ErrDuplicado = errors.New("identificador o favorito duplicado")
var ErrDatoInvalido = errors.New("dato inválido")

type Titulo struct {
	id, nombre, genero string
	anio, duracion     int
	activo             bool
}
type Usuario struct {
	id, nombre string
	favoritos  []string
}

func NuevoTitulo(id, nombre, genero string, anio, duracion int) (Titulo, error) {
	t := Titulo{id: strings.TrimSpace(id), activo: true}
	if t.id == "" {
		return Titulo{}, ErrDatoInvalido
	}
	if err := t.SetNombre(nombre); err != nil {
		return Titulo{}, err
	}
	if err := t.SetGenero(genero); err != nil {
		return Titulo{}, err
	}
	if err := t.SetAnio(anio); err != nil {
		return Titulo{}, err
	}
	if err := t.SetDuracion(duracion); err != nil {
		return Titulo{}, err
	}
	return t, nil
}
func (t Titulo) GetID() string     { return t.id }
func (t Titulo) GetNombre() string { return t.nombre }
func (t Titulo) GetGenero() string { return t.genero }
func (t Titulo) GetAnio() int      { return t.anio }
func (t Titulo) GetDuracion() int  { return t.duracion }
func (t Titulo) GetActivo() bool   { return t.activo }
func (t *Titulo) SetNombre(v string) error {
	v = strings.TrimSpace(v)
	if v == "" {
		return ErrDatoInvalido
	}
	t.nombre = v
	return nil
}
func (t *Titulo) SetGenero(v string) error {
	v = strings.TrimSpace(v)
	if v == "" {
		return ErrDatoInvalido
	}
	t.genero = v
	return nil
}
func (t *Titulo) SetAnio(v int) error {
	if v < 1888 || v > 2100 {
		return ErrDatoInvalido
	}
	t.anio = v
	return nil
}

// SetDuracion valida antes de modificar para conservar el valor anterior si falla.
func (t *Titulo) SetDuracion(v int) error {
	if v <= 0 {
		return ErrDatoInvalido
	}
	t.duracion = v
	return nil
}
func (u Usuario) GetID() string          { return u.id }
func (u Usuario) GetNombre() string      { return u.nombre }
func (u Usuario) GetFavoritos() []string { return append([]string(nil), u.favoritos...) }

// Los campos exportados de estos formatos permiten guardar JSON sin exponer las entidades.
type tituloJSON struct {
	ID       string `json:"id"`
	Nombre   string `json:"nombre"`
	Genero   string `json:"genero"`
	Anio     int    `json:"anio"`
	Duracion int    `json:"duracion"`
	Activo   bool   `json:"activo"`
}
type usuarioJSON struct {
	ID        string   `json:"id"`
	Nombre    string   `json:"nombre"`
	Favoritos []string `json:"favoritos"`
}

func (t Titulo) MarshalJSON() ([]byte, error) {
	return json.Marshal(tituloJSON{t.id, t.nombre, t.genero, t.anio, t.duracion, t.activo})
}
func (t *Titulo) UnmarshalJSON(b []byte) error {
	var v tituloJSON
	if err := json.Unmarshal(b, &v); err != nil {
		return err
	}
	n, err := NuevoTitulo(v.ID, v.Nombre, v.Genero, v.Anio, v.Duracion)
	if err != nil {
		return err
	}
	n.activo = v.Activo
	*t = n
	return nil
}
func (u Usuario) MarshalJSON() ([]byte, error) {
	return json.Marshal(usuarioJSON{u.id, u.nombre, u.favoritos})
}
func (u *Usuario) UnmarshalJSON(b []byte) error {
	var v usuarioJSON
	if err := json.Unmarshal(b, &v); err != nil {
		return err
	}
	if strings.TrimSpace(v.ID) == "" || strings.TrimSpace(v.Nombre) == "" {
		return ErrDatoInvalido
	}
	*u = Usuario{strings.TrimSpace(v.ID), strings.TrimSpace(v.Nombre), v.Favoritos}
	return nil
}
