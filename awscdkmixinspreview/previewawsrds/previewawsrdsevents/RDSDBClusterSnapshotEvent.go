package previewawsrdsevents

import (
	_init_ "github.com/aws/aws-cdk-go/awscdkmixinspreview/v2/jsii"
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"

	"github.com/aws/aws-cdk-go/awscdk/v2/awsevents"
)

// EventBridge event pattern for aws.rds@RDSDBClusterSnapshotEvent.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { events as rds_events } from '@aws-cdk/mixins-preview/aws-rds';
//   const rDSDBClusterSnapshotEvent = new rds_events.RDSDBClusterSnapshotEvent();
//
// Experimental.
type RDSDBClusterSnapshotEvent interface {
}

// The jsii proxy struct for RDSDBClusterSnapshotEvent
type jsiiProxy_RDSDBClusterSnapshotEvent struct {
	_ byte // padding
}

// Experimental.
func NewRDSDBClusterSnapshotEvent() RDSDBClusterSnapshotEvent {
	_init_.Initialize()

	j := jsiiProxy_RDSDBClusterSnapshotEvent{}

	_jsii_.Create(
		"@aws-cdk/mixins-preview.aws_rds.events.RDSDBClusterSnapshotEvent",
		nil, // no parameters
		&j,
	)

	return &j
}

// Experimental.
func NewRDSDBClusterSnapshotEvent_Override(r RDSDBClusterSnapshotEvent) {
	_init_.Initialize()

	_jsii_.Create(
		"@aws-cdk/mixins-preview.aws_rds.events.RDSDBClusterSnapshotEvent",
		nil, // no parameters
		r,
	)
}

// EventBridge event pattern for RDS DB Cluster Snapshot Event.
// Experimental.
func RDSDBClusterSnapshotEvent_EventPattern(options *RDSDBClusterSnapshotEvent_RDSDBClusterSnapshotEventProps) *awsevents.EventPattern {
	_init_.Initialize()

	if err := validateRDSDBClusterSnapshotEvent_EventPatternParameters(options); err != nil {
		panic(err)
	}
	var returns *awsevents.EventPattern

	_jsii_.StaticInvoke(
		"@aws-cdk/mixins-preview.aws_rds.events.RDSDBClusterSnapshotEvent",
		"eventPattern",
		[]interface{}{options},
		&returns,
	)

	return returns
}

