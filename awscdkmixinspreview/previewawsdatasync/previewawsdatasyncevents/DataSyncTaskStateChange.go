package previewawsdatasyncevents

import (
	_init_ "github.com/aws/aws-cdk-go/awscdkmixinspreview/v2/jsii"
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"

	"github.com/aws/aws-cdk-go/awscdk/v2/awsevents"
)

// EventBridge event pattern for aws.datasync@DataSyncTaskStateChange.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { events as datasync_events } from '@aws-cdk/mixins-preview/aws-datasync';
//   const dataSyncTaskStateChange = new datasync_events.DataSyncTaskStateChange();
//
// Experimental.
type DataSyncTaskStateChange interface {
}

// The jsii proxy struct for DataSyncTaskStateChange
type jsiiProxy_DataSyncTaskStateChange struct {
	_ byte // padding
}

// Experimental.
func NewDataSyncTaskStateChange() DataSyncTaskStateChange {
	_init_.Initialize()

	j := jsiiProxy_DataSyncTaskStateChange{}

	_jsii_.Create(
		"@aws-cdk/mixins-preview.aws_datasync.events.DataSyncTaskStateChange",
		nil, // no parameters
		&j,
	)

	return &j
}

// Experimental.
func NewDataSyncTaskStateChange_Override(d DataSyncTaskStateChange) {
	_init_.Initialize()

	_jsii_.Create(
		"@aws-cdk/mixins-preview.aws_datasync.events.DataSyncTaskStateChange",
		nil, // no parameters
		d,
	)
}

// EventBridge event pattern for DataSync Task State Change.
// Experimental.
func DataSyncTaskStateChange_EventPattern(options *DataSyncTaskStateChange_DataSyncTaskStateChangeProps) *awsevents.EventPattern {
	_init_.Initialize()

	if err := validateDataSyncTaskStateChange_EventPatternParameters(options); err != nil {
		panic(err)
	}
	var returns *awsevents.EventPattern

	_jsii_.StaticInvoke(
		"@aws-cdk/mixins-preview.aws_datasync.events.DataSyncTaskStateChange",
		"eventPattern",
		[]interface{}{options},
		&returns,
	)

	return returns
}

