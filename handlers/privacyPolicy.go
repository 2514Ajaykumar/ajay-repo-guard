package handlers

import (
	"context"
	"net/http"

	"github.com/2514Ajaykumar/ajay-repo-guard/templates"
)

func PrivacyPolicy(w http.ResponseWriter, r *http.Request) {
	template := templates.PrivacyPolicy()
	template.Render(context.Background(), w)
}
