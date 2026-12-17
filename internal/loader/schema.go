package loader

import (
	"encoding/json"
	"fmt"
	"io"

	"github.com/ricequant/rqdata-cli/internal/configs"
)

func (config Config) ListCommands() []string {
	var paths []string
	for _, group := range config.Groups {
		collectPaths(&group, "", &paths)
	}

	return paths
}

func collectPaths(group *Group, prefix string, paths *[]string) {
	groupPrefix := prefix
	if prefix == "" {
		groupPrefix = group.Name
	} else {
		groupPrefix = prefix + " " + group.Name
	}

	for _, cmd := range group.Commands {
		*paths = append(*paths, groupPrefix+" "+cmd.Name)
	}

	for _, subgroup := range group.Groups {
		collectPaths(&subgroup, groupPrefix, paths)
	}
}

func writeSchema(out io.Writer, apiMethod string) error {
	var schema map[string]json.RawMessage
	if err := readConfig("schema.json", configs.EmbeddedSchema, &schema); err != nil {
		return err
	}
	entry, ok := schema[apiMethod]
	if !ok {
		return fmt.Errorf("schema not found for %s", apiMethod)
	}
	enc := json.NewEncoder(out)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	return enc.Encode(entry)
}
