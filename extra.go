package main

func Keys(m map[string]int) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	return out
}

func Max(a, b int) int {
	if a > b {
		return a
	}
	return b
}
