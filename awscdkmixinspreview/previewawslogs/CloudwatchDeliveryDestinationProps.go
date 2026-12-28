package previewawslogs

import (
	"github.com/aws/aws-cdk-go/awscdk/v2/interfaces/interfacesawslogs"
)

// Properties for Cloudwatch delivery destination.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_logs as logs } from '@aws-cdk/mixins-preview';
//   import { aws_logs as interfaces_logs } from 'aws-cdk-lib/interfaces';
//
//   declare const logGroupRef: interfaces_logs.ILogGroupRef;
//   const cloudwatchDeliveryDestinationProps: logs.CloudwatchDeliveryDestinationProps = {
//     logGroup: logGroupRef,
//
//     // the properties below are optional
//     outputFormat: 'outputFormat',
//   };
//
// Experimental.
type CloudwatchDeliveryDestinationProps struct {
	// Log group to deliver logs to.
	// Experimental.
	LogGroup interfacesawslogs.ILogGroupRef `field:"required" json:"logGroup" yaml:"logGroup"`
	// Format of the logs that are sent to this delivery destination.
	// Experimental.
	OutputFormat *string `field:"optional" json:"outputFormat" yaml:"outputFormat"`
}

