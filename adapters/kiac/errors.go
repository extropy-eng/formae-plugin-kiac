package kiac

import (
	"slices"
	"strings"

	"github.com/extropy-eng/formae-plugin-kiac/domain"
	lisette "github.com/ivov/lisette/prelude"
)

func ClassifyError(stderr string) domain.ErrorKind {
	rules := []lisette.Tuple2[[]string, domain.ErrorKind]{
		lisette.MakeTuple2[[]string, domain.ErrorKind]([]string{"connection refused", "connection reset", "no such host", "network is unreachable", "broken pipe"}, domain.MakeErrorKindNetworkFailure()),
		lisette.MakeTuple2[[]string, domain.ErrorKind]([]string{"already exist"}, domain.MakeErrorKindAlreadyExists()),
		lisette.MakeTuple2[[]string, domain.ErrorKind]([]string{"not found", "no such"}, domain.MakeErrorKindNotFound()),
		lisette.MakeTuple2[[]string, domain.ErrorKind]([]string{"timed out", "timeout"}, domain.MakeErrorKindServiceTimeout()),
		lisette.MakeTuple2[[]string, domain.ErrorKind]([]string{"permission", "denied"}, domain.MakeErrorKindAccessDenied()),
	}
	lowercaseError := strings.ToLower(stderr)
	result := lisette.MakeOptionNone[lisette.Tuple2[[]string, domain.ErrorKind]]()
	for _, rule := range rules {
		if slices.ContainsFunc(rule.First, func(needle string) bool {
			return strings.Contains(lowercaseError, needle)
		}) {
			result = lisette.MakeOptionSome[lisette.Tuple2[[]string, domain.ErrorKind]](rule)
			break
		}
	}
	return lisette.OptionMapOr(result, domain.MakeErrorKindInternalFailure(), func(rule lisette.Tuple2[[]string, domain.ErrorKind]) domain.ErrorKind {
		return rule.Second
	})
}
