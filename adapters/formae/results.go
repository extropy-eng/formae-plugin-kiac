package formae

import (
	"encoding/json"
	"slices"

	"github.com/extropy-eng/formae-plugin-kiac/application"
	"github.com/extropy-eng/formae-plugin-kiac/domain"
	lisette "github.com/ivov/lisette/prelude"
	"github.com/platform-engineering-labs/formae/pkg/plugin/resource"
)

func RawMessage(text string) json.RawMessage {
	encoded := slices.Clone(([]byte)(text))
	return json.RawMessage(encoded)
}

func SdkCode(kind domain.ErrorKind) resource.OperationErrorCode {
	switch kind.Tag {
	case domain.ErrorKindInvalidRequest:
		return resource.OperationErrorCodeInvalidRequest
	case domain.ErrorKindNotFound:
		return resource.OperationErrorCodeNotFound
	case domain.ErrorKindDependencyFailure:
		return resource.OperationErrorCodeDependencyFailure
	case domain.ErrorKindAlreadyExists:
		return resource.OperationErrorCodeAlreadyExists
	case domain.ErrorKindServiceTimeout:
		return resource.OperationErrorCodeServiceTimeout
	case domain.ErrorKindNetworkFailure:
		return resource.OperationErrorCodeNetworkFailure
	case domain.ErrorKindAccessDenied:
		return resource.OperationErrorCodeAccessDenied
	case domain.ErrorKindGeneralServiceException:
		return resource.OperationErrorCodeGeneralServiceException
	case domain.ErrorKindNotUpdatable:
		return resource.OperationErrorCodeNotUpdatable
	default:
		return resource.OperationErrorCodeInternalFailure
	}
}

func progress(operation resource.Operation, status resource.OperationStatus, requestId, nativeId string, properties json.RawMessage, errorCode resource.OperationErrorCode, message string) *resource.ProgressResult {
	progress := resource.ProgressResult{
		Operation:          operation,
		OperationStatus:    status,
		RequestID:          requestId,
		NativeID:           nativeId,
		ResourceProperties: properties,
		ErrorCode:          errorCode,
		StatusMessage:      message,
	}
	return &progress
}

func failureProgress(operation resource.Operation, failure domain.Failure, requestId, nativeId string) *resource.ProgressResult {
	return progress(operation, resource.OperationStatusFailure, requestId, nativeId, RawMessage(""), SdkCode(failure.Kind), failure.Message)
}

func CreateResult(outcome application.CreateOutcome, encode2 func(application.ResourceProperties) string) *resource.CreateResult {
	var tmp lisette.Tuple2[resource.OperationStatus, json.RawMessage]
	if outcome.Status.Tag == application.CreateStatusSuccess {
		tmp = lisette.MakeTuple2[resource.OperationStatus, json.RawMessage](resource.OperationStatusSuccess, RawMessage(encode2(outcome.Properties)))
	} else {
		tmp = lisette.MakeTuple2[resource.OperationStatus, json.RawMessage](resource.OperationStatusInProgress, RawMessage(""))
	}
	status := tmp.First
	properties := tmp.Second
	result := resource.CreateResult{ProgressResult: progress(resource.OperationCreate, status, outcome.RequestId, outcome.NativeId, properties, resource.OperationErrorCodeNotSet, outcome.Message)}
	return &result
}

func CreateFailure(failure domain.Failure, requestId, nativeId string) *resource.CreateResult {
	result := resource.CreateResult{ProgressResult: failureProgress(resource.OperationCreate, failure, requestId, nativeId)}
	return &result
}

func ReadSuccess(resourceType, properties string) *resource.ReadResult {
	result := resource.ReadResult{
		ResourceType: resourceType,
		Properties:   properties,
		ErrorCode:    resource.OperationErrorCodeNotSet,
	}
	return &result
}

func ReadFailure(resourceType string, kind domain.ErrorKind) *resource.ReadResult {
	result := resource.ReadResult{
		ResourceType: resourceType,
		Properties:   "",
		ErrorCode:    SdkCode(kind),
	}
	return &result
}

func UpdateResult(outcome application.UpdateOutcome, encode2 func(application.ResourceProperties) string) *resource.UpdateResult {
	result := resource.UpdateResult{ProgressResult: progress(resource.OperationUpdate, resource.OperationStatusSuccess, "", outcome.NativeId, RawMessage(encode2(outcome.Properties)), resource.OperationErrorCodeNotSet, "")}
	return &result
}

func UpdateFailure(failure domain.Failure, nativeId string) *resource.UpdateResult {
	result := resource.UpdateResult{ProgressResult: failureProgress(resource.OperationUpdate, failure, nativeId, nativeId)}
	return &result
}

func DeleteResult(outcome application.DeleteOutcome) *resource.DeleteResult {
	var operation resource.Operation
	if outcome.NoOp {
		operation = resource.OperationNoOp
	} else {
		operation = resource.OperationDelete
	}
	result := resource.DeleteResult{ProgressResult: progress(operation, resource.OperationStatusSuccess, "", outcome.NativeId, RawMessage(""), resource.OperationErrorCodeNotSet, "")}
	return &result
}

func DeleteFailure(failure domain.Failure, nativeId string) *resource.DeleteResult {
	result := resource.DeleteResult{ProgressResult: failureProgress(resource.OperationDelete, failure, nativeId, nativeId)}
	return &result
}

func StatusResult(outcome application.StatusOutcome, request resource.StatusRequest, encode2 func(application.ResourceProperties) string) *resource.StatusResult {
	var progressRef *resource.ProgressResult
	switch outcome.Tag {
	case application.StatusOutcomeInProgress:
		message := outcome.Message
		progressRef = progress(resource.OperationCheckStatus, resource.OperationStatusInProgress, request.RequestID, outcome.NativeId, RawMessage(""), resource.OperationErrorCodeNotSet, message)
	case application.StatusOutcomeSuccess:
		progressRef = progress(resource.OperationCheckStatus, resource.OperationStatusSuccess, request.RequestID, outcome.NativeId, RawMessage(encode2(outcome.Properties)), resource.OperationErrorCodeNotSet, "")
	default:
		failure := outcome.Failure
		progressRef = progress(resource.OperationCheckStatus, resource.OperationStatusFailure, request.RequestID, request.NativeID, RawMessage(""), SdkCode(failure.Kind), failure.Message)
	}
	result := resource.StatusResult{ProgressResult: progressRef}
	return &result
}

func ListResult(ids []string) *resource.ListResult {
	result := resource.ListResult{
		NativeIDs:     slices.Clone(ids),
		NextPageToken: nil,
	}
	return &result
}
