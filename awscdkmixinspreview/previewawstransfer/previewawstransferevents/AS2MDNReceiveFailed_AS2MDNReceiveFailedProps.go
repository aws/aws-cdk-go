package previewawstransferevents

import (
	"github.com/aws/aws-cdk-go/awscdk/v2"
)

// Props type for aws.transfer@AS2MDNReceiveFailed event.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { events as transfer_events } from '@aws-cdk/mixins-preview/aws-transfer';
//   const aS2MDNReceiveFailedProps: transfer_events.AS2MDNReceiveFailed.AS2MDNReceiveFailedProps = {
//     as2From: ['as2From'],
//     as2MessageId: ['as2MessageId'],
//     as2To: ['as2To'],
//     connectorId: ['connectorId'],
//     endTimestamp: ['endTimestamp'],
//     eventMetadata: {
//       region: ['region'],
//       resources: ['resources'],
//       version: ['version'],
//     },
//     failureCode: ['failureCode'],
//     failureMessage: ['failureMessage'],
//     mdnMessageId: ['mdnMessageId'],
//     mdnSubject: ['mdnSubject'],
//     messageSubject: ['messageSubject'],
//     s3Attributes: {
//       fileBucket: ['fileBucket'],
//       fileKey: ['fileKey'],
//       jsonBucket: ['jsonBucket'],
//       jsonKey: ['jsonKey'],
//       mdnBucket: ['mdnBucket'],
//       mdnKey: ['mdnKey'],
//     },
//     startTimestamp: ['startTimestamp'],
//     statusCode: ['statusCode'],
//     transferId: ['transferId'],
//   };
//
// Experimental.
type AS2MDNReceiveFailed_AS2MDNReceiveFailedProps struct {
	// as2-from property.
	//
	// Specify an array of string values to match this event if the actual value of as2-from is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	As2From *[]*string `field:"optional" json:"as2From" yaml:"as2From"`
	// as2-message-id property.
	//
	// Specify an array of string values to match this event if the actual value of as2-message-id is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	As2MessageId *[]*string `field:"optional" json:"as2MessageId" yaml:"as2MessageId"`
	// as2-to property.
	//
	// Specify an array of string values to match this event if the actual value of as2-to is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	As2To *[]*string `field:"optional" json:"as2To" yaml:"as2To"`
	// connector-id property.
	//
	// Specify an array of string values to match this event if the actual value of connector-id is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Filter with the Connector reference.
	//
	// Experimental.
	ConnectorId *[]*string `field:"optional" json:"connectorId" yaml:"connectorId"`
	// end-timestamp property.
	//
	// Specify an array of string values to match this event if the actual value of end-timestamp is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	EndTimestamp *[]*string `field:"optional" json:"endTimestamp" yaml:"endTimestamp"`
	// EventBridge event metadata.
	// Default: - -.
	//
	// Experimental.
	EventMetadata *awscdk.AWSEventMetadataProps `field:"optional" json:"eventMetadata" yaml:"eventMetadata"`
	// failure-code property.
	//
	// Specify an array of string values to match this event if the actual value of failure-code is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	FailureCode *[]*string `field:"optional" json:"failureCode" yaml:"failureCode"`
	// failure-message property.
	//
	// Specify an array of string values to match this event if the actual value of failure-message is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	FailureMessage *[]*string `field:"optional" json:"failureMessage" yaml:"failureMessage"`
	// mdn-message-id property.
	//
	// Specify an array of string values to match this event if the actual value of mdn-message-id is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	MdnMessageId *[]*string `field:"optional" json:"mdnMessageId" yaml:"mdnMessageId"`
	// mdn-subject property.
	//
	// Specify an array of string values to match this event if the actual value of mdn-subject is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	MdnSubject *[]*string `field:"optional" json:"mdnSubject" yaml:"mdnSubject"`
	// message-subject property.
	//
	// Specify an array of string values to match this event if the actual value of message-subject is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	MessageSubject *[]*string `field:"optional" json:"messageSubject" yaml:"messageSubject"`
	// s3-attributes property.
	//
	// Specify an array of string values to match this event if the actual value of s3-attributes is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	S3Attributes *AS2MDNReceiveFailed_S3Attributes `field:"optional" json:"s3Attributes" yaml:"s3Attributes"`
	// start-timestamp property.
	//
	// Specify an array of string values to match this event if the actual value of start-timestamp is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	StartTimestamp *[]*string `field:"optional" json:"startTimestamp" yaml:"startTimestamp"`
	// status-code property.
	//
	// Specify an array of string values to match this event if the actual value of status-code is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	StatusCode *[]*string `field:"optional" json:"statusCode" yaml:"statusCode"`
	// transfer-id property.
	//
	// Specify an array of string values to match this event if the actual value of transfer-id is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	TransferId *[]*string `field:"optional" json:"transferId" yaml:"transferId"`
}

