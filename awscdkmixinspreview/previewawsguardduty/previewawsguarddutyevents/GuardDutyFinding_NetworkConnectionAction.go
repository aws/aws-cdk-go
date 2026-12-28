package previewawsguarddutyevents


// Type definition for NetworkConnectionAction.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { events as guardduty_events } from '@aws-cdk/mixins-preview/aws-guardduty';
//   const networkConnectionAction: guardduty_events.GuardDutyFinding.NetworkConnectionAction = {
//     blocked: ['blocked'],
//     connectionDirection: ['connectionDirection'],
//     localIpDetails: {
//       ipAddressV4: ['ipAddressV4'],
//     },
//     localPortDetails: {
//       port: ['port'],
//       portName: ['portName'],
//     },
//     protocol: ['protocol'],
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
//     remotePortDetails: {
//       port: ['port'],
//       portName: ['portName'],
//     },
//   };
//
// Experimental.
type GuardDutyFinding_NetworkConnectionAction struct {
	// blocked property.
	//
	// Specify an array of string values to match this event if the actual value of blocked is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	Blocked *[]*string `field:"optional" json:"blocked" yaml:"blocked"`
	// connectionDirection property.
	//
	// Specify an array of string values to match this event if the actual value of connectionDirection is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	ConnectionDirection *[]*string `field:"optional" json:"connectionDirection" yaml:"connectionDirection"`
	// localIpDetails property.
	//
	// Specify an array of string values to match this event if the actual value of localIpDetails is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	LocalIpDetails *GuardDutyFinding_LocalIpDetails `field:"optional" json:"localIpDetails" yaml:"localIpDetails"`
	// localPortDetails property.
	//
	// Specify an array of string values to match this event if the actual value of localPortDetails is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	LocalPortDetails *GuardDutyFinding_LocalPortDetails `field:"optional" json:"localPortDetails" yaml:"localPortDetails"`
	// protocol property.
	//
	// Specify an array of string values to match this event if the actual value of protocol is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	Protocol *[]*string `field:"optional" json:"protocol" yaml:"protocol"`
	// remoteIpDetails property.
	//
	// Specify an array of string values to match this event if the actual value of remoteIpDetails is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	RemoteIpDetails *GuardDutyFinding_RemoteIpDetails3 `field:"optional" json:"remoteIpDetails" yaml:"remoteIpDetails"`
	// remotePortDetails property.
	//
	// Specify an array of string values to match this event if the actual value of remotePortDetails is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	RemotePortDetails *GuardDutyFinding_RemotePortDetails `field:"optional" json:"remotePortDetails" yaml:"remotePortDetails"`
}

