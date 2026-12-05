package connections

import (
	"fmt"
	"regexp"
	"strings"
)

const DefaultGCPLocation = "global"

var (
	// A project ID is 6 to 30 characters: lowercase letters, digits and hyphens, starting with a letter and not
	// ending with a hyphen (https://cloud.google.com/resource-manager/docs/creating-managing-projects).
	gcpProjectID = regexp.MustCompile(`^[a-z][a-z0-9-]{4,28}[a-z0-9]$`)
	gcpLocation  = regexp.MustCompile(`^[a-z]+(?:-[a-z]+[0-9]+)?$`)
)

func ValidGCPProject(id string) error {
	if !gcpProjectID.MatchString(id) {
		return fmt.Errorf("%w: %q is not a Google Cloud project ID: use the ID (6 to 30 lowercase letters, digits and hyphens, starting with a letter), not the project's display name or number", ErrBadInput, id)
	}
	return nil
}

func ValidGCPLocation(loc string) error {
	if len(loc) > 40 || !gcpLocation.MatchString(loc) {
		return fmt.Errorf("%w: %q is not a Google Cloud location: use global, a multi-region such as us, or a region such as us-central1", ErrBadInput, loc)
	}
	return nil
}

func validateGCP(c credential) error {
	project, loc := c[FieldGCPProject], c[FieldGCPLocation]
	if project == "" {
		if loc != "" {
			return fmt.Errorf("%w: a Google Cloud location belongs with a Google Cloud project", ErrBadInput)
		}
		return nil
	}
	if c[FieldOAuthToken] == "" {
		return fmt.Errorf("%w: a Google Cloud project belongs with a Google sign-in", ErrBadInput)
	}
	if err := ValidGCPProject(project); err != nil {
		return err
	}
	if loc != "" {
		return ValidGCPLocation(loc)
	}
	return nil
}

func GCPLocation(loc string) string {
	if loc = strings.TrimSpace(loc); loc != "" {
		return loc
	}
	return DefaultGCPLocation
}

func Licence(kind string, fields map[string]string) string {
	if kind != Agy {
		return ""
	}
	switch {
	case fields[FieldGeminiKey] != "":
		return "Gemini API key"
	case fields[FieldOAuthToken] != "" && fields[FieldGCPProject] != "":
		return "Google Cloud project " + fields[FieldGCPProject] + " (" + GCPLocation(fields[FieldGCPLocation]) + ")"
	case fields[FieldOAuthToken] != "":
		return "Personal Google account"
	}
	return ""
}
