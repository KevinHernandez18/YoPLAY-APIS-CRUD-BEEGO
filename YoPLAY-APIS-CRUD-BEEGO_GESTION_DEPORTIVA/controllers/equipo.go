package controllers

import (
	"YOPLAY-APIS-CRUD-BEEGO_GESTION_DEPORTIVA/models"
	"encoding/json"
	"errors"
	"strconv"
	"strings"

	"github.com/beego/beego/v2/core/logs"
	beego "github.com/beego/beego/v2/server/web"
)

// EquipoController operations for Equipo
type EquipoController struct {
	beego.Controller
}

// URLMapping ...
func (c *EquipoController) URLMapping() {
	c.Mapping("Post", c.Post)
	c.Mapping("GetOne", c.GetOne)
	c.Mapping("GetAll", c.GetAll)
	c.Mapping("Put", c.Put)
	c.Mapping("Delete", c.Delete)
}

// Post ...
// @Title Post
// @Description create Equipo
// @Param	body		body 	models.Equipo	true		"body for Equipo content"
// @Success 201 {int} models.Equipo
// @Failure 403 body is empty
// @router / [post]
func (c *EquipoController) Post() {
	var v models.Equipo
	if err := json.Unmarshal(c.Ctx.Input.RequestBody, &v); err == nil {
		if v.IdUsuario <= 0 ||
			v.IdTorneo == nil ||
			v.IdTorneo.Id <= 0 ||
			strings.TrimSpace(v.NombreEquipo) == "" ||
			strings.TrimSpace(v.Region) == "" {
			c.Ctx.Output.SetStatus(400)
			c.Data["json"] = map[string]interface{}{
				"success": false,
				"status":  400,
				"message": "Los datos del equipo son incorrectos o incompletos",
			}

			c.ServeJSON()
			return
		}
		if _, err := models.AddEquipo(&v); err == nil {
			c.Ctx.Output.SetStatus(201)
			c.Data["json"] = map[string]interface{}{"success": true, "status": 201, "message": "Peticion existosa", "Data": v}
		} else {
			logs.Error(err)
			c.Data["json"] = map[string]interface{}{"success": false, "status": 500, "message": "Error en el servidor post: la solicitud tiene una llave duplicada en cliente pkey"}
		}
	} else {
		c.Ctx.Output.SetStatus(400)
		c.Data["json"] = map[string]interface{}{
			"success": false,
			"status":  400,
			"message": "No fue posible leer la solicitud"}
	}
	c.ServeJSON()
}

// GetOne ...
// @Title Get One
// @Description get Equipo by id
// @Param	id		path 	string	true		"The key for staticblock"
// @Success 200 {object} models.Equipo
// @Failure 403 :id is empty
// @router /:id [get]
func (c *EquipoController) GetOne() {
	idStr := c.Ctx.Input.Param(":id")
	id, _ := strconv.Atoi(idStr)
	v, err := models.GetEquipoById(id)
	if err != nil {
		logs.Error(err)
		c.Data["json"] = map[string]interface{}{"success": true, "status": 400, "message": "Error en el servidor GetOne: la solicitud contiene un paramentro incorrecto o no existe ningu registro"}
	} else {
		c.Data["json"] = map[string]interface{}{"success": true, "status": 200, "message": "Peticion existosa", "Data": v}
	}
	c.ServeJSON()
}

// GetAll ...
// @Title Get All
// @Description get Equipo
// @Param	query	query	string	false	"Filter. e.g. col1:v1,col2:v2 ..."
// @Param	fields	query	string	false	"Fields returned. e.g. col1,col2 ..."
// @Param	sortby	query	string	false	"Sorted-by fields. e.g. col1,col2 ..."
// @Param	order	query	string	false	"Order corresponding to each sortby field, if single value, apply to all sortby fields. e.g. desc,asc ..."
// @Param	limit	query	string	false	"Limit the size of result set. Must be an integer"
// @Param	offset	query	string	false	"Start position of result set. Must be an integer"
// @Success 200 {object} models.Equipo
// @Failure 403
// @router / [get]
func (c *EquipoController) GetAll() {
	var fields []string
	var sortby []string
	var order []string
	var query = make(map[string]string)
	var limit int64 = 10
	var offset int64

	// fields: col1,col2,entity.col3
	if v := c.GetString("fields"); v != "" {
		fields = strings.Split(v, ",")
	}
	// limit: 10 (default is 10)
	if v, err := c.GetInt64("limit"); err == nil {
		limit = v
	}
	// offset: 0 (default is 0)
	if v, err := c.GetInt64("offset"); err == nil {
		offset = v
	}
	// sortby: col1,col2
	if v := c.GetString("sortby"); v != "" {
		sortby = strings.Split(v, ",")
	}
	// order: desc,asc
	if v := c.GetString("order"); v != "" {
		order = strings.Split(v, ",")
	}
	// query: k:v,k:v
	if v := c.GetString("query"); v != "" {
		for _, cond := range strings.Split(v, ",") {
			kv := strings.SplitN(cond, ":", 2)
			if len(kv) != 2 {
				c.Data["json"] = errors.New("Error: invalid query key/value pair")
				c.ServeJSON()
				return
			}
			k, v := kv[0], kv[1]
			query[k] = v
		}
	}

	l, err := models.GetAllEquipo(query, fields, sortby, order, offset, limit)
	if err != nil {
		c.Data["json"] = err.Error()
	} else {
		if l == nil {
			c.Data["json"] = map[string]interface{}{"success": true, "status": 400, "message": "Error en el servidor GetOne: la solicitud contiene un paramentro  no existe ningun registro"}
		}
		c.Data["json"] = map[string]interface{}{"success": true, "status": 200, "message": "Peticion existosa", "Data": l}
	}
	c.ServeJSON()
}

// Put ...
// @Title Put
// @Description update the Equipo
// @Param	id		path 	string	true		"The id you want to update"
// @Param	body		body 	models.Equipo	true		"body for Equipo content"
// @Success 200 {object} models.Equipo
// @Failure 403 :id is not int
// @router /:id [put]
func (c *EquipoController) Put() {
	idStr := c.Ctx.Input.Param(":id")
	id, _ := strconv.Atoi(idStr)
	v := models.Equipo{Id: id}
	if err := json.Unmarshal(c.Ctx.Input.RequestBody, &v); err == nil {
		if err := models.UpdateEquipoById(&v); err == nil {
			c.Data["json"] = map[string]interface{}{"success": true, "status": 200, "message": "Peticion existosa", "Data": v}
		} else {
			c.Data["json"] = map[string]interface{}{"success": true, "status": 400, "message": "Error en el servidor PUT: la solicitud contiene un paramentro no existete en ningun registro"}
		}
	} else {
		c.Data["json"] = err.Error()
	}
	c.ServeJSON()
}

// Delete ...
// @Title Delete
// @Description delete the Equipo
// @Param	id		path 	string	true		"The id you want to delete"
// @Success 200 {string} delete success!
// @Failure 403 id is empty
// @router /:id [delete]
func (c *EquipoController) Delete() {
	idStr := c.Ctx.Input.Param(":id")
	id, err := strconv.Atoi(idStr)

	if err != nil || id <= 0 {
		c.Ctx.Output.SetStatus(400)
		c.Data["json"] = map[string]interface{}{
			"success": false,
			"status":  400,
			"message": "El identificador del equipo no es válido",
		}
		c.ServeJSON()
		return
	}
	if err := models.DeleteEquipo(id); err != nil {
		c.Ctx.Output.SetStatus(500)
		c.Data["json"] = map[string]interface{}{
			"success": false,
			"status":  500,
			"message": "No fue posible eliminar el equipo",
		}
		c.ServeJSON()
		return
	}

	c.Ctx.Output.SetStatus(200)
	c.Data["json"] = map[string]interface{}{
		"success": true, 
		"status": 200, 
		"message": "Equipo eliminado correctamente", 
		"Data": id,
	}

	c.ServeJSON()
}
