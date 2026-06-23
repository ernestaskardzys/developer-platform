package generator

// AppContext holds the data injected into all app skeleton templates.
type AppContext struct {
	AppName    string // e.g. "my-service"
	ModuleName string // Go module path, e.g. "github.com/acme/my-service"
	Port       int    // default HTTP port
}

func NewAppContext(appName string) AppContext {
	return AppContext{
		AppName:    appName,
		ModuleName: "github.com/your-org/" + appName,
		Port:       8080,
	}
}
