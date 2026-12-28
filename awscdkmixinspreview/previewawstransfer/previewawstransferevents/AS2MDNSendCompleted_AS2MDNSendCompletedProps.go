package previewawstransferevents

import (
	"github.com/aws/aws-cdk-go/awscdk/v2"
)

// Props type for aws.transfer@AS2MDNSendCompleted event.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { events as transfer_events } from '@aws-cdk/mixins-preview/aws-transfer';
//   const aS2MDNSendCompletedProps: transfer_events.AS2MDNSendCompleted.AS2MDNSendCompletedProps = {
//     agreementId: ['agreementId'],
//     as2From: ['as2From'],
//     as2MessageId: ['as2MessageId'],
//     as2To: ['as2To'],
//     bytes: ['bytes'],
//     clientIp: ['clientIp'],
//     disposition: ['disposition'],
//     endTimestamp: ['endTimestamp'],
//     eventMetadata: {
//       region: ['region'],
//       resources: ['resources'],
//       version: ['version'],
//     },
//     mdnMessageId: ['mdnMessageId'],
//     mdnSubject: ['mdnSubject'],
//     mdnType: ['mdnType'],
//     messageSubject: ['messageSubject'],
//     requesterFileName: ['requesterFileName'],
//     requestPath: ['requestPath'],
//     s3Attributes: {
//       fileBucket: ['fileBucket'],
//       fileKey: ['fileKey'],
//       jsonBucket: ['jsonBucket'],
//       jsonKey: ['jsonKey'],
//       mdnBucket: ['mdnBucket'],
//       mdnKey: ['mdnKey'],
//     },
//     serverId: ['serverId'],
//     startTimestamp: ['startTimestamp'],
//     statusCode: ['statusCode'],
//   };
//
// Experimental.
type AS2MDNSendCompleted_AS2MDNSendCompletedProps struct {
	// agreement-id property.
	//
	// Specify an array of string values to match this event if the actual value of agreement-id is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Filter with the Agreement reference.
	//
	// Experimental.
	AgreementId *[]*string `field:"optional" json:"agreementId" yaml:"agreementId"`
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
	// bytes property.
	//
	// Specify an array of string values to match this event if the actual value of bytes is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	Bytes *[]*string `field:"optional" json:"bytes" yaml:"bytes"`
	// client-ip property.
	//
	// Specify an array of string values to match this event if the actual value of client-ip is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	ClientIp *[]*string `field:"optional" json:"clientIp" yaml:"clientIp"`
	// disposition property.
	//
	// Specify an array of string values to match this event if the actual value of disposition is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	Disposition *[]*string `field:"optional" json:"disposition" yaml:"disposition"`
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
	// mdn-type property.
	//
	// Specify an array of string values to match this event if the actual value of mdn-type is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	MdnType *[]*string `field:"optional" json:"mdnType" yaml:"mdnType"`
	// message-subject property.
	//
	// Specify an array of string values to match this event if the actual value of message-subject is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	MessageSubject *[]*string `field:"optional" json:"messageSubject" yaml:"messageSubject"`
	// requester-file-name property.
	//
	// Specify an array of string values to match this event if the actual value of requester-file-name is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	RequesterFileName *[]*string `field:"optional" json:"requesterFileName" yaml:"requesterFileName"`
	// request-path property.
	//
	// Specify an array of string values to match this event if the actual value of request-path is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	RequestPath *[]*string `field:"optional" json:"requestPath" yaml:"requestPath"`
	// s3-attributes property.
	//
	// Specify an array of string values to match this event if the actual value of s3-attributes is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	S3Attributes *AS2MDNSendCompleted_S3Attributes `field:"optional" json:"s3Attributes" yaml:"s3Attributes"`
	// server-id property.
	//
	// Specify an array of string values to match this event if the actual value of server-id is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	ServerId *[]*string `field:"optional" json:"serverId" yaml:"serverId"`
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
}

