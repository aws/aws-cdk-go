package previewawshealthlakeevents

import (
	_init_ "github.com/aws/aws-cdk-go/awscdkmixinspreview/v2/jsii"
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"

	"github.com/aws/aws-cdk-go/awscdk/v2/awsevents"
)

// EventBridge event pattern for aws.healthlake@DataStoreDeleting.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { events as healthlake_events } from '@aws-cdk/mixins-preview/aws-healthlake';
//   const dataStoreDeleting = new healthlake_events.DataStoreDeleting();
//
// Experimental.
type DataStoreDeleting interface {
}

// The jsii proxy struct for DataStoreDeleting
type jsiiProxy_DataStoreDeleting struct {
	_ byte // padding
}

// Experimental.
func NewDataStoreDeleting() DataStoreDeleting {
	_init_.Initialize()

	j := jsiiProxy_DataStoreDeleting{}

	_jsii_.Create(
		"@aws-cdk/mixins-preview.aws_healthlake.events.DataStoreDeleting",
		nil, // no parameters
		&j,
	)

	return &j
}

// Experimental.
func NewDataStoreDeleting_Override(d DataStoreDeleting) {
	_init_.Initialize()

	_jsii_.Create(
		"@aws-cdk/mixins-preview.aws_healthlake.events.DataStoreDeleting",
		nil, // no parameters
		d,
	)
}

// EventBridge event pattern for Data Store Deleting.
// Experimental.
func DataStoreDeleting_EventPattern(options *DataStoreDeleting_DataStoreDeletingProps) *awsevents.EventPattern {
	_init_.Initialize()

	if err := validateDataStoreDeleting_EventPatternParameters(options); err != nil {
		panic(err)
	}
	var returns *awsevents.EventPattern

	_jsii_.StaticInvoke(
		"@aws-cdk/mixins-preview.aws_healthlake.events.DataStoreDeleting",
		"eventPattern",
		[]interface{}{options},
		&returns,
	)

	return returns
}

