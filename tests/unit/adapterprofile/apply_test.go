package adapterprofile_test

import (
	"encoding/json"

	"github.com/huyle-gradion/turbo-12f/internal/profile"
)

func profileApply(p profile.Profile, task obj) (map[string]any, error) {
	data, _ := json.Marshal(task)
	var decoded map[string]any
	if err := json.Unmarshal(data, &decoded); err != nil {
		return nil, err
	}
	return profile.Apply(p, decoded)
}
