package domain

import (
	"strings"

	lisette "github.com/ivov/lisette/prelude"
)

// Split "<left>/<right>" on the first slash. With no slash, left is empty
// and right is the whole id.
func SplitId(id string) (string, string) {
	parts := strings.SplitN(id, "/", 2)
	if len(parts) == 2 {
		return parts[0], parts[1]
	}
	return "", id
}

func ResolveCompositeId(id, first, second string) lisette.Result[lisette.Tuple3[string, string, string], Failure] {
	idFirst, idSecond := SplitId(id)
	var resolvedFirst string
	if first == "" {
		resolvedFirst = idFirst
	} else {
		resolvedFirst = first
	}
	var resolvedSecond string
	if second == "" {
		resolvedSecond = idSecond
	} else {
		resolvedSecond = second
	}
	canonical := resolvedFirst + "/" + resolvedSecond
	if id != "" && id != canonical {
		return lisette.MakeResultErr[lisette.Tuple3[string, string, string], Failure](Fail(MakeErrorKindInvalidRequest(), "id "+id+" does not match "+canonical))
	}
	return lisette.MakeResultOk[lisette.Tuple3[string, string, string], Failure](lisette.MakeTuple3[string, string, string](resolvedFirst, resolvedSecond, canonical))
}
