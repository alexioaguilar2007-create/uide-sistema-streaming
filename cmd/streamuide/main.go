package main

import (
	"bufio"
	"fmt"
	"github.com/alexioaguilar2007-create/uide-sistema-streaming/internal/sistema"
	"os"
	"strconv"
	"strings"
)

func main() {
	s, err := sistema.Nuevo(sistema.ArchivoJSON{Ruta: "streamuide.json"})
	if err != nil {
		fmt.Fprintln(os.Stderr, "Error al cargar:", err)
		return
	}
	in := bufio.NewReader(os.Stdin)
	leer := func(msg string) string {
		fmt.Print(msg)
		v, e := in.ReadString('\n')
		if e != nil && len(v) == 0 {
			fmt.Println()
			os.Exit(0)
		}
		return strings.TrimSpace(v)
	}
	for {
		fmt.Println("\nSTREAMUIDE | 1. Catálogo  2. Buscar  3. Registrar título  4. Desactivar título\n5. Registrar usuario  6. Ver usuarios  7. Añadir favorito  8. Quitar favorito  9. Editar título  0. Salir")
		op := leer("Opción: ")
		var e error
		switch op {
		case "1", "2":
			q := ""
			if op == "2" {
				q = leer("Nombre o género: ")
			}
			items := s.Buscar(q)
			if len(items) == 0 {
				fmt.Println("Sin resultados")
			}
			for _, t := range items {
				fmt.Printf("%s | %s | %s | %d | %d min\n", t.GetID(), t.GetNombre(), t.GetGenero(), t.GetAnio(), t.GetDuracion())
			}
		case "3":
			id, nombre, genero := leer("ID: "), leer("Nombre: "), leer("Género: ")
			a, err1 := strconv.Atoi(leer("Año: "))
			d, err2 := strconv.Atoi(leer("Duración en minutos: "))
			if err1 != nil || err2 != nil {
				e = fmt.Errorf("año y duración deben ser números")
			} else {
				t, err := sistema.NuevoTitulo(id, nombre, genero, a, d)
				if err != nil {
					e = err
				} else {
					e = s.AgregarTitulo(t)
				}
			}
		case "9":
			id, nombre, genero := leer("ID existente: "), leer("Nombre: "), leer("Género: ")
			a, err1 := strconv.Atoi(leer("Año: "))
			d, err2 := strconv.Atoi(leer("Duración en minutos: "))
			if err1 != nil || err2 != nil {
				e = fmt.Errorf("año y duración deben ser números")
			} else {
				t, err := sistema.NuevoTitulo(id, nombre, genero, a, d)
				if err != nil {
					e = err
				} else {
					e = s.EditarTitulo(t)
				}
			}
		case "4":
			e = s.Desactivar(leer("ID del título: "))
		case "5":
			id := leer("ID: ")
			nombre := leer("Nombre ficticio: ")
			e = s.AgregarUsuario(id, nombre)
		case "6":
			for _, u := range s.Usuarios() {
				fmt.Printf("%s | %s | favoritos: %v\n", u.GetID(), u.GetNombre(), u.GetFavoritos())
			}
		case "7", "8":
			u := leer("ID de usuario: ")
			t := leer("ID de título: ")
			e = s.Favorito(u, t, op == "7")
		case "0":
			fmt.Println("Hasta pronto")
			return
		default:
			fmt.Println("Opción inválida")
			continue
		}
		if e != nil {
			fmt.Println("Error:", e)
		} else if op >= "3" && op != "6" {
			fmt.Println("Operación completada")
		}
	}
}
