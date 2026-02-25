package config

// MergePatterns combines global and local patterns, deduplicating entries.
func MergePatterns(global *GlobalConfig, local *LocalConfig) []string {
	seen := make(map[string]bool)
	var result []string

	if global != nil {
		for _, p := range global.Patterns {
			if !seen[p] {
				seen[p] = true
				result = append(result, p)
			}
		}
	}
	if local == nil {
		return result
	}
	for _, p := range local.Patterns {
		if !seen[p] {
			seen[p] = true
			result = append(result, p)
		}
	}

	return result
}
