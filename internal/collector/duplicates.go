package collector

import "github.com/rs/zerolog"

// warnDuplicates logs every group of records that share a label set. Such
// records map to the same series, so the last value written wins. Whole records
// are logged so the field that tells them apart can be identified.
func warnDuplicates[T any](logger zerolog.Logger, collector string, records []T, labels func(T) string) {
	groups := make(map[string][]T, len(records))
	var order []string
	for _, r := range records {
		key := labels(r)
		if _, seen := groups[key]; !seen {
			order = append(order, key)
		}
		groups[key] = append(groups[key], r)
	}
	for _, key := range order {
		group := groups[key]
		if len(group) < 2 {
			continue
		}
		logger.Warn().
			Str("collector", collector).
			Str("labels", key).
			Int("count", len(group)).
			Interface("records", group).
			Msg("controller returned duplicate records for one label set; last value wins")
	}
}
