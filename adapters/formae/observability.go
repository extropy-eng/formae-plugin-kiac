package formae

import (
	"context"
	"fmt"
	"time"

	"github.com/extropy-eng/formae-plugin-kiac/domain"
	lisette "github.com/ivov/lisette/prelude"
	"github.com/platform-engineering-labs/formae/pkg/plugin"
	"github.com/platform-engineering-labs/formae/pkg/plugin/resource"
	"go.opentelemetry.io/otel/attribute"
)

type Observed struct {
	Operation    string
	ResourceType string
	StartedAt    time.Time
}

func Begin(ctx context.Context, operation, resourceType string) Observed {
	if log := plugin.LoggerFromContext(ctx); !lisette.IsNilInterface(log) {
		log.Debug(operation+" started", "resource_type", resourceType)
	}
	return Observed{
		Operation:    operation,
		ResourceType: resourceType,
		StartedAt:    time.Now(),
	}
}

type Outcome struct {
	Status    string
	ErrorCode string
	Message   string
	NativeId  string
}

func LogOutcome(ctx context.Context, observed Observed, outcome Outcome) {
	logAt(ctx, observed, outcome, "info")
}

func LogStatusOutcome(ctx context.Context, observed Observed, outcome Outcome) {
	logAt(ctx, observed, outcome, "debug")
}

func logAt(ctx context.Context, observed Observed, outcome Outcome, inProgressLevel string) {
	durationMs := time.Since(observed.StartedAt).Milliseconds()
	if log := plugin.LoggerFromContext(ctx); !lisette.IsNilInterface(log) {
		var level string
		if outcome.Status == "failure" {
			level = "error"
		} else if outcome.Status == "in_progress" {
			level = inProgressLevel
		} else {
			level = "info"
		}
		var message string
		if outcome.Status == "failure" {
			message = observed.Operation + " failed"
		} else if outcome.Status == "in_progress" {
			message = observed.Operation + " in progress"
		} else {
			message = observed.Operation + " succeeded"
		}
		if level == "debug" {
			log.Debug(message, "resource_type", observed.ResourceType, "status", outcome.Status, "error_code", outcome.ErrorCode, "message", outcome.Message, "native_id", outcome.NativeId, "duration_ms", durationMs)
		} else if level == "error" {
			log.Error(message, "resource_type", observed.ResourceType, "status", outcome.Status, "error_code", outcome.ErrorCode, "message", outcome.Message, "native_id", outcome.NativeId, "duration_ms", durationMs)
		} else {
			log.Info(message, "resource_type", observed.ResourceType, "status", outcome.Status, "error_code", outcome.ErrorCode, "message", outcome.Message, "native_id", outcome.NativeId, "duration_ms", durationMs)
		}
	}
}

func OutcomeFromProgress(progress2 lisette.Option[*resource.ProgressResult]) Outcome {
	if progress2.Tag == lisette.OptionSome {
		result := progress2.SomeVal
		var status string
		if result.OperationStatus == resource.OperationStatusSuccess {
			status = "success"
		} else if result.OperationStatus == resource.OperationStatusInProgress {
			status = "in_progress"
		} else if result.OperationStatus == resource.OperationStatusPending {
			status = "in_progress"
		} else {
			status = "failure"
		}
		return Outcome{
			Status:    status,
			ErrorCode: fmt.Sprint(result.ErrorCode),
			Message:   result.StatusMessage,
			NativeId:  result.NativeID,
		}
	}
	return Outcome{Status: "failure"}
}

func OutcomeFromRead(result *resource.ReadResult, nativeId string) Outcome {
	if result.ErrorCode == resource.OperationErrorCodeNotSet {
		return Outcome{
			Status:   "success",
			NativeId: nativeId,
		}
	}
	return Outcome{
		Status:    "failure",
		ErrorCode: fmt.Sprint(result.ErrorCode),
		NativeId:  nativeId,
	}
}

func OutcomeFromList(result lisette.Result[*resource.ListResult, domain.Failure]) Outcome {
	if result.Tag == lisette.ResultOk {
		return Outcome{Status: "success"}
	}
	failure := result.ErrVal
	return Outcome{
		Status:    "failure",
		ErrorCode: fmt.Sprint(SdkCode(failure.Kind)),
		Message:   failure.Message,
	}
}

func OperationAttrs(operation, resourceType, status string) []attribute.KeyValue {
	return []attribute.KeyValue{
		attribute.String("operation", operation),
		attribute.String("resource_type", resourceType),
		attribute.String("status", status),
	}
}

func DurationAttrs(operation, resourceType string) []attribute.KeyValue {
	return []attribute.KeyValue{
		attribute.String("operation", operation),
		attribute.String("resource_type", resourceType),
	}
}

func RecordMetrics(ctx context.Context, observed Observed, outcome Outcome) {
	durationMs := time.Since(observed.StartedAt).Milliseconds()
	if metrics := plugin.MetricsFromContext(ctx); !lisette.IsNilInterface(metrics) {
		counterAttrs := OperationAttrs(observed.Operation, observed.ResourceType, outcome.Status)
		histogramAttrs := DurationAttrs(observed.Operation, observed.ResourceType)
		metrics.Counter("kiac.operation_total", 1, counterAttrs...)
		metrics.Histogram("kiac.operation_duration_ms", float64(durationMs), histogramAttrs...)
	}
}
