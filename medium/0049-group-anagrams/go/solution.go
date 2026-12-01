package solution

import (
	"slices"
)

func groupAnagrams(strs []string) [][]string {
	if len(strs) == 1 {
		return [][]string{{strs[0]}}
	}

	m := map[string][]string{}

	for _, s := range strs {
		b := []byte(s)
		slices.Sort(b)

		m[string(b)] = append(m[string(b)], s)
	}

	res := [][]string{}
	for _, v := range m {
		res = append(res, v)
	}

	return res
}
