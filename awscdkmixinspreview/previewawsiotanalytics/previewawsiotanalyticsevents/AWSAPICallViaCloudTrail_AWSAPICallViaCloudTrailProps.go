package previewawsiotanalyticsevents

import (
	"github.com/aws/aws-cdk-go/awscdk/v2"
)

// Props type for aws.iotanalytics@AWSAPICallViaCloudTrail event.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { events as iotanalytics_events } from '@aws-cdk/mixins-preview/aws-iotanalytics';
//   const aWSAPICallViaCloudTrailProps: iotanalytics_events.AWSAPICallViaCloudTrail.AWSAPICallViaCloudTrailProps = {
//     awsRegion: ['awsRegion'],
//     errorCode: ['errorCode'],
//     errorMessage: ['errorMessage'],
//     eventId: ['eventId'],
//     eventMetadata: {
//       region: ['region'],
//       resources: ['resources'],
//       version: ['version'],
//     },
//     eventName: ['eventName'],
//     eventSource: ['eventSource'],
//     eventTime: ['eventTime'],
//     eventType: ['eventType'],
//     eventVersion: ['eventVersion'],
//     requestId: ['requestId'],
//     requestParameters: {
//       channelName: ['channelName'],
//       channelStorage: {
//         customerManagedS3: {
//           bucket: ['bucket'],
//           keyPrefix: ['keyPrefix'],
//           roleArn: ['roleArn'],
//         },
//       },
//       datasetName: ['datasetName'],
//       datastoreIndexName: ['datastoreIndexName'],
//       datastoreName: ['datastoreName'],
//       datastoreStorage: {
//         customerManagedS3: {
//           bucket: ['bucket'],
//           keyPrefix: ['keyPrefix'],
//           roleArn: ['roleArn'],
//         },
//       },
//       endTime: ['endTime'],
//       loggingOptions: {
//         enabled: ['enabled'],
//       },
//       maxMessages: ['maxMessages'],
//       payloads: [{
//         address: ['address'],
//         bigEndian: ['bigEndian'],
//         capacity: ['capacity'],
//         hb: [123],
//         isReadOnly: ['isReadOnly'],
//         limit: ['limit'],
//         mark: ['mark'],
//         nativeByteOrder: ['nativeByteOrder'],
//         offset: ['offset'],
//         position: ['position'],
//       }],
//       pipelineActivity: {
//         math: {
//           attribute: ['attribute'],
//           math: ['math'],
//           name: ['name'],
//         },
//       },
//       pipelineName: ['pipelineName'],
//       queryAction: {
//         sqlQuery: ['sqlQuery'],
//       },
//       reprocessingId: ['reprocessingId'],
//       resourceArn: ['resourceArn'],
//       retentionPeriod: {
//         numberOfDays: ['numberOfDays'],
//         unlimited: ['unlimited'],
//       },
//       settings: {
//         timeseries: {
//           dimensionAttributes: [{
//             attribute: ['attribute'],
//             name: ['name'],
//           }],
//           measureAttributes: [{
//             attribute: ['attribute'],
//             name: ['name'],
//           }],
//           timestampAttribute: ['timestampAttribute'],
//         },
//       },
//       startTime: ['startTime'],
//       tagKeys: ['tagKeys'],
//       tags: [{
//         key: ['key'],
//         value: ['value'],
//       }],
//       versionId: ['versionId'],
//     },
//     responseElements: {
//       channelArn: ['channelArn'],
//       channelName: ['channelName'],
//       datasetArn: ['datasetArn'],
//       datasetName: ['datasetName'],
//       datastoreArn: ['datastoreArn'],
//       datastoreIndexArn: ['datastoreIndexArn'],
//       datastoreIndexName: ['datastoreIndexName'],
//       datastoreName: ['datastoreName'],
//       pipelineArn: ['pipelineArn'],
//       pipelineName: ['pipelineName'],
//       reprocessingId: ['reprocessingId'],
//       retentionPeriod: {
//         numberOfDays: ['numberOfDays'],
//         unlimited: ['unlimited'],
//       },
//       versionId: ['versionId'],
//     },
//     sourceIpAddress: ['sourceIpAddress'],
//     userAgent: ['userAgent'],
//     userIdentity: {
//       accessKeyId: ['accessKeyId'],
//       accountId: ['accountId'],
//       arn: ['arn'],
//       principalId: ['principalId'],
//       sessionContext: {
//         attributes: {
//           creationDate: ['creationDate'],
//           mfaAuthenticated: ['mfaAuthenticated'],
//         },
//         sessionIssuer: {
//           accountId: ['accountId'],
//           arn: ['arn'],
//           principalId: ['principalId'],
//           type: ['type'],
//           userName: ['userName'],
//         },
//         webIdFederationData: {
//           attributes: {
//             attributesKey: 'attributes',
//           },
//           federatedProvider: ['federatedProvider'],
//         },
//       },
//       type: ['type'],
//     },
//   };
//
// Experimental.
type AWSAPICallViaCloudTrail_AWSAPICallViaCloudTrailProps struct {
	// awsRegion property.
	//
	// Specify an array of string values to match this event if the actual value of awsRegion is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	AwsRegion *[]*string `field:"optional" json:"awsRegion" yaml:"awsRegion"`
	// errorCode property.
	//
	// Specify an array of string values to match this event if the actual value of errorCode is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	ErrorCode *[]*string `field:"optional" json:"errorCode" yaml:"errorCode"`
	// errorMessage property.
	//
	// Specify an array of string values to match this event if the actual value of errorMessage is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	ErrorMessage *[]*string `field:"optional" json:"errorMessage" yaml:"errorMessage"`
	// eventID property.
	//
	// Specify an array of string values to match this event if the actual value of eventID is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	EventId *[]*string `field:"optional" json:"eventId" yaml:"eventId"`
	// EventBridge event metadata.
	// Default: - -.
	//
	// Experimental.
	EventMetadata *awscdk.AWSEventMetadataProps `field:"optional" json:"eventMetadata" yaml:"eventMetadata"`
	// eventName property.
	//
	// Specify an array of string values to match this event if the actual value of eventName is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	EventName *[]*string `field:"optional" json:"eventName" yaml:"eventName"`
	// eventSource property.
	//
	// Specify an array of string values to match this event if the actual value of eventSource is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	EventSource *[]*string `field:"optional" json:"eventSource" yaml:"eventSource"`
	// eventTime property.
	//
	// Specify an array of string values to match this event if the actual value of eventTime is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	EventTime *[]*string `field:"optional" json:"eventTime" yaml:"eventTime"`
	// eventType property.
	//
	// Specify an array of string values to match this event if the actual value of eventType is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	EventType *[]*string `field:"optional" json:"eventType" yaml:"eventType"`
	// eventVersion property.
	//
	// Specify an array of string values to match this event if the actual value of eventVersion is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	EventVersion *[]*string `field:"optional" json:"eventVersion" yaml:"eventVersion"`
	// requestID property.
	//
	// Specify an array of string values to match this event if the actual value of requestID is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	RequestId *[]*string `field:"optional" json:"requestId" yaml:"requestId"`
	// requestParameters property.
	//
	// Specify an array of string values to match this event if the actual value of requestParameters is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	RequestParameters *AWSAPICallViaCloudTrail_RequestParameters `field:"optional" json:"requestParameters" yaml:"requestParameters"`
	// responseElements property.
	//
	// Specify an array of string values to match this event if the actual value of responseElements is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	ResponseElements *AWSAPICallViaCloudTrail_ResponseElements `field:"optional" json:"responseElements" yaml:"responseElements"`
	// sourceIPAddress property.
	//
	// Specify an array of string values to match this event if the actual value of sourceIPAddress is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	SourceIpAddress *[]*string `field:"optional" json:"sourceIpAddress" yaml:"sourceIpAddress"`
	// userAgent property.
	//
	// Specify an array of string values to match this event if the actual value of userAgent is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	UserAgent *[]*string `field:"optional" json:"userAgent" yaml:"userAgent"`
	// userIdentity property.
	//
	// Specify an array of string values to match this event if the actual value of userIdentity is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	UserIdentity *AWSAPICallViaCloudTrail_UserIdentity `field:"optional" json:"userIdentity" yaml:"userIdentity"`
}

