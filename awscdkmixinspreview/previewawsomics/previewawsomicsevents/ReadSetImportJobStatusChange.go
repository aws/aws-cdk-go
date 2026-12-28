package previewawsomicsevents

import (
	_init_ "github.com/aws/aws-cdk-go/awscdkmixinspreview/v2/jsii"
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"

	"github.com/aws/aws-cdk-go/awscdk/v2/awsevents"
)

// EventBridge event pattern for aws.omics@ReadSetImportJobStatusChange.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { events as omics_events } from '@aws-cdk/mixins-preview/aws-omics';
//   const readSetImportJobStatusChange = new omics_events.ReadSetImportJobStatusChange();
//
// Experimental.
type ReadSetImportJobStatusChange interface {
}

// The jsii proxy struct for ReadSetImportJobStatusChange
type jsiiProxy_ReadSetImportJobStatusChange struct {
	_ byte // padding
}

// Experimental.
func NewReadSetImportJobStatusChange() ReadSetImportJobStatusChange {
	_init_.Initialize()

	j := jsiiProxy_ReadSetImportJobStatusChange{}

	_jsii_.Create(
		"@aws-cdk/mixins-preview.aws_omics.events.ReadSetImportJobStatusChange",
		nil, // no parameters
		&j,
	)

	return &j
}

// Experimental.
func NewReadSetImportJobStatusChange_Override(r ReadSetImportJobStatusChange) {
	_init_.Initialize()

	_jsii_.Create(
		"@aws-cdk/mixins-preview.aws_omics.events.ReadSetImportJobStatusChange",
		nil, // no parameters
		r,
	)
}

// EventBridge event pattern for Read Set Import Job Status Change.
// Experimental.
func ReadSetImportJobStatusChange_EventPattern(options *ReadSetImportJobStatusChange_ReadSetImportJobStatusChangeProps) *awsevents.EventPattern {
	_init_.Initialize()

	if err := validateReadSetImportJobStatusChange_EventPatternParameters(options); err != nil {
		panic(err)
	}
	var returns *awsevents.EventPattern

	_jsii_.StaticInvoke(
		"@aws-cdk/mixins-preview.aws_omics.events.ReadSetImportJobStatusChange",
		"eventPattern",
		[]interface{}{options},
		&returns,
	)

	return returns
}

