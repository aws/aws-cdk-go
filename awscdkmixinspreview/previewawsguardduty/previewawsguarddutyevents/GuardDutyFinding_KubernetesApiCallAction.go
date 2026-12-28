package previewawsguarddutyevents


// Type definition for KubernetesApiCallAction.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { events as guardduty_events } from '@aws-cdk/mixins-preview/aws-guardduty';
//   const kubernetesApiCallAction: guardduty_events.GuardDutyFinding.KubernetesApiCallAction = {
//     parameters: ['parameters'],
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
//     requestUri: ['requestUri'],
//     sourceIPs: ['sourceIPs'],
//     statusCode: ['statusCode'],
//     userAgent: ['userAgent'],
//     verb: ['verb'],
//   };
//
// Experimental.
type GuardDutyFinding_KubernetesApiCallAction struct {
	// parameters property.
	//
	// Specify an array of string values to match this event if the actual value of parameters is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	Parameters *[]*string `field:"optional" json:"parameters" yaml:"parameters"`
	// remoteIpDetails property.
	//
	// Specify an array of string values to match this event if the actual value of remoteIpDetails is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	RemoteIpDetails *GuardDutyFinding_RemoteIpDetails2 `field:"optional" json:"remoteIpDetails" yaml:"remoteIpDetails"`
	// requestUri property.
	//
	// Specify an array of string values to match this event if the actual value of requestUri is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	RequestUri *[]*string `field:"optional" json:"requestUri" yaml:"requestUri"`
	// sourceIPs property.
	//
	// Specify an array of string values to match this event if the actual value of sourceIPs is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	SourceIPs *[]*string `field:"optional" json:"sourceIPs" yaml:"sourceIPs"`
	// statusCode property.
	//
	// Specify an array of string values to match this event if the actual value of statusCode is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	StatusCode *[]*string `field:"optional" json:"statusCode" yaml:"statusCode"`
	// userAgent property.
	//
	// Specify an array of string values to match this event if the actual value of userAgent is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	UserAgent *[]*string `field:"optional" json:"userAgent" yaml:"userAgent"`
	// verb property.
	//
	// Specify an array of string values to match this event if the actual value of verb is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	Verb *[]*string `field:"optional" json:"verb" yaml:"verb"`
}

