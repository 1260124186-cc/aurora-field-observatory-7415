package httpapi

import "errors"

var errMethod = errors.New("method is not allowed")
var errRoute = errors.New("route is not available")
