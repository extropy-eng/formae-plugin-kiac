package formae

import (
	"encoding/json"

	"github.com/extropy-eng/formae-plugin-kiac/domain"
	lisette "github.com/ivov/lisette/prelude"
)

const DefaultStatusTimeoutSeconds int = 10

type TargetConfigRaw struct {
	KiacPath             string `json:"KiacPath"`
	ContainerPath        string `json:"ContainerPath"`
	DefaultWaitSeconds   int    `json:"DefaultWaitSeconds"`
	StatusTimeoutSeconds int    `json:"StatusTimeoutSeconds"`
}

func nonEmpty(value, fallback string) string {
	if value == "" {
		return fallback
	}
	return value
}

func positive(value, fallback int) int {
	if value > 0 {
		return value
	}
	return fallback
}

func ParseTargetOrDefault(raw json.RawMessage) domain.TargetConfig {
	return ParseTarget(raw).UnwrapOrElse(func(_ domain.Failure) domain.TargetConfig {
		return defaultTarget()
	})
}

func defaultTarget() domain.TargetConfig {
	return domain.TargetConfig{
		KiacPath:             "kiac",
		ContainerPath:        "container",
		DefaultWaitSeconds:   300,
		StatusTimeoutSeconds: DefaultStatusTimeoutSeconds,
	}
}

func ParseTarget(raw json.RawMessage) lisette.Result[domain.TargetConfig, domain.Failure] {
	parsed := TargetConfigRaw{}
	if len(([]byte)(raw)) != 0 {
		err := json.Unmarshal(([]byte)(raw), &parsed)
		if err != nil {
			var tmp domain.Failure
			tmp = domain.Fail(domain.MakeErrorKindInvalidRequest(), "parse target config: "+err.Error())
			return lisette.MakeResultErr[domain.TargetConfig, domain.Failure](tmp)
		}
	}
	return lisette.MakeResultOk[domain.TargetConfig, domain.Failure](domain.TargetConfig{
		KiacPath:             nonEmpty(parsed.KiacPath, "kiac"),
		ContainerPath:        nonEmpty(parsed.ContainerPath, "container"),
		DefaultWaitSeconds:   positive(parsed.DefaultWaitSeconds, 300),
		StatusTimeoutSeconds: positive(parsed.StatusTimeoutSeconds, DefaultStatusTimeoutSeconds),
	})
}
