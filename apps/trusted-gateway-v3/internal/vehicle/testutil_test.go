package vehicle

import (
	"encoding/json"
	"net/http"
)

// decodeJSON decodes a request body into v (test helper).
func decodeJSON(r *http.Request, v any) error {
	defer r.Body.Close()
	return json.NewDecoder(r.Body).Decode(v)
}
