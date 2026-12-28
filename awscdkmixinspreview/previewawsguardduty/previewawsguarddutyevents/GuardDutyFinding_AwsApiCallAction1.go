package previewawsguarddutyevents


// Type definition for AwsApiCallAction_1.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { events as guardduty_events } from '@aws-cdk/mixins-preview/aws-guardduty';
//   const awsApiCallAction1: guardduty_events.GuardDutyFinding.AwsApiCallAction1 = {
//     affectedResources: {
//       awsCloudTrailTrail: ['awsCloudTrailTrail'],
//       awsEc2Instance: ['awsEc2Instance'],
//       awsS3Bucket: ['awsS3Bucket'],
//     },
//     api: ['api'],
//     callerType: ['callerType'],
//     errorCode: ['errorCode'],
//     remoteAccountDetails: {
//       accountId: ['accountId'],
//       affiliated: ['affiliated'],
//     },
//     remoteIpDetails: {
//       city: {
//         cityName: ['cityName'],
//       },
//       country: {
//         countryName: ['countryName'],
//       },
//       geoLocation: {
//         lat: ['lat'],
//         lon: ['lon'],
//       },
//       ipAddressV4: ['ipAddressV4'],
//       organization: {
//         asn: ['asn'],
//         asnOrg: ['asnOrg'],
//         isp: ['isp'],
//         org: ['org'],
//       },
//     },
//     serviceName: ['serviceName'],
//   };
//
// Experimental.
type GuardDutyFinding_AwsApiCallAction1 struct {
	// affectedResources property.
	//
	// Specify an array of string values to match this event if the actual value of affectedResources is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	AffectedResources *GuardDutyFinding_AffectedResources1 `field:"optional" json:"affectedResources" yaml:"affectedResources"`
	// api property.
	//
	// Specify an array of string values to match this event if the actual value of api is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	Api *[]*string `field:"optional" json:"api" yaml:"api"`
	// callerType property.
	//
	// Specify an array of string values to match this event if the actual value of callerType is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	CallerType *[]*string `field:"optional" json:"callerType" yaml:"callerType"`
	// errorCode property.
	//
	// Specify an array of string values to match this event if the actual value of errorCode is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	ErrorCode *[]*string `field:"optional" json:"errorCode" yaml:"errorCode"`
	// remoteAccountDetails property.
	//
	// Specify an array of string values to match this event if the actual value of remoteAccountDetails is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	RemoteAccountDetails *GuardDutyFinding_RemoteAccountDetails `field:"optional" json:"remoteAccountDetails" yaml:"remoteAccountDetails"`
	// remoteIpDetails property.
	//
	// Specify an array of string values to match this event if the actual value of remoteIpDetails is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	RemoteIpDetails *GuardDutyFinding_RemoteIpDetails1 `field:"optional" json:"remoteIpDetails" yaml:"remoteIpDetails"`
	// serviceName property.
	//
	// Specify an array of string values to match this event if the actual value of serviceName is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	ServiceName *[]*string `field:"optional" json:"serviceName" yaml:"serviceName"`
}

