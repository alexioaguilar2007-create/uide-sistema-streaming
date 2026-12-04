package sistema

import (
	"errors"
	"testing"
)

type memoria struct {
	estado Estado
	falla  bool
}

func (m *memoria) Cargar() (Estado, error) { return m.estado, nil }
func (m *memoria) Guardar(e Estado) error {
	if m.falla {
		return errors.New("fallo de disco")
	}
	m.estado = e
	return nil
}
func TestFlujoYValidaciones(t *testing.T) {
	m := &memoria{}
	s, _ := Nuevo(m)
	titulo := Titulo{id: "1", nombre: "Viaje", genero: "Aventura", anio: 2020, duracion: 90}
	if e := s.AgregarTitulo(titulo); e != nil {
		t.Fatal(e)
	}
	if s.AgregarTitulo(titulo) == nil {
		t.Fatal("permitió ID duplicado")
	}
	if len(s.Buscar("AVENTURA")) != 1 {
		t.Fatal("búsqueda falló")
	}
	if e := s.AgregarUsuario("u", "Alex"); e != nil {
		t.Fatal(e)
	}
	if e := s.Favorito("u", "1", true); e != nil {
		t.Fatal(e)
	}
	if s.Favorito("u", "1", true) == nil {
		t.Fatal("permitió favorito duplicado")
	}
	if e := s.Favorito("u", "1", false); e != nil {
		t.Fatal(e)
	}
	if e := s.Desactivar("1"); e != nil {
		t.Fatal(e)
	}
	if len(s.Buscar("")) != 0 {
		t.Fatal("mostró título inactivo")
	}
	if s.Favorito("u", "1", true) == nil {
		t.Fatal("aceptó título inactivo")
	}
}
func TestNoModificaSiFallaGuardado(t *testing.T) {
	m := &memoria{falla: true}
	s, _ := Nuevo(m)
	if s.AgregarUsuario("u", "Alex") == nil {
		t.Fatal("no detectó error")
	}
	if len(s.Usuarios()) != 0 {
		t.Fatal("cambió estado sin guardar")
	}
}

func TestEdicionYPersistencia(t *testing.T) {
	ruta := t.TempDir() + "/datos.json"
	repo := ArchivoJSON{Ruta: ruta}
	s, err := Nuevo(repo)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.AgregarTitulo(Titulo{id: "1", nombre: "Original", genero: "Drama", anio: 2023, duracion: 75}); err != nil {
		t.Fatal(err)
	}
	if err := s.EditarTitulo(Titulo{id: "1", nombre: "Editado", genero: "Drama", anio: 2024, duracion: 80}); err != nil {
		t.Fatal(err)
	}
	recargado, err := Nuevo(repo)
	if err != nil {
		t.Fatal(err)
	}
	hallados := recargado.Buscar("editado")
	if len(hallados) != 1 || hallados[0].anio != 2024 {
		t.Fatal("no se conservó la edición")
	}
	if err := recargado.EditarTitulo(Titulo{id: "no-existe", nombre: "X", genero: "Drama", anio: 2024, duracion: 80}); err == nil {
		t.Fatal("aceptó título inexistente")
	}
}

func TestSetterConservaValor(t *testing.T) {
	titulo, err := NuevoTitulo("1", "Viaje", "Drama", 2020, 90)
	if err != nil {
		t.Fatal(err)
	}
	if !errors.Is(titulo.SetDuracion(-1), ErrDatoInvalido) || titulo.GetDuracion() != 90 {
		t.Fatal("setter no conservó el valor")
	}
}
func TestIntegridadAlCargar(t *testing.T) {
	m := &memoria{estado: Estado{Usuarios: []Usuario{{id: "u", nombre: "Ana", favoritos: []string{"inexistente"}}}}}
	if _, err := Nuevo(m); !errors.Is(err, ErrDatoInvalido) {
		t.Fatal("aceptó referencia inválida", err)
	}
}
