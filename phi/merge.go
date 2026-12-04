package phi

import "sort"

// mergeMaskRanges combines overlapping PHI ranges.
// The merged span covers the entire union of the inputs.
func mergeMaskRanges(entities []Entity) []Entity {
	if len(entities) == 0 {
		return []Entity{}
	}

	sorted := make([]Entity, len(entities))
	copy(sorted, entities)

	sort.Slice(sorted, func(i, j int) bool {
		if sorted[i].Start == sorted[j].Start {
			return sorted[i].End < sorted[j].End
		}
		return sorted[i].Start < sorted[j].Start
	})

	merged := make([]Entity, 0, len(sorted))

	for _, current := range sorted {
		if len(merged) == 0 {
			merged = append(merged, current)
			continue
		}

		last := &merged[len(merged)-1]

		// No overlap.
		if current.Start >= last.End {
			merged = append(merged, current)
			continue
		}

		// Extend the protected range.
		if current.End > last.End {
			last.End = current.End
		}

		if current.Confidence > last.Confidence {
			last.Confidence = current.Confidence
		}

		if current.Type != last.Type {
			last.Type = EntityType("PHI")
		}

		if current.Source != last.Source {
			last.Source = "merged"
		}
	}

	return merged
}
