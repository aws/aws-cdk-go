package previewawsomicsevents

import (
	_init_ "github.com/aws/aws-cdk-go/awscdkmixinspreview/v2/jsii"
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"

	"github.com/aws/aws-cdk-go/awscdk/v2/awsevents"
	"github.com/aws/aws-cdk-go/awscdk/v2/interfaces/interfacesawsomics"
)

// EventBridge event patterns for SequenceStore.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { events as omics_events } from '@aws-cdk/mixins-preview/aws-omics';
//   import { aws_omics as interfaces_omics } from 'aws-cdk-lib/interfaces';
//
//   declare const sequenceStoreRef: interfaces_omics.ISequenceStoreRef;
//   const sequenceStoreEvents = omics_events.SequenceStoreEvents.fromSequenceStore(sequenceStoreRef);
//
// Experimental.
type SequenceStoreEvents interface {
	// EventBridge event pattern for SequenceStore Read Set Activation Job Status Change.
	// Experimental.
	ReadSetActivationJobStatusChangePattern(options *ReadSetActivationJobStatusChange_ReadSetActivationJobStatusChangeProps) *awsevents.EventPattern
	// EventBridge event pattern for SequenceStore Read Set Export Job Status Change.
	// Experimental.
	ReadSetExportJobStatusChangePattern(options *ReadSetExportJobStatusChange_ReadSetExportJobStatusChangeProps) *awsevents.EventPattern
	// EventBridge event pattern for SequenceStore Read Set Import Job Status Change.
	// Experimental.
	ReadSetImportJobStatusChangePattern(options *ReadSetImportJobStatusChange_ReadSetImportJobStatusChangeProps) *awsevents.EventPattern
	// EventBridge event pattern for SequenceStore Read Set Status Change.
	// Experimental.
	ReadSetStatusChangePattern(options *ReadSetStatusChange_ReadSetStatusChangeProps) *awsevents.EventPattern
}

// The jsii proxy struct for SequenceStoreEvents
type jsiiProxy_SequenceStoreEvents struct {
	_ byte // padding
}

// Create SequenceStoreEvents from a SequenceStore reference.
// Experimental.
func SequenceStoreEvents_FromSequenceStore(sequenceStoreRef interfacesawsomics.ISequenceStoreRef) SequenceStoreEvents {
	_init_.Initialize()

	if err := validateSequenceStoreEvents_FromSequenceStoreParameters(sequenceStoreRef); err != nil {
		panic(err)
	}
	var returns SequenceStoreEvents

	_jsii_.StaticInvoke(
		"@aws-cdk/mixins-preview.aws_omics.events.SequenceStoreEvents",
		"fromSequenceStore",
		[]interface{}{sequenceStoreRef},
		&returns,
	)

	return returns
}

func (s *jsiiProxy_SequenceStoreEvents) ReadSetActivationJobStatusChangePattern(options *ReadSetActivationJobStatusChange_ReadSetActivationJobStatusChangeProps) *awsevents.EventPattern {
	if err := s.validateReadSetActivationJobStatusChangePatternParameters(options); err != nil {
		panic(err)
	}
	var returns *awsevents.EventPattern

	_jsii_.Invoke(
		s,
		"readSetActivationJobStatusChangePattern",
		[]interface{}{options},
		&returns,
	)

	return returns
}

func (s *jsiiProxy_SequenceStoreEvents) ReadSetExportJobStatusChangePattern(options *ReadSetExportJobStatusChange_ReadSetExportJobStatusChangeProps) *awsevents.EventPattern {
	if err := s.validateReadSetExportJobStatusChangePatternParameters(options); err != nil {
		panic(err)
	}
	var returns *awsevents.EventPattern

	_jsii_.Invoke(
		s,
		"readSetExportJobStatusChangePattern",
		[]interface{}{options},
		&returns,
	)

	return returns
}

func (s *jsiiProxy_SequenceStoreEvents) ReadSetImportJobStatusChangePattern(options *ReadSetImportJobStatusChange_ReadSetImportJobStatusChangeProps) *awsevents.EventPattern {
	if err := s.validateReadSetImportJobStatusChangePatternParameters(options); err != nil {
		panic(err)
	}
	var returns *awsevents.EventPattern

	_jsii_.Invoke(
		s,
		"readSetImportJobStatusChangePattern",
		[]interface{}{options},
		&returns,
	)

	return returns
}

func (s *jsiiProxy_SequenceStoreEvents) ReadSetStatusChangePattern(options *ReadSetStatusChange_ReadSetStatusChangeProps) *awsevents.EventPattern {
	if err := s.validateReadSetStatusChangePatternParameters(options); err != nil {
		panic(err)
	}
	var returns *awsevents.EventPattern

	_jsii_.Invoke(
		s,
		"readSetStatusChangePattern",
		[]interface{}{options},
		&returns,
	)

	return returns
}

