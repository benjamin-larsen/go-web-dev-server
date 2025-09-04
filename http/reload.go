package http

var reloadEnabled bool = true;

func IsReloadEnabled() bool {
	return reloadEnabled;
}

func SetReloadEnabled(val bool) {
	reloadEnabled = val;
}