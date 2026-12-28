package previewawsiotanalyticsevents


// Type definition for SessionContext.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { events as iotanalytics_events } from '@aws-cdk/mixins-preview/aws-iotanalytics';
//   const sessionContext: iotanalytics_events.AWSAPICallViaCloudTrail.SessionContext = {
//     attributes: {
//       creationDate: ['creationDate'],
//       mfaAuthenticated: ['mfaAuthenticated'],
//     },
//     sessionIssuer: {
//       accountId: ['accountId'],
//       arn: ['arn'],
//       principalId: ['principalId'],
//       type: ['type'],
//       userName: ['userName'],
//     },
//     webIdFederationData: {
//       attributes: {
//         attributesKey: 'attributes',
//       },
//       federatedProvider: ['federatedProvider'],
//     },
//   };
//
// Experimental.
type AWSAPICallViaCloudTrail_SessionContext struct {
	// attributes property.
	//
	// Specify an array of string values to match this event if the actual value of attributes is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	Attributes *AWSAPICallViaCloudTrail_Attributes `field:"optional" json:"attributes" yaml:"attributes"`
	// sessionIssuer property.
	//
	// Specify an array of string values to match this event if the actual value of sessionIssuer is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	SessionIssuer *AWSAPICallViaCloudTrail_SessionIssuer `field:"optional" json:"sessionIssuer" yaml:"sessionIssuer"`
	// webIdFederationData property.
	//
	// Specify an array of string values to match this event if the actual value of webIdFederationData is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	WebIdFederationData *AWSAPICallViaCloudTrail_WebIdFederationData `field:"optional" json:"webIdFederationData" yaml:"webIdFederationData"`
}

