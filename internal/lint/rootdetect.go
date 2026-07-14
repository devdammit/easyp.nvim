package lint

import (
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

type easypConfig struct {
	Generate struct {
		Inputs []struct {
			Directory struct {
				Path string `yaml:"path"`
				Root string `yaml:"root"`
			} `yaml:"directory"`
		} `yaml:"inputs"`
	} `yaml:"generate"`
}

// DetectRoot returns the proto import root declared in easyp.yaml
// (generate.inputs[].directory.root), or "" when imports resolve from the
// project root. Projects that keep protos under e.g. proto/ declare it there,
// and `easyp lint` needs the same directory via -r to resolve imports.
func DetectRoot(projectDir string) string {
	data, err := os.ReadFile(filepath.Join(projectDir, "easyp.yaml"))
	if err != nil {
		return ""
	}
	var cfg easypConfig
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return ""
	}
	for _, input := range cfg.Generate.Inputs {
		if root := input.Directory.Root; root != "" && root != "." {
			return root
		}
	}
	return ""
}
