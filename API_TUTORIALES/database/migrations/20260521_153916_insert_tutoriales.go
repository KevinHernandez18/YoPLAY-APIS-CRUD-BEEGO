package main

import (
	"github.com/beego/beego/v2/client/orm/migration"
)

// DO NOT MODIFY
type InsertTutoriales_20260521_153916 struct {
	migration.Migration
}

// DO NOT MODIFY
func init() {
	m := &InsertTutoriales_20260521_153916{}
	m.Created = "20260521_153916"

	migration.Register("InsertTutoriales_20260521_153916", m)
}

// Run the migrations
func (m *InsertTutoriales_20260521_153916) Up() {
	m.SQL("INSERT INTO tutoriales.tutoriales (nombre_tutorial, link_tutorial, fecha_publicacion, descripcion, activo) VALUES ('Crear un torneo',       'https://youtu.be/03MhRRWYlNg', '2024-01-10', 'Guía paso a paso para crear y publicar un torneo en la plataforma.',      TRUE),('Registrar equipos',     'https://youtu.be/u9RiQswDNR4', '2024-02-05', 'Cómo registrar equipos, jugadores y asignar categorías.',                 TRUE), ('Registro de usuario', 'https://youtu.be/E8Q8kkGvHhk', '2024-03-12', 'Pasos para registrar un usuario en la plataforma.',     TRUE),") 
}

// Reverse the migrations
func (m *InsertTutoriales_20260521_153916) Down() {
	m.SQL("DELETE FROM tutoriales") 

}
