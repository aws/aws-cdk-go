package previewawslogsevents

import (
	_init_ "github.com/aws/aws-cdk-go/awscdkmixinspreview/v2/jsii"
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"

	"github.com/aws/aws-cdk-go/awscdk/v2/awsevents"
	"github.com/aws/aws-cdk-go/awscdk/v2/interfaces/interfacesawslogs"
)

// EventBridge event patterns for LogGroup.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { events as logs_events } from '@aws-cdk/mixins-preview/aws-logs';
//   import { aws_logs as interfaces_logs } from 'aws-cdk-lib/interfaces';
//
//   declare const logGroupRef: interfaces_logs.ILogGroupRef;
//   const logGroupEvents = logs_events.LogGroupEvents.fromLogGroup(logGroupRef);
//
// Experimental.
type LogGroupEvents interface {
	// EventBridge event pattern for LogGroup AWS API Call via CloudTrail.
	// Experimental.
	AwsAPICallViaCloudTrailPattern(options *AWSAPICallViaCloudTrail_AWSAPICallViaCloudTrailProps) *awsevents.EventPattern
}

// The jsii proxy struct for LogGroupEvents
type jsiiProxy_LogGroupEvents struct {
	_ byte // padding
}

// Create LogGroupEvents from a LogGroup reference.
// Experimental.
func LogGroupEvents_FromLogGroup(logGroupRef interfacesawslogs.ILogGroupRef) LogGroupEvents {
	_init_.Initialize()

	if err := validateLogGroupEvents_FromLogGroupParameters(logGroupRef); err != nil {
		panic(err)
	}
	var returns LogGroupEvents

	_jsii_.StaticInvoke(
		"@aws-cdk/mixins-preview.aws_logs.events.LogGroupEvents",
		"fromLogGroup",
		[]interface{}{logGroupRef},
		&returns,
	)

	return returns
}

func (l *jsiiProxy_LogGroupEvents) AwsAPICallViaCloudTrailPattern(options *AWSAPICallViaCloudTrail_AWSAPICallViaCloudTrailProps) *awsevents.EventPattern {
	if err := l.validateAwsAPICallViaCloudTrailPatternParameters(options); err != nil {
		panic(err)
	}
	var returns *awsevents.EventPattern

	_jsii_.Invoke(
		l,
		"awsAPICallViaCloudTrailPattern",
		[]interface{}{options},
		&returns,
	)

	return returns
}

