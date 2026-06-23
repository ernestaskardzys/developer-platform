// Package catalog is the single source of truth for available infrastructure modules.
// To add a new module: (1) add an entry to Registry below, (2) create the OpenTofu
// module under infrastructure/modules/<name>/.
package catalog

import "fmt"

// Variable describes a configurable input for an infrastructure module.
type Variable struct {
	Name         string
	Description  string
	Default      string // empty string means no default (required)
	Secret       bool   // true → value comes from env var, not stored in values files
	LocalDefault string // fallback used in get_env() for staging-only secrets
	LocalOnly    bool   // true → only emitted in staging configs, not production
	BoolType     bool   // true → emit default value unquoted (for HCL booleans)
}

// Module describes an available infrastructure module.
type Module struct {
	Name                string
	Description         string
	TFModulePath        string     // relative path used for production configs
	StagingTFModulePath string     // if non-empty, staging configs use this path instead
	Variables           []Variable // inputs for production configs
	StagingVariables    []Variable // if non-nil, staging configs use these inputs instead
	LocalMode           bool       // true → staging config emits localstack locals + local_mode input
}

// Registry is the catalog of all available modules.
// Add new modules here; the CLI picks them up automatically.
var Registry = map[string]*Module{
	"redis": {
		Name:                "redis",
		Description:         "Redis cache (k8s Service in staging, ElastiCache in production)",
		TFModulePath:        "modules/redis",
		StagingTFModulePath: "modules/redis-k8s",
		Variables: []Variable{
			{Name: "node_type", Description: "ElastiCache node type", Default: "cache.t3.micro"},
			{Name: "num_cache_nodes", Description: "Number of cache nodes", Default: "1"},
			{Name: "engine_version", Description: "Redis engine version", Default: "7.0"},
			{Name: "auth_token", Description: "Redis auth token (min 16 chars)", Secret: true},
		},
		StagingVariables: []Variable{
			{Name: "namespace", Description: "Kubernetes namespace", Default: "staging"},
			{Name: "auth_token", Description: "Redis auth token", Secret: true, LocalDefault: "local-dev-only-1234"},
			{Name: "create_resources", Description: "Skip k8s resource creation (reuse shared platform Redis)", Default: "false", LocalOnly: true, BoolType: true},
		},
	},
	"postgres": {
		Name:         "postgres",
		Description:  "PostgreSQL database via AWS RDS",
		TFModulePath: "modules/postgres",
		LocalMode:    false,
		Variables: []Variable{
			{Name: "instance_class", Description: "RDS instance class", Default: "db.t3.micro"},
			{Name: "engine_version", Description: "PostgreSQL engine version", Default: "15.4"},
			{Name: "db_name", Description: "Name of the initial database"},
			{Name: "username", Description: "Master DB username", Default: "postgres"},
			{Name: "password", Description: "Master DB password", Secret: true},
			{Name: "allocated_storage", Description: "Allocated storage in GB", Default: "20"},
		},
	},
	"kafka": {
		Name:         "kafka",
		Description:  "Apache Kafka via AWS MSK",
		TFModulePath: "modules/kafka",
		LocalMode:    true,
		Variables: []Variable{
			{Name: "kafka_version", Description: "Apache Kafka version", Default: "3.5.1"},
			{Name: "broker_instance_type", Description: "MSK broker instance type", Default: "kafka.t3.small"},
			{Name: "number_of_broker_nodes", Description: "Number of broker nodes (multiple of AZ count)", Default: "2"},
			{Name: "ebs_volume_size", Description: "EBS volume size per broker in GB", Default: "20"},
			{Name: "local_container", Description: "Create Docker Kafka container (false = reuse shared platform instance)", Default: "false", LocalOnly: true},
		},
	},
	// Add new modules here. Follow the pattern above:
	// 1. Add entry to this map
	// 2. Create infrastructure/modules/<name>/ with main.tf, variables.tf, outputs.tf
	// 3. Create infrastructure/live/{staging,production}/<name>/terragrunt.hcl
}

// Get returns a module by name, or an error if not found.
func Get(name string) (*Module, error) {
	m, ok := Registry[name]
	if !ok {
		return nil, fmt.Errorf("unknown module %q — run `devctl infra list` to see available modules", name)
	}
	return m, nil
}

// List returns all registered module names in sorted order.
func List() []*Module {
	modules := make([]*Module, 0, len(Registry))
	for _, m := range Registry {
		modules = append(modules, m)
	}
	return modules
}
