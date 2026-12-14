package handler

import (
	"net/http"

	"github.com/cone-labs/turbo-12f/pkg/cloudapi"
)

func Handler(w http.ResponseWriter, r *http.Request) {
	cloudapi.Handler(w, r)
}
