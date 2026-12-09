package models

import (
	"errors"
	"fmt"
	"reflect"
	"strings"
	"time"

	"github.com/beego/beego/v2/client/orm"
)

type Torneo struct {
	Id                 int       `orm:"column(id_torneo);pk:auto"`
	IdTipoDeporte      int       `orm:"column(id_tipo_deporte)"`
	NombreTorneo       string    `orm:"column(nombre_torneo)"`
	FechaInicio        time.Time `orm:"column(fecha_inicio);type(date)"`
	FechaFin           time.Time `orm:"column(fecha_fin);type(date)"`
	Ubicacion          string    `orm:"column(ubicacion)"`
	Objetivo           string    `orm:"column(objetivo)"`
	FechaFase          string    `orm:"column(fecha_fase);null"`
	CantidadEquipo     int       `orm:"column(cantidad_equipo)"`
	IdUsuario          *int      `orm:"column(id_usuario);null"`
	IdImagen           *Imagen   `orm:"column(id_imagen);rel(fk)"`
	CantidadGrupos     int       `orm:"column(cantidadgrupos)"`
	IdTipoDistribucion int       `orm:"column(id_tipo_distribucion)"`
	Activo             bool      `orm:"column(activo);null"`
	FechaCreacion      time.Time `orm:"column(fecha_creacion);type(timestamp without time zone);null;auto_now_add"`
	FechaModificacion  time.Time `orm:"column(fecha_modificacion);type(timestamp without time zone);null;auto_now"`
}

func (t *Torneo) TableName() string {
	return "torneo"
}

func init() {
	orm.RegisterModel(new(Torneo))
}

// AddTorneo insert a new Torneo into database and returns
// last inserted Id on success.
func AddTorneo(m *Torneo) (id int64, err error) {
	o := orm.NewOrm()
	id, err = o.Insert(m)
	return
}

// GetTorneoById retrieves Torneo by Id. Returns error if
// Id doesn't exist
func GetTorneoById(id int) (v *Torneo, err error) {
    o := orm.NewOrm()
    v = &Torneo{}

    err = o.QueryTable(new(Torneo)).
        Filter("Id", id).
        RelatedSel("IdImagen").
        One(v)

    if err != nil {
        fmt.Println("ID solicitado:", id)
        fmt.Println("Error real al consultar torneo:", err)
        return nil, err
    }

    return v, nil
}

// GetAllTorneo retrieves all Torneo matches certain condition. Returns empty list if
// no records exist
func GetAllTorneo(query map[string]string, fields []string, sortby []string, order []string,
	offset int64, limit int64) (ml []interface{}, err error) {
	o := orm.NewOrm()
	qs := o.QueryTable(new(Torneo)).RelatedSel()
	// query k=v
	for k, v := range query {
		// rewrite dot-notation to Object__Attribute
		k = strings.Replace(k, ".", "__", -1)
		if strings.Contains(k, "isnull") {
			qs = qs.Filter(k, (v == "true" || v == "1"))
		} else {
			qs = qs.Filter(k, v)
		}
	}
	// order by:
	var sortFields []string
	if len(sortby) != 0 {
		if len(sortby) == len(order) {
			// 1) for each sort field, there is an associated order
			for i, v := range sortby {
				orderby := ""
				if order[i] == "desc" {
					orderby = "-" + v
				} else if order[i] == "asc" {
					orderby = v
				} else {
					return nil, errors.New("Error: Invalid order. Must be either [asc|desc]")
				}
				sortFields = append(sortFields, orderby)
			}
			qs = qs.OrderBy(sortFields...)
		} else if len(sortby) != len(order) && len(order) == 1 {
			// 2) there is exactly one order, all the sorted fields will be sorted by this order
			for _, v := range sortby {
				orderby := ""
				if order[0] == "desc" {
					orderby = "-" + v
				} else if order[0] == "asc" {
					orderby = v
				} else {
					return nil, errors.New("Error: Invalid order. Must be either [asc|desc]")
				}
				sortFields = append(sortFields, orderby)
			}
		} else if len(sortby) != len(order) && len(order) != 1 {
			return nil, errors.New("Error: 'sortby', 'order' sizes mismatch or 'order' size is not 1")
		}
	} else {
		if len(order) != 0 {
			return nil, errors.New("Error: unused 'order' fields")
		}
	}

	var l []Torneo
	qs = qs.OrderBy(sortFields...)
	if _, err = qs.Limit(limit, offset).All(&l, fields...); err == nil {
		if len(fields) == 0 {
			for _, v := range l {
				ml = append(ml, v)
			}
		} else {
			// trim unused fields
			for _, v := range l {
				m := make(map[string]interface{})
				val := reflect.ValueOf(v)
				for _, fname := range fields {
					m[fname] = val.FieldByName(fname).Interface()
				}
				ml = append(ml, m)
			}
		}
		return ml, nil
	}
	return nil, err
}

// UpdateTorneo updates Torneo by Id and returns error if
// the record to be updated doesn't exist
func UpdateTorneoById(m *Torneo) (err error) {
	o := orm.NewOrm()
	v := Torneo{Id: m.Id}
	// ascertain id exists in the database
	if err = o.Read(&v); err == nil {
		var num int64
		if num, err = o.Update(m); err == nil {
			fmt.Println("Number of records updated in database:", num)
		}
	}
	return
}

// DeleteTorneo deletes Torneo by Id and returns error if
// the record to be deleted doesn't exist
func DeleteTorneo(id int) (err error) {
	o := orm.NewOrm()
	v := Torneo{Id: id}
	// ascertain id exists in the database
	if err = o.Read(&v); err == nil {
		var num int64
		if num, err = o.Delete(&Torneo{Id: id}); err == nil {
			fmt.Println("Number of records deleted in database:", num)
		}
	}
	return
}
