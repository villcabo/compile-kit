package config

// WorkspaceConfig is the root config (compile-kit.yml)
type WorkspaceConfig struct {
	Version    string                       `yaml:"version"    mapstructure:"version"`
	Settings   SettingsConfig               `yaml:"settings"   mapstructure:"settings"`
	Vars       map[string]string            `yaml:"vars"       mapstructure:"vars"`
	Registries map[string]RegistryEnvConfig `yaml:"registries" mapstructure:"registries"`
	Projects   []ProjectConfig              `yaml:"projects"   mapstructure:"projects" validate:"required,min=1,dive"`
}

// SettingsConfig holds global build settings.
type SettingsConfig struct {
	Parallel       bool   `yaml:"parallel"       mapstructure:"parallel"`
	MaxConcurrency int    `yaml:"maxConcurrency" mapstructure:"maxConcurrency"`
	FailFast       bool   `yaml:"failFast"       mapstructure:"failFast"`
	OutputFormat   string `yaml:"outputFormat"   mapstructure:"outputFormat" validate:"omitempty,oneof=text json"`
	CacheDir       string `yaml:"cacheDir"       mapstructure:"cacheDir"`
}

// RegistryEnvConfig holds registry configuration per environment.
type RegistryEnvConfig struct {
	URL         string             `yaml:"url"         mapstructure:"url"         validate:"required,url"`
	Tag         string             `yaml:"tag"         mapstructure:"tag"`
	Credentials *CredentialsConfig `yaml:"credentials" mapstructure:"credentials"`
	IsProd      bool               `yaml:"isProd"      mapstructure:"isProd"`
}

// CredentialsConfig holds references to environment variable names for credentials.
// These fields store ENV VAR NAMES, not the actual credential values.
type CredentialsConfig struct {
	UsernameEnv string `yaml:"username_env" mapstructure:"username_env"`
	PasswordEnv string `yaml:"password_env" mapstructure:"password_env"`
}

// ProjectConfig holds the configuration for a single project in the workspace.
type ProjectConfig struct {
	Name            string         `yaml:"name"             mapstructure:"name"             validate:"required"`
	Type            string         `yaml:"type"             mapstructure:"type"             validate:"required,oneof=gradle angular go node docker"`
	Path            string         `yaml:"path"             mapstructure:"path"             validate:"required"`
	Parallel        bool           `yaml:"parallel"         mapstructure:"parallel"`
	VersionOverride string         `yaml:"version_override" mapstructure:"version_override"`
	DependsOn       []string       `yaml:"dependsOn"        mapstructure:"dependsOn"`
	Output          string         `yaml:"output"           mapstructure:"output"`
	Hooks           HooksConfig    `yaml:"hooks"            mapstructure:"hooks"`
	Docker          *DockerConfig  `yaml:"docker,omitempty" mapstructure:"docker"`
	Gradle          *GradleConfig  `yaml:"gradle,omitempty" mapstructure:"gradle"`
	Angular         *AngularConfig `yaml:"angular,omitempty" mapstructure:"angular"`
	Go              *GoConfig      `yaml:"go,omitempty"     mapstructure:"go"`
	Node            *NodeConfig    `yaml:"node,omitempty"   mapstructure:"node"`
}

// HooksConfig holds shell commands to run at various lifecycle points.
type HooksConfig struct {
	Pre     []string `yaml:"pre"     mapstructure:"pre"`
	Post    []string `yaml:"post"    mapstructure:"post"`
	OnError []string `yaml:"onError" mapstructure:"onError"`
}

// DockerConfig holds Docker build configuration.
type DockerConfig struct {
	Image      string            `yaml:"image"      mapstructure:"image"`
	Dockerfile string            `yaml:"dockerfile" mapstructure:"dockerfile"`
	Context    string            `yaml:"context"    mapstructure:"context"`
	Target     string            `yaml:"target"     mapstructure:"target"`
	Platforms  []string          `yaml:"platforms"  mapstructure:"platforms"`
	BuildArgs  map[string]string `yaml:"buildArgs"  mapstructure:"buildArgs"`
	NoCache    bool              `yaml:"noCache"    mapstructure:"noCache"`
}

// GradleConfig holds Gradle-specific build configuration.
type GradleConfig struct {
	Task       string            `yaml:"task"       mapstructure:"task"`
	BuildTool  string            `yaml:"build_tool" mapstructure:"build_tool" validate:"omitempty,oneof=docker jib"`
	Wrapper    bool              `yaml:"wrapper"    mapstructure:"wrapper"`
	Flavor     string            `yaml:"flavor"     mapstructure:"flavor"`
	BuildType  string            `yaml:"buildType"  mapstructure:"buildType"`
	Properties map[string]string `yaml:"properties" mapstructure:"properties"`
	JVMArgs    []string          `yaml:"jvmArgs"    mapstructure:"jvmArgs"`
	Daemon     bool              `yaml:"daemon"     mapstructure:"daemon"`
}

// AngularConfig holds Angular-specific build configuration.
type AngularConfig struct {
	Configuration string `yaml:"configuration" mapstructure:"configuration"`
	OutputPath    string `yaml:"outputPath"    mapstructure:"outputPath"`
	Stats         bool   `yaml:"stats"         mapstructure:"stats"`
	SourceMap     bool   `yaml:"sourceMap"     mapstructure:"sourceMap"`
	Optimization  bool   `yaml:"optimization"  mapstructure:"optimization"`
	Budgets       bool   `yaml:"budgets"       mapstructure:"budgets"`
	BaseHref      string `yaml:"baseHref"      mapstructure:"baseHref"`
}

// GoConfig holds Go-specific build configuration.
type GoConfig struct {
	Main     string   `yaml:"main"     mapstructure:"main"`
	Output   string   `yaml:"output"   mapstructure:"output"`
	OS       []string `yaml:"os"       mapstructure:"os"`
	Arch     []string `yaml:"arch"     mapstructure:"arch"`
	LDFlags  []string `yaml:"ldflags"  mapstructure:"ldflags"`
	Tags     []string `yaml:"tags"     mapstructure:"tags"`
	CGO      bool     `yaml:"cgo"      mapstructure:"cgo"`
	TrimPath bool     `yaml:"trimpath" mapstructure:"trimpath"`
}

// NodeConfig holds Node.js-specific build configuration.
type NodeConfig struct {
	Script         string            `yaml:"script"         mapstructure:"script"         validate:"required"`
	PackageManager string            `yaml:"packageManager" mapstructure:"packageManager" validate:"omitempty,oneof=npm pnpm yarn"`
	Workspace      string            `yaml:"workspace"      mapstructure:"workspace"`
	InstallFirst   bool              `yaml:"installFirst"   mapstructure:"installFirst"`
	Env            map[string]string `yaml:"env"            mapstructure:"env"`
}
