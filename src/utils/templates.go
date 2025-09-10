package utils

import (
	"html/template"
	"net/http"
)

var templates *template.Template

// CarregarTemplates inicializa a variável com os templates da pasta views
func CarregarTemplates() {
	templates = template.Must(template.ParseGlob("views/*.html"))
}

// ExecutarTemplate renderiza uma página html na tela
func ExecutarTemplate(w http.ResponseWriter, templateName string, dados interface{}) {
	templates.ExecuteTemplate(w, templateName, dados)
}
