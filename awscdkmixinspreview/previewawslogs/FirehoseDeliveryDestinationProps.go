package previewawslogs

import (
	"github.com/aws/aws-cdk-go/awscdk/v2/interfaces/interfacesawskinesisfirehose"
)

// Properties for Firehose delivery destination.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_logs as logs } from '@aws-cdk/mixins-preview';
//   import { aws_kinesisfirehose as interfaces_kinesisfirehose } from 'aws-cdk-lib/interfaces';
//
//   declare const deliveryStreamRef: interfaces_kinesisfirehose.IDeliveryStreamRef;
//   const firehoseDeliveryDestinationProps: logs.FirehoseDeliveryDestinationProps = {
//     deliveryStream: deliveryStreamRef,
//
//     // the properties below are optional
//     outputFormat: 'outputFormat',
//     sourceAccountId: 'sourceAccountId',
//   };
//
// Experimental.
type FirehoseDeliveryDestinationProps struct {
	// Delivery stream to delivery logs to.
	// Experimental.
	DeliveryStream interfacesawskinesisfirehose.IDeliveryStreamRef `field:"required" json:"deliveryStream" yaml:"deliveryStream"`
	// Format of the logs that are sent to this delivery destination.
	// Experimental.
	OutputFormat *string `field:"optional" json:"outputFormat" yaml:"outputFormat"`
	// Optional account id for the account the delivery source is in for cross account Vended Logs Setting this will add permissions to the delivery destination that are required for cross account log delivery.
	// Experimental.
	SourceAccountId *string `field:"optional" json:"sourceAccountId" yaml:"sourceAccountId"`
}

