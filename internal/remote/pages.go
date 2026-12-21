package remote

// Pages visits one page at a time. The visitor returns the cumulative count
// of unique items, including search hits filtered from the displayed result.
// A full last page only implies more results if the server gave no total.
func Pages[T any](size, limit int, stalled error, fetch func(page int) ([]T, int, error), visit func([]T) (int, error)) (more bool, err error) {
	seen := 0
	for page := 1; limit == 0 || page <= limit; page++ {
		items, total, err := fetch(page)
		if err != nil {
			return false, err
		}
		n, err := visit(items)
		if err != nil {
			return false, err
		}
		if total > 0 && n >= total || total == 0 && len(items) < size {
			return false, nil
		}
		if n == seen {
			return false, stalled
		}
		seen = n
	}
	return true, nil
}
