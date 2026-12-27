package maple

import (
	"regexp"
	"strings"

	"github.com/pulumi/pulumi/pkg/v3/codegen/schema"
)

var renamedWord = regexp.MustCompile(`<span [^>]*pulumi-lang-hcl="(.*?)">(.*?)</span>`)

// keepWireNames undoes the bridge's camelCasing of words in descriptions that are not
// properties of the resource: enum values and the keys of JSON attributes, which Maple
// only accepts in snake_case.
func keepWireNames(spec *schema.PackageSpec) {
	for token, res := range spec.Resources {
		fix := func(text string) string {
			return renamedWord.ReplaceAllStringFunc(text, func(span string) string {
				parts := renamedWord.FindStringSubmatch(span)
				wire, renamed := parts[1], parts[2]
				_, isProperty := res.Properties[strings.Trim(renamed, "`")]
				if isProperty || strings.HasPrefix(renamed, "`maple.") {
					return span
				}
				return wire
			})
		}
		fixAll := func(props map[string]schema.PropertySpec) {
			for name, prop := range props {
				prop.Description = fix(prop.Description)
				props[name] = prop
			}
		}
		res.Description = fix(res.Description)
		fixAll(res.Properties)
		fixAll(res.InputProperties)
		if res.StateInputs != nil {
			fixAll(res.StateInputs.Properties)
		}
		spec.Resources[token] = res
	}
}
