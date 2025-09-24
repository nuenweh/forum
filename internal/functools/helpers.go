package functools

func Map[in any, out any](s []in, f func(in) out) []out {
	result := make([]out, 0, cap(s))
	for _, elt := range s {
		result = append(result, f(elt))
	}
	return result
}

func RemoveIf[T any](s []T, f func(T) bool) []T {
	var i int
	for _, elt := range s {
		if f(elt) {
			continue
		}
		s[i] = elt
		i++
	}
	return s[:i]
}

func Reduce[in any, out any](s []in, startVal out, f func(in, out) out) out {
	for _, elt := range s {
		startVal = f(elt, startVal)
	}
	return startVal
}
